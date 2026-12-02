// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// skillValue builds a raw resource value: every attribute null except those
// given; files is the `file` block set (nil for null).
func skillValue(t *testing.T, attrs map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	objT := ResourceSchema(context.Background()).Type().TerraformType(context.Background()).(tftypes.Object)
	full := map[string]tftypes.Value{}
	for name, at := range objT.AttributeTypes {
		if v, ok := attrs[name]; ok {
			full[name] = v
		} else {
			full[name] = tftypes.NewValue(at, nil)
		}
	}
	return tftypes.NewValue(objT, full)
}

func fileSet(t *testing.T, files map[string]string) tftypes.Value {
	t.Helper()
	objT := ResourceSchema(context.Background()).Type().TerraformType(context.Background()).(tftypes.Object)
	setT := objT.AttributeTypes["file"].(tftypes.Set)
	itemT := setT.ElementType.(tftypes.Object)
	var items []tftypes.Value
	for p, c := range files {
		// A value that starts with "source:" gives the file's source instead.
		content, source := tftypes.NewValue(tftypes.String, c), tftypes.NewValue(tftypes.String, nil)
		if rest, ok := strings.CutPrefix(c, "source:"); ok {
			content, source = tftypes.NewValue(tftypes.String, nil), tftypes.NewValue(tftypes.String, rest)
		}
		items = append(items, tftypes.NewValue(itemT, map[string]tftypes.Value{
			"path": tftypes.NewValue(tftypes.String, p), "content": content, "source": source,
		}))
	}
	return tftypes.NewValue(setT, items)
}

func modifyPlan(t *testing.T, state, plan tftypes.Value) resource.ModifyPlanResponse {
	t.Helper()
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	resp := resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: plan, Schema: schema}}
	(&BetaSkillResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Raw: plan, Schema: schema},
		Plan:   tfsdk.Plan{Raw: plan, Schema: schema},
		State:  tfsdk.State{Raw: state, Schema: schema},
	}, &resp)
	return resp
}

func skillWith(t *testing.T, files map[string]string) tftypes.Value {
	return skillValue(t, map[string]tftypes.Value{
		"id":   tftypes.NewValue(tftypes.String, "skill_1"),
		"file": fileSet(t, files),
	})
}

// unprotectedSkillWith is skillWith for a skill whose deletion_protection is
// off, so a plan that replaces it is a warning, not a refusal.
func unprotectedSkillWith(t *testing.T, files map[string]string) tftypes.Value {
	return skillValue(t, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "skill_1"),
		"file":                fileSet(t, files),
		"deletion_protection": tftypes.NewValue(tftypes.Bool, false),
	})
}

func manifest(name string) string {
	return "---\nname: " + name + "\ndescription: d\n---\nbody\n"
}

// A `file` set that is unknown as a whole — a dynamic "file" block over a
// for_each not known until apply, or over a variable during `terraform
// validate` — cannot be reflected into the model's []BetaSkillFileModel. The
// plan-time layout and rename checks must step aside for it (apply enforces the
// layout rules) rather than fail the run with a conversion error, and the plan
// says that the rename check now happens at apply.
func TestPlanTimeChecksStepAsideForAnUnknownFileSet(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	setT := schema.Type().TerraformType(ctx).(tftypes.Object).AttributeTypes["file"]
	unknownFiles := skillValue(t, map[string]tftypes.Value{"file": tftypes.NewValue(setT, tftypes.UnknownValue)})
	r := &BetaSkillResource{}

	var v resource.ValidateConfigResponse
	r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Raw: unknownFiles, Schema: schema}}, &v)
	if v.Diagnostics.HasError() {
		t.Fatalf("validate with an unknown file set: %v", v.Diagnostics)
	}

	state := skillWith(t, map[string]string{"notes/SKILL.md": manifest("notes")})
	m := modifyPlan(t, state, unknownFiles)
	if m.Diagnostics.HasError() || len(m.RequiresReplace) != 0 || m.Diagnostics.WarningsCount() != 1 {
		t.Fatalf("plan with an unknown file set: %v, replace %v", m.Diagnostics, m.RequiresReplace)
	}
	// The same deferral when only the manifest's content is unknown.
	itemT := setT.(tftypes.Set).ElementType.(tftypes.Object)
	unknownContent := skillValue(t, map[string]tftypes.Value{"file": tftypes.NewValue(setT, []tftypes.Value{
		tftypes.NewValue(itemT, map[string]tftypes.Value{
			"path": tftypes.NewValue(tftypes.String, "notes/SKILL.md"), "content": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"source": tftypes.NewValue(tftypes.String, nil),
		}),
	})})
	m = modifyPlan(t, state, unknownContent)
	if m.Diagnostics.HasError() || len(m.RequiresReplace) != 0 || m.Diagnostics.WarningsCount() != 1 {
		t.Fatalf("plan with unknown manifest content: %v, replace %v", m.Diagnostics, m.RequiresReplace)
	}

	// Control: a known set is still checked — a bad layout is an error.
	bad := skillValue(t, map[string]tftypes.Value{"file": fileSet(t, map[string]string{"SKILL.md": "x"})})
	v = resource.ValidateConfigResponse{}
	r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Raw: bad, Schema: schema}}, &v)
	if !v.Diagnostics.HasError() {
		t.Fatal("a manifest outside any directory should fail validation")
	}
}

// A plan that publishes no files is certain to fail at apply, so it is refused:
// a create, a replacement, or an update that drops every file. A file set that
// is not known yet may still hold files. An imported skill has no files until
// the configuration declares some, so a plan that publishes nothing, or
// destroys the skill, goes through without any.
func TestAPlanThatPublishesNoFilesIsRefused(t *testing.T) {
	setT := ResourceSchema(context.Background()).Type().TerraformType(context.Background()).(tftypes.Object).AttributeTypes["file"]
	files := map[string]string{"notes/SKILL.md": manifest("notes")}
	// imported is a skill with no files in state or configuration.
	imported := func(displayName string, protected bool) tftypes.Value {
		return skillValue(t, map[string]tftypes.Value{
			"id":                  tftypes.NewValue(tftypes.String, "skill_1"),
			"display_name":        tftypes.NewValue(tftypes.String, displayName),
			"deletion_protection": tftypes.NewValue(tftypes.Bool, protected),
		})
	}
	cases := map[string]struct {
		state, plan tftypes.Value
		refused     bool
	}{
		"create, no blocks":       {nullSkill(t), skillValue(t, nil), true},
		"create, empty set":       {nullSkill(t), skillValue(t, map[string]tftypes.Value{"file": tftypes.NewValue(setT, []tftypes.Value{})}), true},
		"create, unknown set":     {nullSkill(t), skillValue(t, map[string]tftypes.Value{"file": tftypes.NewValue(setT, tftypes.UnknownValue)}), false},
		"create, files":           {nullSkill(t), skillValue(t, map[string]tftypes.Value{"file": fileSet(t, files)}), false},
		"update, every file gone": {skillWith(t, files), skillValue(t, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, "skill_1")}), true},
		"imported, replaced":      {imported("Notes", false), imported("Field notes", false), true},
		"imported, unchanged":     {imported("Notes", true), imported("Notes", true), false},
		"imported, unprotected":   {imported("Notes", true), imported("Notes", false), false},
		"imported, destroyed":     {imported("Notes", false), nullSkill(t), false},
		// `betas` is not part of a version, so changing it alone publishes nothing.
		"imported, new betas": {imported("Notes", true), skillValue(t, map[string]tftypes.Value{
			"id":                  tftypes.NewValue(tftypes.String, "skill_1"),
			"display_name":        tftypes.NewValue(tftypes.String, "Notes"),
			"deletion_protection": tftypes.NewValue(tftypes.Bool, true),
			"betas":               tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "new")}),
		}), false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			errs := modifyPlan(t, tc.state, tc.plan).Diagnostics.Errors()
			if !tc.refused {
				if len(errs) != 0 {
					t.Fatalf("want no error, got %v", errs)
				}
				return
			}
			if len(errs) != 1 || !strings.Contains(errs[0].Detail(), "no file blocks") {
				t.Fatalf("want one error about the missing file blocks, got %v", errs)
			}
			if at, ok := errs[0].(diag.DiagnosticWithPath); !ok || !at.Path().Equal(path.Root("file")) {
				t.Errorf("want the error at file, got %v", errs[0])
			}
		})
	}
}

// Validation sees no state, so it cannot tell an imported skill from a new one.
// An error there would also stop the imported skill's destroy, and the plan
// that generates configuration for an import.
func TestValidationAcceptsASkillWithNoFiles(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	setT := schema.Type().TerraformType(ctx).(tftypes.Object).AttributeTypes["file"]
	for name, config := range map[string]tftypes.Value{
		"no blocks": skillValue(t, nil),
		"empty set": skillValue(t, map[string]tftypes.Value{"file": tftypes.NewValue(setT, []tftypes.Value{})}),
	} {
		var v resource.ValidateConfigResponse
		(&BetaSkillResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Raw: config, Schema: schema}}, &v)
		if v.Diagnostics.HasError() {
			t.Errorf("%s: %v", name, v.Diagnostics)
		}
	}
}

// A rename plans a replacement only when it is certain to be one for the API
// too: both names already canonical, different, and the new top-level directory
// named after the new name. Respellings the API normalizes to the same name,
// and renames the directory does not follow, are left to the API — it accepts
// or rejects the new version with nothing deleted. A replacement deletes the
// skill, so the plan refuses it while the skill is protected and warns
// otherwise.
func TestRenameReplacesOnlyWhenCertain(t *testing.T) {
	cases := map[string]struct {
		beforeDir, before, afterDir, after string
		replace                            bool
	}{
		"rename with directory":         {"notes", "notes", "notes-v2", "notes-v2", true},
		"unchanged":                     {"notes", "notes", "notes", "notes", false},
		"same name, files moved":        {"notes", "notes", "notes-v2", "notes", false},
		"respelling, same slug":         {"pdf-tools", "PDF Tools", "pdf-tools", "pdf-tools", false},
		"case only":                     {"pdf-tools", "pdf-tools", "pdf-tools", "Pdf-Tools", false},
		"directory does not follow":     {"pdf-tools", "pdf-tools", "pdf-tools", "pdf-utils", false},
		"directory follows":             {"pdf-tools", "pdf-tools", "pdf-utils", "pdf-utils", true},
		"old name not canonical":        {"tools", "PDF_Tools", "pdf-utils", "pdf-utils", false},
		"new name quoted but canonical": {"a", "a", "b", "'b'", true},
	}
	for label, c := range cases {
		before := map[string]string{c.beforeDir + "/SKILL.md": manifest(c.before)}
		after := map[string]string{c.afterDir + "/SKILL.md": manifest(c.after)}

		m := modifyPlan(t, unprotectedSkillWith(t, before), unprotectedSkillWith(t, after))
		if got := len(m.RequiresReplace) == 1; got != c.replace || m.Diagnostics.HasError() {
			t.Errorf("%s: replace = %v, want %v (%v)", label, got, c.replace, m.Diagnostics)
		}
		if c.replace != (m.Diagnostics.WarningsCount() == 1) {
			t.Errorf("%s: the warning should accompany exactly the replacement: %v", label, m.Diagnostics)
		}

		m = modifyPlan(t, skillWith(t, before), skillWith(t, after))
		if got := len(m.RequiresReplace) == 1; got != c.replace || m.Diagnostics.WarningsCount() != 0 {
			t.Errorf("%s, protected: replace = %v, want %v (%v)", label, got, c.replace, m.Diagnostics)
		}
		if errs := m.Diagnostics.Errors(); c.replace != (len(errs) == 1 && errs[0].Summary() == protection.Summary()) {
			t.Errorf("%s, protected: the refusal should accompany exactly the replacement: %v", label, m.Diagnostics)
		}
	}
}

// nullSkill is the state of a skill that does not exist yet.
func nullSkill(t *testing.T) tftypes.Value {
	t.Helper()
	return tftypes.NewValue(ResourceSchema(context.Background()).Type().TerraformType(context.Background()), nil)
}

// writeFile writes b to name in dir and returns the file's path.
func writeFile(t *testing.T, dir, name string, b []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func hexSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// hashMap is a raw source_sha256 value.
func hashMap(t *testing.T, hashes map[string]string) tftypes.Value {
	t.Helper()
	objT := ResourceSchema(context.Background()).Type().TerraformType(context.Background()).(tftypes.Object)
	elems := map[string]tftypes.Value{}
	for p, h := range hashes {
		elems[p] = tftypes.NewValue(tftypes.String, h)
	}
	return tftypes.NewValue(objT.AttributeTypes["source_sha256"], elems)
}

func plannedHashes(t *testing.T, m resource.ModifyPlanResponse) customfield.Map[types.String] {
	t.Helper()
	var got customfield.Map[types.String]
	if diags := m.Plan.GetAttribute(context.Background(), path.Root("source_sha256"), &got); diags.HasError() {
		t.Fatal(diags)
	}
	return got
}

func plannedString(t *testing.T, m resource.ModifyPlanResponse, name string) types.String {
	t.Helper()
	var got types.String
	if diags := m.Plan.GetAttribute(context.Background(), path.Root(name), &got); diags.HasError() {
		t.Fatal(diags)
	}
	return got
}

func TestSourceFilesAreHashedAtPlan(t *testing.T) {
	dir := t.TempDir()
	binary := []byte{0x50, 0x4b, 0x03, 0x04, 0xff, 0xfe, 0x00, 0x80} // not valid UTF-8
	plan := skillValue(t, map[string]tftypes.Value{"file": fileSet(t, map[string]string{
		"notes/SKILL.md":      "source:" + writeFile(t, dir, "SKILL.md", []byte(manifest("notes"))),
		"notes/template.xlsx": "source:" + writeFile(t, dir, "template.xlsx", binary),
		"notes/readme.txt":    "plain text",
	})})
	m := modifyPlan(t, nullSkill(t), plan)
	if m.Diagnostics.HasError() {
		t.Fatal(m.Diagnostics)
	}
	got := plannedHashes(t, m)
	want := map[string]string{"notes/SKILL.md": hexSHA256([]byte(manifest("notes"))), "notes/template.xlsx": hexSHA256(binary)}
	if got.IsNull() || got.IsUnknown() || len(got.Elements()) != len(want) {
		t.Fatalf("source_sha256 = %v, want %v", got, want)
	}
	for p, h := range want {
		if v, ok := got.Elements()[p].(types.String); !ok || v.ValueString() != h {
			t.Errorf("source_sha256[%q] = %v, want %s", p, got.Elements()[p], h)
		}
	}

	// A skill whose files are all text has no hashes, so the attribute stays null.
	m = modifyPlan(t, nullSkill(t), skillValue(t, map[string]tftypes.Value{"file": fileSet(t, map[string]string{"notes/SKILL.md": manifest("notes")})}))
	if h := plannedHashes(t, m); m.Diagnostics.HasError() || !h.IsNull() {
		t.Errorf("text files only: source_sha256 = %v, want null (%v)", h, m.Diagnostics)
	}
}

func TestChangedSourceFilePlansANewVersion(t *testing.T) {
	dir := t.TempDir()
	old := []byte("version one\x00\xff")
	binaryPath := writeFile(t, dir, "data.bin", old)
	// Terraform proposes the state's computed values, so state and plan are one value.
	value := skillValue(t, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, "skill_1"),
		"file":              fileSet(t, map[string]string{"notes/SKILL.md": manifest("notes"), "notes/data.bin": "source:" + binaryPath}),
		"latest_version_id": tftypes.NewValue(tftypes.String, "skver_01prior"),
		"updated_at":        tftypes.NewValue(tftypes.String, "2026-09-03T12:00:00Z"),
		"source_sha256":     hashMap(t, map[string]string{"notes/data.bin": hexSHA256(old)}),
	})

	// The file is unchanged on disk, so no new version is planned.
	m := modifyPlan(t, value, value)
	if m.Diagnostics.HasError() {
		t.Fatal(m.Diagnostics)
	}
	if v := plannedString(t, m, "latest_version_id"); v.IsUnknown() || v.ValueString() != "skver_01prior" {
		t.Errorf("an unchanged source file must not plan a new version: latest_version_id = %v", v)
	}

	// The file changed on disk, so its new hash and a new version are planned.
	changed := []byte("version two")
	writeFile(t, dir, "data.bin", changed)
	m = modifyPlan(t, value, value)
	if m.Diagnostics.HasError() {
		t.Fatal(m.Diagnostics)
	}
	if v, ok := plannedHashes(t, m).Elements()["notes/data.bin"].(types.String); !ok || v.ValueString() != hexSHA256(changed) {
		t.Fatalf("source_sha256 = %v, want the changed file's hash", plannedHashes(t, m))
	}
	for _, name := range []string{"latest_version_id", "updated_at"} {
		if v := plannedString(t, m, name); !v.IsUnknown() {
			t.Errorf("%s = %v; a changed source file publishes a new version, so it must be unknown", name, v)
		}
	}
	if len(m.RequiresReplace) != 0 {
		t.Errorf("a changed file is a new version, not a replacement: %v", m.RequiresReplace)
	}
}

// The schema pins latest_version_id and updated_at to state, so a change that
// publishes must plan them unknown again, or the apply would report values that
// differ from the plan.
func TestAFileChangePlansANewVersion(t *testing.T) {
	ctx := context.Background()
	setT := ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object).AttributeTypes["file"]
	with := func(files tftypes.Value) tftypes.Value {
		return skillValue(t, map[string]tftypes.Value{
			"id":                tftypes.NewValue(tftypes.String, "skill_1"),
			"file":              files,
			"latest_version_id": tftypes.NewValue(tftypes.String, "skver_01prior"),
			"updated_at":        tftypes.NewValue(tftypes.String, "2026-09-03T12:00:00Z"),
		})
	}
	state := with(fileSet(t, map[string]string{"notes/SKILL.md": manifest("notes")}))
	for label, files := range map[string]tftypes.Value{
		"an edited file":      fileSet(t, map[string]string{"notes/SKILL.md": manifest("notes") + "more\n"}),
		"an unknown file set": tftypes.NewValue(setT, tftypes.UnknownValue),
	} {
		m := modifyPlan(t, state, with(files))
		for _, name := range []string{"latest_version_id", "updated_at"} {
			if v := plannedString(t, m, name); !v.IsUnknown() {
				t.Errorf("%s: %s = %v; a new version is published, so it must be unknown", label, name, v)
			}
		}
	}
}

func TestUnreadableSourceFailsThePlan(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.xlsx")
	plan := skillValue(t, map[string]tftypes.Value{"file": fileSet(t, map[string]string{
		"notes/SKILL.md":     manifest("notes"),
		"notes/missing.xlsx": "source:" + missing,
	})})
	m := modifyPlan(t, nullSkill(t), plan)
	errs := m.Diagnostics.Errors()
	if len(errs) != 1 || errs[0].Summary() != "Cannot read a skill file" ||
		!strings.Contains(errs[0].Detail(), `"notes/missing.xlsx"`) || !strings.Contains(errs[0].Detail(), missing) {
		t.Fatalf("want one error naming the file and its source, got %v", m.Diagnostics)
	}
}

func TestUnknownSourceLeavesTheHashesUnknown(t *testing.T) {
	objT := ResourceSchema(context.Background()).Type().TerraformType(context.Background()).(tftypes.Object)
	setT := objT.AttributeTypes["file"].(tftypes.Set)
	itemT := setT.ElementType.(tftypes.Object)
	files := tftypes.NewValue(setT, []tftypes.Value{
		tftypes.NewValue(itemT, map[string]tftypes.Value{
			"path": tftypes.NewValue(tftypes.String, "notes/SKILL.md"), "content": tftypes.NewValue(tftypes.String, manifest("notes")),
			"source": tftypes.NewValue(tftypes.String, nil),
		}),
		tftypes.NewValue(itemT, map[string]tftypes.Value{
			"path": tftypes.NewValue(tftypes.String, "notes/data.bin"), "content": tftypes.NewValue(tftypes.String, nil),
			"source": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}),
	})
	m := modifyPlan(t, nullSkill(t), skillValue(t, map[string]tftypes.Value{"file": files}))
	if m.Diagnostics.HasError() || !plannedHashes(t, m).IsUnknown() {
		t.Fatalf("a source known only at apply leaves source_sha256 unknown: %v, %v", plannedHashes(t, m), m.Diagnostics)
	}
}

func TestUploadChecksFilesAgainstThePlan(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	binary := []byte{0xff, 0x00, 0xfe}
	manifestPath := writeFile(t, dir, "SKILL.md", []byte(manifest("notes")))
	binaryPath := writeFile(t, dir, "data.bin", binary)
	model := func(planned customfield.Map[types.String]) *BetaSkillModel {
		return &BetaSkillModel{Files: []BetaSkillFileModel{
			{Path: types.StringValue("notes/SKILL.md"), Content: types.StringNull(), Source: types.StringValue(manifestPath)},
			{Path: types.StringValue("notes/data.bin"), Content: types.StringNull(), Source: types.StringValue(binaryPath)},
			{Path: types.StringValue("notes/readme.txt"), Content: types.StringValue("text"), Source: types.StringNull()},
		}, SourceSHA256: planned}
	}
	want := map[string]string{"notes/SKILL.md": hexSHA256([]byte(manifest("notes"))), "notes/data.bin": hexSHA256(binary)}

	// The files the plan hashed upload byte for byte, and the model records
	// their hashes and the manifest's name.
	m := model(hashesValue(ctx, want))
	u, diags := prepareUpload(ctx, m)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if len(u.parts) != 3 || u.name != "notes" {
		t.Fatalf("upload = %d parts, name %q", len(u.parts), u.name)
	}
	got := map[string]string{}
	for _, part := range u.parts {
		b, _ := io.ReadAll(part)
		got[part.(interface{ Filename() string }).Filename()] = string(b)
	}
	if got["notes/data.bin"] != string(binary) || got["notes/readme.txt"] != "text" || got["notes/SKILL.md"] != manifest("notes") {
		t.Errorf("uploaded parts = %q", got)
	}
	if !m.SourceSHA256.Equal(hashesValue(ctx, want)) {
		t.Errorf("recorded hashes = %v, want %v", m.SourceSHA256, want)
	}

	// A plan made while the hashes were unknown accepts what the files hold.
	m = model(customfield.UnknownMap[types.String](ctx))
	if _, diags := prepareUpload(ctx, m); diags.HasError() || !m.SourceSHA256.Equal(hashesValue(ctx, want)) {
		t.Fatalf("unknown planned hashes: %v, recorded %v", diags, m.SourceSHA256)
	}

	// A file that changed after the plan is refused before anything uploads.
	stale := map[string]string{"notes/SKILL.md": want["notes/SKILL.md"], "notes/data.bin": hexSHA256([]byte("older"))}
	_, diags = prepareUpload(ctx, model(hashesValue(ctx, stale)))
	if !diags.HasError() || diags.Errors()[0].Summary() != "A skill file changed after the plan" ||
		!strings.Contains(diags.Errors()[0].Detail(), `"notes/data.bin"`) {
		t.Fatalf("want the changed file refused, got %v", diags)
	}
}

// A value that was unknown at plan skips the schema's ExactlyOneOf, and apply
// does not validate again, so the upload refuses a file that resolved to both
// values or to neither instead of publishing the wrong bytes.
func TestUploadRefusesBothOrNeitherContent(t *testing.T) {
	for name, f := range map[string]BetaSkillFileModel{
		"both":    {Path: types.StringValue("notes/SKILL.md"), Content: types.StringValue(manifest("notes")), Source: types.StringValue("SKILL.md")},
		"neither": {Path: types.StringValue("notes/SKILL.md"), Content: types.StringNull(), Source: types.StringNull()},
	} {
		_, err := skillFiles(&BetaSkillModel{Files: []BetaSkillFileModel{f}})
		if err == nil || !strings.Contains(err.Error(), `"notes/SKILL.md"`) || !strings.Contains(err.Error(), "exactly one") {
			t.Errorf("%s: want an error naming the file, got %v", name, err)
		}
	}
}

// A path is the part's filename in the upload, so one that could break out of
// that header is refused at apply too, where an unknown-at-plan file set gets
// no earlier validation.
func TestUploadRefusesHeaderBreakingPaths(t *testing.T) {
	for name, p := range map[string]string{
		"line break":   "notes/a\r\nContent-Disposition: form-data; name=\"x\".md",
		"bare newline": "notes/a\n.md",
		"nul":          "notes/a\x00.md",
	} {
		files := []BetaSkillFileModel{
			{Path: types.StringValue("notes/SKILL.md"), Content: types.StringValue(manifest("notes")), Source: types.StringNull()},
			{Path: types.StringValue(p), Content: types.StringValue("x"), Source: types.StringNull()},
		}
		_, err := skillFiles(&BetaSkillModel{Files: files})
		if err == nil || !strings.Contains(err.Error(), "line breaks") {
			t.Errorf("%s: want the path refused, got %v", name, err)
		}
	}
}

func TestRenameCheckReadsASourceManifest(t *testing.T) {
	dir := t.TempDir()
	before := writeFile(t, dir, "before.md", []byte(manifest("notes")))
	after := writeFile(t, dir, "after.md", []byte(manifest("notes-v2")))
	plan := unprotectedSkillWith(t, map[string]string{"notes-v2/SKILL.md": "source:" + after})

	// State that holds the manifest's text gives the old name. The new name is
	// read from the file on disk.
	m := modifyPlan(t, unprotectedSkillWith(t, map[string]string{"notes/SKILL.md": manifest("notes")}), plan)
	if m.Diagnostics.HasError() || len(m.RequiresReplace) != 1 {
		t.Fatalf("rename through a source manifest: replace %v, %v", m.RequiresReplace, m.Diagnostics)
	}

	// State whose manifest comes from source holds no text, and the file on
	// disk is not read for the old name. With no recorded name, the API judges.
	m = modifyPlan(t, unprotectedSkillWith(t, map[string]string{"notes/SKILL.md": "source:" + before}), plan)
	if m.Diagnostics.HasError() || len(m.RequiresReplace) != 0 {
		t.Fatalf("without a recorded name the old name is unknown: replace %v, %v", m.RequiresReplace, m.Diagnostics)
	}
}

// failingAPI is a client for an API that answers every request with status and
// records what was asked. It keeps the SDK's own retries, as the provider's
// client does, and asks for no wait between them.
func failingAPI(t *testing.T, status int, asked *[]string) *anthropic.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.Method+" "+r.URL.Path)
		w.Header().Set("content-type", "application/json")
		w.Header().Set("retry-after", "0")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"request failed"}}`))
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"))
	return &c
}

// The API makes a new skill, or a new version, for every create request it
// receives, and a request that fails with a server error may have been carried
// out, so the Go SDK must not send it again. A 429 was refused, so it may.
// Only the server error leaves a skill that Terraform may not track, so only
// it warns.
func TestCreatesAreSentAgainOnARateLimitNotAServerError(t *testing.T) {
	cases := map[string]struct {
		status, sends int
		warns         bool
	}{
		"server_error": {http.StatusInternalServerError, 1, true},
		"rate_limited": {http.StatusTooManyRequests, 3, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			schema := ResourceSchema(ctx)
			var asked []string
			r := &BetaSkillResource{client: failingAPI(t, tc.status, &asked)}

			plan := skillValue(t, map[string]tftypes.Value{"file": fileSet(t, map[string]string{"notes/SKILL.md": manifest("notes")})})
			created := resource.CreateResponse{State: tfsdk.State{Raw: nullSkill(t), Schema: schema}}
			r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Raw: plan, Schema: schema}}, &created)
			if want := slices.Repeat([]string{"POST /v1/skills"}, tc.sends); !created.Diagnostics.HasError() || !slices.Equal(asked, want) {
				t.Errorf("a failed create: want an error after %v, got %v after %v", want, created.Diagnostics, asked)
			}
			if warned := created.Diagnostics.WarningsCount() > 0; warned != tc.warns {
				t.Errorf("a failed create: want a warning that the skill may exist: %v, got %v", tc.warns, created.Diagnostics)
			}

			asked = nil
			state := skillWith(t, map[string]string{"notes/SKILL.md": manifest("notes")})
			plan = skillWith(t, map[string]string{"notes/SKILL.md": manifest("notes") + "edited\n"})
			updated := resource.UpdateResponse{State: tfsdk.State{Raw: state, Schema: schema}}
			r.Update(ctx, resource.UpdateRequest{
				Plan:  tfsdk.Plan{Raw: plan, Schema: schema},
				State: tfsdk.State{Raw: state, Schema: schema},
			}, &updated)
			if want := slices.Repeat([]string{"POST /v1/skills/skill_1/versions"}, tc.sends); !updated.Diagnostics.HasError() || !slices.Equal(asked, want) {
				t.Errorf("a failed version publish: want an error after %v, got %v after %v", want, updated.Diagnostics, asked)
			}
		})
	}
}

// Terraform tracks a skill by its id. A create answered with a success status
// but no id fails, warns that the skill may exist, and saves nothing.
func TestACreateAnsweredWithoutAnIDSavesNothing(t *testing.T) {
	for name, body := range map[string]string{
		"empty_object": `{}`,
		"null":         `null`,
		"empty_id":     `{"id":"","type":"skill"}`,
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			schema := ResourceSchema(ctx)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("content-type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			t.Cleanup(srv.Close)
			client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"))
			r := &BetaSkillResource{client: &client}

			plan := skillValue(t, map[string]tftypes.Value{"file": fileSet(t, map[string]string{"notes/SKILL.md": manifest("notes")})})
			created := resource.CreateResponse{State: tfsdk.State{Raw: nullSkill(t), Schema: schema}}
			r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Raw: plan, Schema: schema}}, &created)

			if errs := created.Diagnostics.Errors(); len(errs) != 1 || errs[0].Summary() != "Unexpected response from the Anthropic API" ||
				!strings.Contains(errs[0].Detail(), "the response has no id") {
				t.Errorf("want one error that the response has no id, got %v", created.Diagnostics)
			}
			if warns := created.Diagnostics.Warnings(); len(warns) != 1 || warns[0].Summary() != "The resource may have been created" {
				t.Errorf("want one warning that the skill may exist, got %v", created.Diagnostics)
			}
			if !created.State.Raw.IsNull() {
				t.Errorf("want no state, got %s", created.State.Raw)
			}
		})
	}
}

// A refresh or a new version answered with a success status and the body `null`
// fails and leaves the state as it was. Only a create warns that the skill may
// exist, because here Terraform already tracks it.
func TestANullAnswerLeavesATrackedSkillAsItWas(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`null`))
	}))
	t.Cleanup(srv.Close)
	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"))
	r := &BetaSkillResource{client: &client}
	state := tfsdk.State{Raw: skillWith(t, map[string]string{"notes/SKILL.md": manifest("notes")}), Schema: schema}
	refused := func(doing string, diags diag.Diagnostics, after tfsdk.State) {
		t.Helper()
		if errs := diags.Errors(); len(errs) != 1 || errs[0].Summary() != "Unexpected response from the Anthropic API" || diags.WarningsCount() != 0 {
			t.Errorf("%s: want one error about the response and no warning, got %v", doing, diags)
		}
		if !after.Raw.Equal(state.Raw) {
			t.Errorf("%s: the state changed:\n%s\nwant\n%s", doing, after.Raw, state.Raw)
		}
	}

	read := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &read)
	refused("refresh", read.Diagnostics, read.State)

	plan := tfsdk.Plan{Raw: skillWith(t, map[string]string{"notes/SKILL.md": manifest("notes") + "edited\n"}), Schema: schema}
	updated := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &updated)
	refused("new version", updated.Diagnostics, updated.State)
}

// skillAPI is a client for an API that holds one skill. It records each request
// with the anthropic-beta header that came with it, and refuses the value
// "refused".
func skillAPI(t *testing.T, asked *[]string) *anthropic.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		betas := r.Header.Get("anthropic-beta")
		*asked = append(*asked, r.Method+" "+r.URL.Path+" "+betas)
		w.Header().Set("content-type", "application/json")
		switch {
		case betas == "refused":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"unexpected value in anthropic-beta"}}`))
		case strings.HasSuffix(r.URL.Path, "/versions"):
			_, _ = w.Write([]byte(`{"id":"skver_02next","type":"skill_version","created_at":"2026-09-04T12:00:00Z"}`))
		default:
			_, _ = w.Write([]byte(`{"id":"skill_1","type":"skill","display_name":"notes","latest_version_id":"skver_01prior",
				"source":{"type":"custom"},"created_at":"2026-09-03T12:00:00Z","updated_at":"2026-09-03T12:00:00Z"}`))
		}
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"))
	return &c
}

// skillWithBetas is an unprotected skill as skillAPI holds it, with one file
// and one value in `betas`.
func skillWithBetas(t *testing.T, body, beta string) tftypes.Value {
	return skillValue(t, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "skill_1"),
		"file":                fileSet(t, map[string]string{"notes/SKILL.md": manifest("notes") + body}),
		"betas":               tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, beta)}),
		"deletion_protection": tftypes.NewValue(tftypes.Bool, false),
		"latest_version_id":   tftypes.NewValue(tftypes.String, "skver_01prior"),
		"updated_at":          tftypes.NewValue(tftypes.String, "2026-09-03T12:00:00Z"),
	})
}

// emptyPrivate gives a response the empty private state that the framework
// gives it. The framework's own type is internal to it, so it cannot be named
// here.
func emptyPrivate[T any](private **T) { *private = new(T) }

// A create and a new version send the planned list. A refresh and a destroy
// have no plan to read, so they send the list in state.
func TestEachRequestSendsTheSkillsBetas(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	var asked []string
	r := &BetaSkillResource{client: skillAPI(t, &asked)}
	state := tfsdk.State{Raw: skillWithBetas(t, "", "stored"), Schema: schema}
	plan := tfsdk.Plan{Raw: skillWithBetas(t, "edited\n", "planned"), Schema: schema}
	sent := func(doing string, diags diag.Diagnostics, want string) {
		t.Helper()
		if diags.HasError() || !slices.Equal(asked, []string{want}) {
			t.Errorf("%s: want %q, got %q (%v)", doing, want, asked, diags)
		}
		asked = nil
	}

	created := resource.CreateResponse{State: tfsdk.State{Raw: nullSkill(t), Schema: schema}}
	emptyPrivate(&created.Private)
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &created)
	sent("create", created.Diagnostics, "POST /v1/skills planned")

	updated := resource.UpdateResponse{State: state}
	emptyPrivate(&updated.Private)
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &updated)
	sent("update", updated.Diagnostics, "POST /v1/skills/skill_1/versions planned")

	read := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &read)
	sent("read", read.Diagnostics, "GET /v1/skills/skill_1 stored")

	deleted := resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, &deleted)
	sent("delete", deleted.Diagnostics, "DELETE /v1/skills/skill_1 stored")
}

// The list is not part of a skill's version, so a change to it alone publishes
// nothing. The apply reads the skill with the planned list, and a list that the
// API refuses stays out of state, where it would fail every later refresh.
func TestAChangeToBetasAlonePublishesNothing(t *testing.T) {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	var asked []string
	r := &BetaSkillResource{client: skillAPI(t, &asked)}
	state := skillWithBetas(t, "", "stored")
	update := func(plan tftypes.Value) resource.UpdateResponse {
		asked = nil
		resp := resource.UpdateResponse{State: tfsdk.State{Raw: state, Schema: schema}}
		r.Update(ctx, resource.UpdateRequest{
			Plan:  tfsdk.Plan{Raw: plan, Schema: schema},
			State: tfsdk.State{Raw: state, Schema: schema},
		}, &resp)
		return resp
	}

	plan := skillWithBetas(t, "", "planned")
	m := modifyPlan(t, state, plan)
	if m.Diagnostics.HasError() || len(m.RequiresReplace) != 0 || !m.Plan.Raw.Equal(plan) {
		t.Fatalf("the plan must change nothing else: %v, replace %v\n%s\nwant\n%s", m.Diagnostics, m.RequiresReplace, m.Plan.Raw, plan)
	}
	updated := update(plan)
	if want := []string{"GET /v1/skills/skill_1 planned"}; updated.Diagnostics.HasError() || !slices.Equal(asked, want) {
		t.Errorf("want %q, got %q (%v)", want, asked, updated.Diagnostics)
	}
	if !updated.State.Raw.Equal(plan) {
		t.Errorf("the applied state differs from the plan:\n%s\nwant\n%s", updated.State.Raw, plan)
	}

	updated = update(skillWithBetas(t, "", "refused"))
	if want := []string{"GET /v1/skills/skill_1 refused"}; !updated.Diagnostics.HasError() || !slices.Equal(asked, want) {
		t.Errorf("a refused list: want an error after %q, got %v after %q", want, updated.Diagnostics, asked)
	}
	if !updated.State.Raw.Equal(state) {
		t.Errorf("a refused list must leave the state as it was:\n%s\nwant\n%s", updated.State.Raw, state)
	}
}

// fakePrivate stands in for the framework's private state.
type fakePrivate map[string][]byte

func (f fakePrivate) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return f[key], nil
}

func (f fakePrivate) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	if len(value) == 0 {
		delete(f, key)
	} else {
		f[key] = value
	}
	return nil
}

func TestPublishedNameIsRecorded(t *testing.T) {
	ctx := context.Background()
	fromSource := &BetaSkillModel{Files: []BetaSkillFileModel{
		{Path: types.StringValue("notes/SKILL.md"), Content: types.StringNull(), Source: types.StringValue("SKILL.md")},
	}}
	private := fakePrivate{}

	// The recorded name is what a source manifest's old name comes from.
	if diags := recordName(ctx, private, "notes"); diags.HasError() || string(private[nameKey]) != `"notes"` {
		t.Fatalf("recorded %q, %v", private[nameKey], diags)
	}
	if name, status := publishedName(ctx, private, fromSource); name != "notes" || status != nameReadable {
		t.Errorf("publishedName = %q, %v", name, status)
	}

	// Recording no name removes the record, and state's text is the fallback.
	if diags := recordName(ctx, private, ""); diags.HasError() || len(private) != 0 {
		t.Fatalf("after recording no name: %v, %v", private, diags)
	}
	if _, status := publishedName(ctx, private, fromSource); status != nameUnreadable {
		t.Errorf("no record and no text: status = %v", status)
	}
	fromText := &BetaSkillModel{Files: []BetaSkillFileModel{
		{Path: types.StringValue("notes/SKILL.md"), Content: types.StringValue(manifest("notes")), Source: types.StringNull()},
	}}
	if name, status := publishedName(ctx, private, fromText); name != "notes" || status != nameReadable {
		t.Errorf("name from state's text = %q, %v", name, status)
	}
}
