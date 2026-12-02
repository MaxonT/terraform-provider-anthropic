// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Hand-written anthropic_beta_skill resource. A skill's files are uploaded as a
// named multipart directory; skill contents are immutable per version, so any
// file change publishes a NEW version rather than updating in place.
package beta_skill

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/deletionprotection"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ resource.ResourceWithConfigure = (*BetaSkillResource)(nil)
var _ resource.ResourceWithImportState = (*BetaSkillResource)(nil)
var _ resource.ResourceWithValidateConfig = (*BetaSkillResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaSkillResource)(nil)

var protection = deletionprotection.Kind{
	Noun: "skill",
	Verb: "delete",
	Loss: "Deleting a skill deletes every version, and that cannot be undone. " +
		"Agents that still reference it, or pin one of its versions, stop working at their next session.",
	AfterImport:     "An import records no files, so the next apply publishes the configured files as a new version of that skill.",
	WarnUnprotected: true,
}

func NewResource() resource.Resource {
	return &BetaSkillResource{}
}

type BetaSkillResource struct {
	client *anthropic.Client
}

func (r *BetaSkillResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_skill"
}

func (r *BetaSkillResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}
	r.client = client
}

// ValidateConfig applies the upload's layout rules (one SKILL.md directly
// inside a single top-level directory) at plan time; the API enforces the
// same rules, but only once an apply is already under way.
func (r *BetaSkillResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if !filesKnown(req.Config.Raw) {
		return
	}
	var data BetaSkillModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	paths, ok := knownPaths(&data)
	if !ok || len(paths) == 0 {
		return // unknown until apply, or none, which is for the plan to judge
	}
	if _, err := skillMD(paths); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("file"), "Invalid skill file layout", err.Error())
	}
}

// ModifyPlan reports a plan that deletes the skill, plans what follows from its
// files, refuses a plan that publishes none, and replans what a new version
// changes.
func (r *BetaSkillResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	protection.CheckPlan(ctx, req, resp, path.Root("display_name"))
	if req.Plan.Raw.IsNull() || resp.Diagnostics.HasError() {
		return
	}
	planFiles(ctx, req, resp)
	if resp.Diagnostics.HasError() || nothingToPublish(resp.Plan.Raw, req.State.Raw) {
		return
	}
	// From here on the plan publishes its files, and the API refuses an upload
	// with none. A plan that publishes nothing may have none: an imported skill
	// has no files until the configuration declares some.
	var files types.Set
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("file"), &files)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !files.IsUnknown() && len(files.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(path.Root("file"), "Invalid skill file layout",
			"the skill has no file blocks; add at least one, holding its SKILL.md (as \"<directory>/SKILL.md\")")
	}
	type_helpers.ReplanVolatile(ctx, req, resp, "latest_version_id", "updated_at")
}

// nothingToPublish reports whether a plan matches state in everything but
// `betas` and `deletion_protection`, which are not part of a skill's version.
func nothingToPublish(plan, state tftypes.Value) bool {
	return type_helpers.EqualIgnoringVolatile(plan, state, "betas", "deletion_protection")
}

// planFiles hashes the files that come from `source`, and turns a skill rename
// into a replacement.
//
// Terraform cannot see inside a source file, so a changed file leaves the
// configuration as it was. Its hash in source_sha256 is what makes the change
// show in the plan, and what the apply checks the file against.
//
// The API derives a skill's identity from the `name` in SKILL.md's frontmatter
// and refuses a version whose name differs from the first version's, so
// publishing a rename in place can only fail mid-apply. Planning it as a
// replacement says up front what a rename costs (the old skill and its versions
// are deleted).
//
// The API compares names after normalizing them (case, spacing, punctuation)
// and, when creating, requires the top-level directory to match; so a
// replacement is planned only when both names are already in canonical form,
// differ, and the new directory carries the new name. Every other difference —
// a respelling the API may treat as the same name, a rename the directory does
// not follow — is left to the API, which then rejects or accepts the new
// version without anything having been deleted.
func planFiles(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	updating := !req.State.Raw.IsNull()
	if !filesKnown(req.Plan.Raw) {
		unknown := customfield.UnknownMap[types.String](ctx)
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("source_sha256"), unknown)...)
		if updating {
			warnRenameCheckDeferred(resp)
		}
		return
	}
	var plan BetaSkillModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	hashes, known, err := sourceHashes(plan.Files)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("file"), "Cannot read a skill file", err.Error())
		return
	}
	planned := customfield.UnknownMap[types.String](ctx)
	if known {
		planned = hashesValue(ctx, hashes)
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("source_sha256"), planned)...)
	if !updating || resp.Diagnostics.HasError() {
		return
	}
	var state BetaSkillModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	after, dir, afterStatus := manifestName(&plan, fileBytes)
	if afterStatus == nameUnknown {
		warnRenameCheckDeferred(resp)
		return
	}
	before, beforeStatus := publishedName(ctx, req.Private, &state)
	if beforeStatus != nameReadable || afterStatus != nameReadable || before == after {
		return
	}
	if skillSlug.MatchString(before) && skillSlug.MatchString(after) && after == dir {
		resp.RequiresReplace = append(resp.RequiresReplace, path.Root("file"))
		protection.CheckReplace(ctx, req, resp, path.Root("file"),
			"SKILL.md's frontmatter name changes. A skill keeps one name across all of its versions, "+
				"so the change cannot be published as a new version.")
	}
}

// warnRenameCheckDeferred explains, while the files are still unknown, what a
// rename discovered at apply time will do: Terraform cannot turn a planned
// in-place update into a replacement mid-apply, so it stops before touching
// the skill and the next plan shows the replacement.
func warnRenameCheckDeferred(resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.AddAttributeWarning(path.Root("file"), "Skill files are not known yet",
		"Terraform cannot tell yet whether the name in SKILL.md changes. If it does, this apply stops with an "+
			"\"inconsistent final plan\" error and leaves the skill unchanged. The next plan shows the replacement.")
}

// filesKnown reports whether the set of `file` blocks is known as a whole. A
// dynamic "file" block over a for_each that is unknown until apply — or fed by
// a variable under `terraform validate` — makes the entire set one unknown
// value, which the model's []BetaSkillFileModel cannot hold: the plan-time checks
// step aside and apply, where everything is known, enforces the layout rules.
func filesKnown(raw tftypes.Value) bool {
	v, _, err := tftypes.WalkAttributePath(raw, tftypes.NewAttributePath().WithAttributeName("file"))
	if err != nil {
		return false
	}
	files, ok := v.(tftypes.Value)
	return ok && files.IsKnown()
}

// knownPaths lists the declared file paths, reporting false while any is
// still unknown (interpolated from something not yet applied).
func knownPaths(m *BetaSkillModel) ([]string, bool) {
	paths := make([]string, 0, len(m.Files))
	for _, f := range m.Files {
		if f.Path.IsUnknown() {
			return nil, false
		}
		paths = append(paths, f.Path.ValueString())
	}
	return paths, true
}

type nameStatus int

const (
	nameUnreadable nameStatus = iota // no valid layout, or a name frontmatterName will not vouch for
	nameUnknown                      // paths or the manifest's content are not known until apply
	nameReadable
)

// manifestName is the frontmatter name of the SKILL.md among the model's
// files and the top-level directory it sits in, when the layout is valid and
// the name is plainly readable. read supplies each file's bytes.
func manifestName(m *BetaSkillModel, read fileReader) (name, dir string, status nameStatus) {
	paths, ok := knownPaths(m)
	if !ok {
		return "", "", nameUnknown
	}
	dir, err := skillMD(paths)
	if err != nil {
		return "", "", nameUnreadable
	}
	for _, f := range m.Files {
		if f.Path.ValueString() == dir+"/SKILL.md" {
			text, known, err := read(f)
			if !known {
				return "", dir, nameUnknown
			}
			if err != nil {
				return "", dir, nameUnreadable
			}
			if name, ok := frontmatterName(string(text)); ok {
				return name, dir, nameReadable
			}
			return "", dir, nameUnreadable
		}
	}
	return "", dir, nameUnreadable
}

// stateBytes is a file's content as state records it: the text of `content`.
// State holds no content for a file that comes from `source`, and the file on
// disk may already hold the next version, so that file is unreadable here.
func stateBytes(f BetaSkillFileModel) ([]byte, bool, error) {
	if !f.Source.IsNull() {
		return nil, true, errors.New("state holds no content for a file that comes from source")
	}
	return []byte(f.Content.ValueString()), !f.Content.IsUnknown(), nil
}

// nameKey is the private state key that holds the skill's name, as a JSON
// string, from the SKILL.md of the last version this provider published.
const nameKey = "skill_name"

// privateReader and privateWriter are the parts of the framework's private
// state that the name record uses. The framework's own type is internal to it,
// so it cannot be named here.
type privateReader interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type privateWriter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// publishedName is the skill's name as last published. It is the name the
// provider recorded when it published, or, when none was recorded, the name in
// the SKILL.md text that state holds.
func publishedName(ctx context.Context, private privateReader, state *BetaSkillModel) (string, nameStatus) {
	if raw, diags := private.GetKey(ctx, nameKey); !diags.HasError() && len(raw) > 0 {
		var name string
		if json.Unmarshal(raw, &name) == nil && name != "" {
			return name, nameReadable
		}
	}
	name, _, status := manifestName(state, stateBytes)
	return name, status
}

// recordName stores name as the skill's published name, or removes the record
// when the uploaded SKILL.md had no name that frontmatterName vouches for.
func recordName(ctx context.Context, private privateWriter, name string) diag.Diagnostics {
	if name == "" {
		return private.SetKey(ctx, nameKey, nil)
	}
	raw, _ := json.Marshal(name) // a string always marshals
	return private.SetKey(ctx, nameKey, raw)
}

// upload is the file set as it is sent: the multipart parts, the SHA-256 of
// each file that comes from `source`, and the name in the uploaded SKILL.md.
type upload struct {
	parts  []io.Reader
	hashes map[string]string
	name   string // empty when frontmatterName does not vouch for one
}

// skillFiles reads the model's files into the multipart parts the SDK uploads,
// deterministically ordered so uploads are stable across runs. Each hash is of
// the bytes in the part, so it describes exactly what is published.
func skillFiles(m *BetaSkillModel) (upload, error) {
	items := make([]BetaSkillFileModel, len(m.Files))
	copy(items, m.Files)
	sort.Slice(items, func(i, j int) bool { return items[i].Path.ValueString() < items[j].Path.ValueString() })
	paths := make([]string, len(items))
	for i, f := range items {
		paths[i] = f.Path.ValueString()
	}
	dir, layoutErr := skillMD(paths)

	u := upload{parts: make([]io.Reader, 0, len(items)), hashes: map[string]string{}}
	for _, f := range items {
		// The schema's ExactlyOneOf skips a block while either value is unknown
		// at plan, and apply does not validate again.
		if f.Content.IsNull() == f.Source.IsNull() {
			return upload{}, fmt.Errorf("file %q must set exactly one of content and source", f.Path.ValueString())
		}
		// Checked here as well as at plan: a file set that was unknown at plan
		// is not validated again before the upload.
		if err := validPath(f.Path.ValueString()); err != nil {
			return upload{}, err
		}
		content, _, err := fileBytes(f)
		if err != nil {
			return upload{}, err
		}
		if !f.Source.IsNull() {
			u.hashes[f.Path.ValueString()] = sha256Hex(content)
		}
		if layoutErr == nil && f.Path.ValueString() == dir+"/SKILL.md" {
			if name, ok := frontmatterName(string(content)); ok {
				u.name = name
			}
		}
		u.parts = append(u.parts, anthropic.File(bytes.NewReader(content), f.Path.ValueString(), ""))
	}
	return u, nil
}

// unchangedSincePlan fails when a file that comes from `source` is not the file
// the plan hashed. Publishing it would publish content the plan did not show.
// Terraform plans the resource again when the apply starts, and refuses a hash
// that differs from the saved plan. This check covers a change made after that.
func unchangedSincePlan(planned customfield.Map[types.String], hashes map[string]string) error {
	if planned.IsNull() || planned.IsUnknown() {
		return nil
	}
	for p, v := range planned.Elements() {
		want, ok := v.(types.String)
		if !ok || want.IsUnknown() {
			continue
		}
		if hashes[p] != want.ValueString() {
			return fmt.Errorf("file %q changed after the plan. Run the plan again to publish the file as it is now.", p)
		}
	}
	return nil
}

// prepareUpload reads the files for a create or an update, checks them against
// the plan, and records their hashes in m.
func prepareUpload(ctx context.Context, m *BetaSkillModel) (upload, diag.Diagnostics) {
	var diags diag.Diagnostics
	u, err := skillFiles(m)
	if err != nil {
		diags.AddAttributeError(path.Root("file"), "Invalid skill file content", err.Error())
		return upload{}, diags
	}
	if err := unchangedSincePlan(m.SourceSHA256, u.hashes); err != nil {
		diags.AddAttributeError(path.Root("file"), "A skill file changed after the plan", err.Error())
		return upload{}, diags
	}
	m.SourceSHA256 = hashesValue(ctx, u.hashes)
	return u, diags
}

func (r *BetaSkillResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaSkillModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	u, diags := prepareUpload(ctx, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	params := anthropic.BetaSkillNewParams{Files: u.parts, Betas: customfield.Strings(data.Betas)}
	if !data.DisplayName.IsNull() && !data.DisplayName.IsUnknown() {
		params.DisplayName = anthropic.String(data.DisplayName.ValueString())
	}
	skill, err := r.client.Beta.Skills.New(ctx, params)
	if err != nil {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, err, nil)...)
		return
	}
	// Terraform tracks a skill by its id, so a response without one is not saved.
	if skill == nil || skill.ID == "" {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, apierror.ErrNoID, nil)...)
		return
	}
	applySkill(data, skill)
	apijson.ResolveUnknowns(ctx, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	resp.Diagnostics.Append(recordName(ctx, resp.Private, u.name)...)
}

func (r *BetaSkillResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaSkillModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var raw *http.Response
	skill, err := r.client.Beta.Skills.Get(ctx, data.ID.ValueString(), anthropic.BetaSkillGetParams{Betas: customfield.Strings(data.Betas)}, option.WithResponseInto(&raw))
	if err != nil {
		if isNotFound(err) {
			resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	// The body `null` describes no skill, so the refresh fails and state stays as it was.
	if skill == nil {
		resp.Diagnostics.Append(apierror.Explain(apierror.ErrNoID, nil)...)
		return
	}
	// File contents cannot be read back, so the prior state stands in for
	// them — but only while the live version is the one this state describes.
	// A version published outside Terraform means the live files are unknown:
	// forget the recorded files so the plan re-publishes the declared ones,
	// instead of reporting a tampered skill as converged.
	if prior := data.LatestVersion; !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" &&
		skill.LatestVersionID != prior.ValueString() {
		// The id and both versions are the server's text: scrubbed of the
		// request's credentials and shown as tokens, like every other
		// server string that reaches a diagnostic.
		secrets := requestSecrets(raw)
		resp.Diagnostics.AddWarning("Skill changed outside Terraform",
			fmt.Sprintf("Skill %s is at version %s, but this configuration last applied version %s. "+
				"Terraform cannot show what changed. The next apply publishes the configured files as a new version.",
				logging.RedactedToken(data.ID.ValueString(), secrets, 64), logging.RedactedToken(skill.LatestVersionID, secrets, 64), logging.RedactedToken(prior.ValueString(), secrets, 64)))
		data.Files = nil
		data.SourceSHA256 = customfield.NullMap[types.String](ctx)
	}
	applySkill(data, skill)
	// State from before the attribute existed holds null: record the default.
	data.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(data.DeletionProtection))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaSkillResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state *BetaSkillModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if nothingToPublish(req.Plan.Raw, req.State.Raw) {
		// Every later refresh and the destroy send the list in state, so a list
		// that the API refuses must fail here.
		if !plan.Betas.Equal(state.Betas) {
			_, err := r.client.Beta.Skills.Get(ctx, plan.ID.ValueString(), anthropic.BetaSkillGetParams{Betas: customfield.Strings(plan.Betas)})
			if err != nil {
				resp.Diagnostics.Append(apierror.Explain(err, nil)...)
				return
			}
		}
		// This path skips ResolveUnknowns, and state may not hold an unknown.
		plan.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(plan.DeletionProtection))
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}
	// Skill contents are immutable per version: any file change publishes a
	// new version. (display_name is create-only and forces replacement.)
	u, diags := prepareUpload(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	params := anthropic.BetaSkillVersionNewParams{Files: u.parts, Betas: customfield.Strings(plan.Betas)}
	ver, err := r.client.Beta.Skills.Versions.New(ctx, state.ID.ValueString(), params)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	// The body `null` names no version to record, so the update fails and state stays as it was.
	if ver == nil {
		resp.Diagnostics.Append(apierror.Explain(apierror.ErrNoID, nil)...)
		return
	}
	plan.ID = state.ID
	plan.CreatedAt = state.CreatedAt
	plan.Source = state.Source
	plan.Type = state.Type
	plan.LatestVersion = types.StringValue(ver.ID)
	plan.UpdatedAt = timestamp(ver.JSON.CreatedAt, ver.CreatedAt)
	apijson.ResolveUnknowns(ctx, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(recordName(ctx, resp.Private, u.name)...)
}

func (r *BetaSkillResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaSkillModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if deletionprotection.IsProtected(data.DeletionProtection) {
		resp.Diagnostics.AddError(protection.Summary(), protection.DeleteRefused())
		return
	}
	// Deleting the skill takes every published version with it. Destroy is
	// idempotent, like every generated resource: a 404 means the skill is
	// already gone (deleted out of band, by a concurrent run, or between
	// refresh and apply), so it counts as done.
	if _, err := r.client.Beta.Skills.Delete(ctx, data.ID.ValueString(), anthropic.BetaSkillDeleteParams{Betas: customfield.Strings(data.Betas)}); err != nil && !isNotFound(err) {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
}

// requestSecrets collects the credentials the request behind resp carried
// (headers and URL), for scrubbing out of any server text shown to the user.
func requestSecrets(resp *http.Response) []string {
	if resp == nil || resp.Request == nil {
		return nil
	}
	return append(logging.HeaderSecrets(resp.Request.Header), logging.URLSecrets(resp.Request.URL)...)
}

// isNotFound reports whether err is the API's 404.
func isNotFound(err error) bool {
	var apierr *anthropic.Error
	return errors.As(err, &apierr) && apierr.StatusCode == 404
}

func (r *BetaSkillResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Contents are write-only; an imported skill has no file blocks until
	// the user declares them in config.
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("deletion_protection"), deletionprotection.Default)...)
}

// applySkill records the server-computed fields from a create or get
// response.
func applySkill(m *BetaSkillModel, s *anthropic.BetaSkill) {
	m.ID = types.StringValue(s.ID)
	m.CreatedAt = timestamp(s.JSON.CreatedAt, s.CreatedAt)
	m.LatestVersion = types.StringValue(s.LatestVersionID)
	m.Source = types.StringValue(string(s.Source.Type))
	m.Type = types.StringValue(string(s.Type))
	m.UpdatedAt = timestamp(s.JSON.UpdatedAt, s.UpdatedAt)
	if s.DisplayName != "" {
		m.DisplayName = types.StringValue(s.DisplayName)
	}
}

// timestamp keeps the server's own spelling of a timestamp (the SDK parses it
// into a time.Time); state then matches the data sources and never shifts
// between refreshes over formatting.
func timestamp(f respjson.Field, t time.Time) types.String {
	if raw, err := strconv.Unquote(f.Raw()); err == nil {
		return types.StringValue(raw)
	}
	return types.StringValue(t.UTC().Format(time.RFC3339Nano))
}
