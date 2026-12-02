// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package deletionprotection

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	vault = Kind{Noun: "vault", Verb: "archive", Loss: "Archiving a vault cannot be undone."}

	regionT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"geo": tftypes.String}}
	vaultT  = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"deletion_protection": tftypes.Bool,
		"name":                tftypes.String,
		"size":                tftypes.Number,
		"region":              regionT,
	}}
	vaultSchema = schema.Schema{Attributes: map[string]schema.Attribute{
		"deletion_protection": vault.Attribute(),
		"name":                schema.StringAttribute{Required: true},
		"size":                schema.Int64Attribute{Optional: true},
		"region": schema.SingleNestedAttribute{Optional: true, Attributes: map[string]schema.Attribute{
			"geo": schema.StringAttribute{Optional: true},
		}},
	}}

	fixedName = path.Root("name")
	fixedSize = path.Root("size")
	fixedGeo  = path.Root("region").AtName("geo")
)

// vaultWith is a vault named "a" of size 1 in "us" with the given attributes
// replaced.
func vaultWith(changes map[string]tftypes.Value) tftypes.Value {
	attributes := map[string]tftypes.Value{
		"deletion_protection": tftypes.NewValue(tftypes.Bool, true),
		"name":                tftypes.NewValue(tftypes.String, "a"),
		"size":                tftypes.NewValue(tftypes.Number, 1),
		"region":              region("us"),
	}
	for name, value := range changes {
		attributes[name] = value
	}
	return tftypes.NewValue(vaultT, attributes)
}

func region(geo any) tftypes.Value {
	return tftypes.NewValue(regionT, map[string]tftypes.Value{"geo": tftypes.NewValue(tftypes.String, geo)})
}

func unprotected() map[string]tftypes.Value {
	return map[string]tftypes.Value{"deletion_protection": tftypes.NewValue(tftypes.Bool, false)}
}

func absent() tftypes.Value {
	return tftypes.NewValue(vaultT, nil)
}

func checkPlan(k Kind, state, plan, config tftypes.Value, fixed ...path.Path) diag.Diagnostics {
	req := resource.ModifyPlanRequest{
		State:  tfsdk.State{Raw: state, Schema: vaultSchema},
		Plan:   tfsdk.Plan{Raw: plan, Schema: vaultSchema},
		Config: tfsdk.Config{Raw: config, Schema: vaultSchema},
	}
	resp := resource.ModifyPlanResponse{Plan: req.Plan}
	k.CheckPlan(context.Background(), req, &resp, fixed...)
	return resp.Diagnostics
}

func at(diags diag.Diagnostics) path.Path {
	if len(diags) > 0 {
		if d, ok := diags[0].(diag.DiagnosticWithPath); ok {
			return d.Path()
		}
	}
	return path.Empty()
}

func TestIsProtected(t *testing.T) {
	for name, c := range map[string]struct {
		value types.Bool
		want  bool
	}{
		"on":      {types.BoolValue(true), true},
		"off":     {types.BoolValue(false), false},
		"null":    {types.BoolNull(), true},
		"unknown": {types.BoolUnknown(), true},
	} {
		t.Run(name, func(t *testing.T) {
			if got := IsProtected(c.value); got != c.want {
				t.Fatalf("IsProtected(%s) = %t, want %t", c.value, got, c.want)
			}
		})
	}
}

func TestNothingElseChanged(t *testing.T) {
	state := vaultWith(nil)

	if !NothingElseChanged(vaultWith(unprotected()), state) {
		t.Error("a plan that only turns protection off must count as nothing else changed")
	}
	if NothingElseChanged(vaultWith(map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "b")}), state) {
		t.Error("a plan that renames the vault must count as a change")
	}
	if !NothingElseChanged(vaultWith(map[string]tftypes.Value{"size": tftypes.NewValue(tftypes.Number, 2)}), state, "size") {
		t.Error("a plan that only changes an attribute no request body holds must count as nothing else changed")
	}
}

func TestDefaultPlan(t *testing.T) {
	for name, c := range map[string]struct {
		config, state types.Bool
		stateRaw      tftypes.Value
		want          types.Bool
	}{
		"configured off stays off":                   {types.BoolValue(false), types.BoolValue(true), vaultWith(nil), types.BoolUnknown()},
		"unconfigured on create is on":               {types.BoolNull(), types.BoolNull(), absent(), types.BoolValue(true)},
		"unconfigured after being off is on":         {types.BoolNull(), types.BoolValue(false), vaultWith(nil), types.BoolValue(true)},
		"state from before the attribute keeps null": {types.BoolNull(), types.BoolNull(), vaultWith(nil), types.BoolNull()},
	} {
		t.Run(name, func(t *testing.T) {
			req := planmodifier.BoolRequest{ConfigValue: c.config, StateValue: c.state, State: tfsdk.State{Raw: c.stateRaw, Schema: vaultSchema}}
			resp := planmodifier.BoolResponse{PlanValue: types.BoolUnknown()}

			vault.Attribute().PlanModifiers[0].PlanModifyBool(context.Background(), req, &resp)

			if !resp.PlanValue.Equal(c.want) {
				t.Fatalf("planned %s, want %s", resp.PlanValue, c.want)
			}
		})
	}
}

func TestCheckPlan(t *testing.T) {
	warning := Kind{Noun: "vault", Verb: "archive", Loss: vault.Loss, WarnUnprotected: true}
	renamed := map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "b")}
	resized := map[string]tftypes.Value{"size": tftypes.NewValue(tftypes.Number, 2)}
	moved := map[string]tftypes.Value{"region": region("eu")}
	unknownGeo := map[string]tftypes.Value{"region": region(tftypes.UnknownValue)}
	noGeo := map[string]tftypes.Value{"region": tftypes.NewValue(regionT, nil)}
	unconfigured := vaultWith(noGeo)
	offAndRenamed := vaultWith(map[string]tftypes.Value{"deletion_protection": tftypes.NewValue(tftypes.Bool, false), "name": tftypes.NewValue(tftypes.String, "b")})

	for name, c := range map[string]struct {
		kind                Kind
		state, plan, config tftypes.Value
		errors, warnings    int
		summary             string
		at                  path.Path
	}{
		"create":                            {kind: vault, state: absent(), plan: vaultWith(nil), config: vaultWith(nil)},
		"no change":                         {kind: vault, state: vaultWith(nil), plan: vaultWith(nil), config: vaultWith(nil)},
		"destroy while on":                  {kind: vault, state: vaultWith(nil), plan: absent(), config: absent(), errors: 1, summary: "Vault is protected from deletion", at: path.Root("deletion_protection")},
		"destroy of state before attribute": {kind: vault, state: vaultWith(map[string]tftypes.Value{"deletion_protection": tftypes.NewValue(tftypes.Bool, nil)}), plan: absent(), config: absent(), errors: 1, summary: "Vault is protected from deletion", at: path.Root("deletion_protection")},
		"destroy while off":                 {kind: vault, state: vaultWith(unprotected()), plan: absent(), config: absent()},
		"destroy while off, warned":         {kind: warning, state: vaultWith(unprotected()), plan: absent(), config: absent(), warnings: 1, summary: "This plan archives the vault"},
		"fixed string changes":              {kind: vault, state: vaultWith(nil), plan: vaultWith(renamed), config: vaultWith(renamed), errors: 1, summary: "Vault is protected from deletion", at: fixedName},
		"fixed number changes":              {kind: vault, state: vaultWith(nil), plan: vaultWith(resized), config: vaultWith(resized), errors: 1, summary: "Vault is protected from deletion", at: fixedSize},
		"fixed nested attribute changes":    {kind: vault, state: vaultWith(nil), plan: vaultWith(moved), config: vaultWith(moved), errors: 1, summary: "Vault is protected from deletion", at: fixedGeo},
		"fixed attribute not yet known":     {kind: vault, state: vaultWith(nil), plan: vaultWith(unknownGeo), config: vaultWith(unknownGeo), errors: 1, summary: "Vault is protected from deletion", at: fixedGeo},
		"fixed attribute not configured":    {kind: vault, state: vaultWith(nil), plan: unconfigured, config: unconfigured},
		"turned off in the same plan":       {kind: vault, state: vaultWith(nil), plan: offAndRenamed, config: offAndRenamed, errors: 1, summary: "Vault is protected from deletion", at: fixedName},
		"fixed attribute changes while off": {kind: vault, state: vaultWith(unprotected()), plan: offAndRenamed, config: offAndRenamed},
		"replaced while off, warned":        {kind: warning, state: vaultWith(unprotected()), plan: offAndRenamed, config: offAndRenamed, warnings: 1, summary: "This plan archives the vault", at: fixedName},
	} {
		t.Run(name, func(t *testing.T) {
			diags := checkPlan(c.kind, c.state, c.plan, c.config, fixedName, fixedSize, fixedGeo)

			if got := diags.ErrorsCount(); got != c.errors {
				t.Errorf("%d errors, want %d: %v", got, c.errors, diags)
			}
			if got := diags.WarningsCount(); got != c.warnings {
				t.Errorf("%d warnings, want %d: %v", got, c.warnings, diags)
			}
			if c.summary != "" && (len(diags) == 0 || diags[0].Summary() != c.summary) {
				t.Errorf("diagnostics %v, want summary %q", diags, c.summary)
			}
			if got := at(diags); !got.Equal(c.at) {
				t.Errorf("diagnostics at %q, want %q", got, c.at)
			}
		})
	}
}

func TestCheckPlanArgumentLeftOut(t *testing.T) {
	warning := Kind{Noun: "vault", Verb: "archive", Loss: vault.Loss, WarnUnprotected: true}
	fixedRegion := path.Root("region")
	size := func(v any) map[string]tftypes.Value {
		return map[string]tftypes.Value{"size": tftypes.NewValue(tftypes.Number, v)}
	}
	noSize := vaultWith(size(nil))
	noSizeOff := vaultWith(map[string]tftypes.Value{"deletion_protection": tftypes.NewValue(tftypes.Bool, false), "size": tftypes.NewValue(tftypes.Number, nil)})
	noGeo := vaultWith(map[string]tftypes.Value{"region": region(nil)})
	noRegion := vaultWith(map[string]tftypes.Value{"region": tftypes.NewValue(regionT, nil)})
	unknownRegion := vaultWith(map[string]tftypes.Value{"region": tftypes.NewValue(regionT, tftypes.UnknownValue)})

	for name, c := range map[string]struct {
		kind                Kind
		fixed               path.Path
		state, plan, config tftypes.Value
		errors, warnings    int
	}{
		"removed":                        {kind: vault, fixed: fixedSize, state: vaultWith(nil), plan: noSize, config: noSize, errors: 1},
		"removed from its object":        {kind: vault, fixed: fixedGeo, state: vaultWith(nil), plan: noGeo, config: noGeo, errors: 1},
		"removed object":                 {kind: vault, fixed: fixedRegion, state: vaultWith(nil), plan: noRegion, config: noRegion, errors: 1},
		"removed while off":              {kind: vault, fixed: fixedSize, state: vaultWith(unprotected()), plan: noSizeOff, config: noSizeOff},
		"removed while off, warned":      {kind: warning, fixed: fixedSize, state: vaultWith(unprotected()), plan: noSizeOff, config: noSizeOff, warnings: 1},
		"never set":                      {kind: vault, fixed: fixedSize, state: noSize, plan: noSize, config: noSize},
		"planned as it was":              {kind: vault, fixed: fixedSize, state: vaultWith(nil), plan: vaultWith(nil), config: noSize},
		"planned as not yet known":       {kind: vault, fixed: fixedSize, state: vaultWith(nil), plan: vaultWith(size(tftypes.UnknownValue)), config: noSize},
		"inside an object not yet known": {kind: vault, fixed: fixedGeo, state: vaultWith(nil), plan: unknownRegion, config: unknownRegion},
	} {
		t.Run(name, func(t *testing.T) {
			diags := checkPlan(c.kind, c.state, c.plan, c.config, c.fixed)

			if got := diags.ErrorsCount(); got != c.errors {
				t.Errorf("%d errors, want %d: %v", got, c.errors, diags)
			}
			if got := diags.WarningsCount(); got != c.warnings {
				t.Errorf("%d warnings, want %d: %v", got, c.warnings, diags)
			}
			for _, d := range diags {
				if placed, ok := d.(diag.DiagnosticWithPath); !ok || !placed.Path().Equal(c.fixed) {
					t.Errorf("diagnostic %v, want it at %s", d, c.fixed)
				}
			}
			for _, d := range diags.Errors() {
				if want := "set " + c.fixed.String() + " to the value it has in state."; !strings.Contains(d.Detail(), want) {
					t.Errorf("%q does not contain %q", d.Detail(), want)
				}
			}
		})
	}
}

// One refusal fails the plan, so a protected resource gets one. A warning does
// not, so each changed attribute gets its own.
func TestCheckPlanSeveralFixedChange(t *testing.T) {
	warning := Kind{Noun: "vault", Verb: "archive", Loss: vault.Loss, WarnUnprotected: true}
	both := func(protection bool) tftypes.Value {
		return vaultWith(map[string]tftypes.Value{
			"deletion_protection": tftypes.NewValue(tftypes.Bool, protection),
			"name":                tftypes.NewValue(tftypes.String, "b"),
			"size":                tftypes.NewValue(tftypes.Number, nil),
		})
	}

	for name, c := range map[string]struct {
		kind        Kind
		state, plan tftypes.Value
		errors      int
		at          []path.Path
	}{
		"protected":           {kind: vault, state: vaultWith(nil), plan: both(true), errors: 1, at: []path.Path{fixedName}},
		"unprotected, warned": {kind: warning, state: vaultWith(unprotected()), plan: both(false), at: []path.Path{fixedName, fixedSize}},
	} {
		t.Run(name, func(t *testing.T) {
			diags := checkPlan(c.kind, c.state, c.plan, c.plan, fixedName, fixedSize, fixedGeo)

			if got := diags.ErrorsCount(); got != c.errors {
				t.Errorf("%d errors, want %d: %v", got, c.errors, diags)
			}
			if len(diags) != len(c.at) {
				t.Fatalf("%d diagnostics, want %d: %v", len(diags), len(c.at), diags)
			}
			for i, d := range diags {
				if placed, ok := d.(diag.DiagnosticWithPath); !ok || !placed.Path().Equal(c.at[i]) {
					t.Errorf("diagnostic %v, want it at %s", d, c.at[i])
				}
			}
		})
	}
}

func TestRefusalsConjugateTheVerbAndCarryTheLoss(t *testing.T) {
	archive := Kind{Noun: "vault", Verb: "archive", Loss: "It is gone.", AfterImport: "Check the files."}
	remove := Kind{Noun: "skill", Verb: "delete", Loss: "It is gone."}
	renamed := vaultWith(map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "b")})
	noSize := vaultWith(map[string]tftypes.Value{"size": tftypes.NewValue(tftypes.Number, nil)})

	for name, c := range map[string]struct {
		message string
		want    []string
	}{
		"archive at delete":  {archive.DeleteRefused(), []string{"did not archive it", "archives the vault", "without archiving it", "It is gone.", "Check the files."}},
		"archive at plan":    {checkPlan(archive, vaultWith(nil), absent(), absent()).Errors()[0].Detail(), []string{"destroys the vault, which archives it", "without archiving it", "It is gone.", "Check the files."}},
		"archive at replace": {checkPlan(archive, vaultWith(nil), renamed, renamed, fixedName).Errors()[0].Detail(), []string{"name changes or is not known until apply, and", "it archives this one", "It is gone.", "To keep the vault, revert the change."}},
		"archive at removal": {checkPlan(archive, vaultWith(nil), noSize, noSize, fixedSize).Errors()[0].Detail(), []string{"size has a value in state and none in the configuration, and", "it archives this one", "It is gone.", "To keep the vault, set size to the value it has in state."}},
		"delete at delete":   {remove.DeleteRefused(), []string{"did not delete it", "deletes the skill", "without deleting it"}},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range c.want {
				if !strings.Contains(c.message, want) {
					t.Errorf("%q does not contain %q", c.message, want)
				}
			}
		})
	}
}
