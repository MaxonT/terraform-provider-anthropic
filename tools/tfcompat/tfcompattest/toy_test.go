// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompattest

// The mutation table is tfcompat's specification and the deletion test for
// every stage: each row is one change to internal/toy and everything the
// tool must say about it — a stage no row needs has not earned its place,
// and a row nothing catches is residue to write down. It is also the kit's
// own test: the identity row passes only if serving the base through the
// kit's wrapping is invisible to tfcompat.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	pschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"tfcompat"
	"tfcompat/internal/toy"
)

type S = rschema.Schema

var cases = []Case{
	{"identity", nil, false, nil}, // OLD against itself: fully exercised, nothing found
	{"attr_removed", Resource("toy_thing", func(s *S) { delete(s.Attributes, "color") }), false,
		[]Want{{"rejected", "toy_thing", "validate", `"color" is not expected`}, {"reference", "toy_thing", "validate", `named "color"`}}},
	{"type_changed", Resource("toy_thing", func(s *S) { s.Attributes["name"] = rschema.Int64Attribute{Required: true} }), true,
		[]Want{{"rejected", "toy_thing", "validate", "a number is required"}}},
	{"optional_to_required", Resource("toy_thing", func(s *S) { s.Attributes["color"] = rschema.StringAttribute{Required: true} }), true,
		[]Want{{"rejected", "toy_thing", "validate", `"color" is required`}}},
	{"optional_to_computed", Resource("toy_thing", func(s *S) { s.Attributes["color"] = rschema.StringAttribute{Computed: true} }), false,
		[]Want{{"rejected", "toy_thing", "validate", "read-only"}, {"values", "toy_thing", "fresh", "color: null → (known after apply)"}, {"values", "toy_thing", "live", "color: null → (known after apply)"}}}, // and a user who clears it, with other edits, no longer gets null
	{"requires_replace_added", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "color", func(a *rschema.StringAttribute) {
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplace())
		})
	}), false, []Want{{"worse", "toy_thing", "live", `NEW plans replace — replace_paths [["color"]]`}}},
	{"required_requires_replace", Resource("toy_thing", func(s *S) { Edit(s.Attributes, "name", replacing) }), false,
		[]Want{{"worse", "toy_thing", "live", `replace_paths [["name"]]`}}},
	{"tier_requires_replace", Resource("toy_thing", func(s *S) { Edit(s.Attributes, "tier", replacing) }), false,
		[]Want{{"worse", "toy_thing", "live", `replace_paths [["tier"]]`}}}, // one valid value: only the edits to and from absent can show it
	{"two_require_replace", Resource("toy_thing", func(s *S) { Edit(s.Attributes, "color", replacing); Edit(s.Attributes, "secret", replacing) }), false,
		[]Want{{"worse", "toy_thing", "live", `replace_paths [["color"]]`}, {"worse", "toy_thing", "live", `replace_paths [["secret"]]`}}}, // edited in one pack, which its two parts speak for: no third finding for the pair
	{"nested_required_requires_replace", Resource("toy_thing", func(s *S) {
		Edit(Within(s, "items"), "k", func(a *rschema.StringAttribute) {
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplace())
		})
	}), false, []Want{{"worse", "toy_thing", "live", `replace_paths [["items",0,"k"]]`}}},
	{"file_source_requires_replace", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "source", replacing)
	}), false, []Want{{"worse", "toy_thing", "live", `replace_paths [["source"]]`}}}, // planned only because the file it names is there
	{"list_member_requires_replace", Resource("toy_thing", func(s *S) {
		Edit(Within(s, "servers"), "url", replacing)
	}), false, []Want{{"worse", "toy_thing", "live", `replace_paths [["servers",0,"url"]]`}}}, // only edits show it, and a sibling's refusal must not cost this leaf its values
	{"default_changed", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "size", func(a *rschema.Int64Attribute) { a.Default = int64default.StaticInt64(2) })
	}), false, []Want{{"worse", "toy_thing", "live", "NEW plans update"}, {"values", "toy_thing", "fresh", "size: 1 → 2"}}},
	{"default_added", Resource("toy_thing", func(s *S) {
		s.Attributes["color"] = rschema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("blue")}
	}), false, []Want{{"worse", "toy_thing", "live", "NEW plans update"}, {"values", "toy_thing", "fresh", `color: null → "blue"`}}},
	{"default_removed", Resource("toy_thing", func(s *S) { Edit(s.Attributes, "size", func(a *rschema.Int64Attribute) { a.Default = nil }) }), false,
		[]Want{{"values", "toy_thing", "fresh", "size: 1 → (known after apply)"}}},
	{"nested_default_added", Resource("toy_thing", func(s *S) {
		Within(s, "cfg")["inner"] = rschema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("zzz")}
	}), false, []Want{{"worse", "toy_thing", "live", "NEW plans update"}, {"values", "toy_thing", "fresh", `cfg.inner: null → "zzz"`}}}, // only the config with cfg present and inner absent shows it, and only at plan
	{"default_empty_removed", Resource("toy_thing", func(s *S) {
		s.Attributes["hist"] = rschema.ListAttribute{Optional: true, ElementType: types.StringType}
	}), false, []Want{{"worse", "toy_thing", "live", "NEW plans update"}, {"values", "toy_thing", "fresh", "hist: [] → null"}}},
	{"enum_narrowed", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "mode", func(a *rschema.StringAttribute) {
			a.Validators = []validator.String{stringvalidator.OneOf("fast", "slow", "eco")}
		})
	}), false, []Want{{"rejected", "toy_thing", "validate", `got: "off"`}, {"rejected", "toy_thing", "validate", `got: "burst"`}}},
	{"items_max_one", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "items", func(a *rschema.ListNestedAttribute) { a.Validators = []validator.List{listvalidator.SizeAtMost(1)} })
	}), false, []Want{{"rejected", "toy_thing", "validate", "Attribute items list must contain at most 1 elements"}}}, // the two-element witness
	{"ports_nonempty", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "ports", func(a *rschema.ListAttribute) { a.Validators = []validator.List{listvalidator.SizeAtLeast(1)} })
	}), false, []Want{{"rejected", "toy_thing", "validate", "Attribute ports list must contain at least 1 elements"}}}, // the empty witness
	{"plan_requires_inner", ResourcePlan("toy_thing", func(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
		if req.Plan.Raw.IsNull() {
			return
		}
		var inner, keep types.String
		req.Config.GetAttribute(ctx, path.Root("cfg").AtName("inner"), &inner)
		req.Config.GetAttribute(ctx, path.Root("cfg").AtName("keep"), &keep)
		if !keep.IsNull() && inner.IsNull() {
			resp.Diagnostics.AddError("inner is required when cfg is set", "plan-time rule")
		}
	}), false, []Want{{"rejected", "toy_thing", "fresh", "inner is required when cfg is set"}}}, // an absent witness, at plan
	{"immutable_once_live", ResourcePlan("toy_thing", func(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
		if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
			return
		}
		var status, was, now types.String
		req.State.GetAttribute(ctx, path.Root("status"), &status)
		req.State.GetAttribute(ctx, path.Root("color"), &was)
		req.Plan.GetAttribute(ctx, path.Root("color"), &now)
		if !status.IsNull() && !was.Equal(now) {
			resp.Diagnostics.AddError("color cannot change once the thing is live", "plan-time rule keyed on computed state")
		}
	}), false, []Want{{"rejected", "toy_thing", "live", "color cannot change once the thing is live"}}}, // a rule keyed on computed state: edits sit on state OLD holds typed
	{"plan_rejects_slow", ResourcePlan("toy_thing", modeUnplannable("slow")), false,
		[]Want{{"rejected", "toy_thing", "live", "mode slow is no longer plannable"}}}, // the leaf's second value: planned when an existing thing is edited to it
	{"edit_beside_replace", ResourcePlan("toy_thing", func(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
		if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
			return
		}
		var was, now types.String
		req.State.GetAttribute(ctx, path.Root("token"), &was)
		req.Plan.GetAttribute(ctx, path.Root("token"), &now)
		if !was.Equal(now) {
			resp.Diagnostics.AddError("token cannot change while live", "an update-time rule; zone's replacement rides the same pack and must not hide it")
		}
	}), false, []Want{{"rejected", "toy_thing", "live", "token cannot change while live"}}}, // the deletion test for the replace split: without it this pack becomes a create and the rule never runs
	{"destroy_refused", ResourcePlan("toy_thing", destroyRefused(func(context.Context, tfsdk.State) bool { return true })), false,
		[]Want{{"rejected", "toy_thing", "destroy", "no longer destroyable"}}},
	{"destroy_refused_by_state", ResourcePlan("toy_thing", destroyRefused(func(ctx context.Context, state tfsdk.State) bool {
		var mode types.String
		state.GetAttribute(ctx, path.Root("mode"), &mode)
		return mode.ValueString() == "slow"
	})), false, []Want{{"rejected", "toy_thing", "destroy", "no longer destroyable"}}}, // a rule keyed on state, like protection: only an edit leaves slow there
	{"destroy_refused_unlocked", ResourcePlan("toy_other", destroyRefused(func(context.Context, tfsdk.State) bool { return true })), false,
		[]Want{{"rejected", "toy_other", "destroy", "no longer destroyable"}}}, // OLD refuses the rest of this type's destroys, so only states edited to unlocked can show it
	{"destroy_refused_as_old_did", ResourcePlan("toy_other", destroyRefused(func(ctx context.Context, state tfsdk.State) bool {
		var locked types.Bool
		state.GetAttribute(ctx, path.Root("locked"), &locked)
		return locked.ValueBool()
	})), false, nil}, // what OLD refuses too is not asked of NEW
	{"computed_removed", Resource("toy_thing", func(s *S) { delete(s.Attributes, "status") }), false,
		[]Want{{"reference", "toy_thing", "validate", `named "status"`}, {"values", "toy_thing", "live", `status: "tfcompat" → (gone)`}}},
	{"computed_to_optional", Resource("toy_thing", func(s *S) { s.Attributes["status"] = rschema.StringAttribute{Optional: true} }), false,
		[]Want{{"worse", "toy_thing", "live", `status: "tfcompat" → null`}, {"values", "toy_thing", "live", `status: "tfcompat" → null`}}}, // edits sit on typed state too, so they see it as well
	{"computed_type_changed", Resource("toy_thing", func(s *S) {
		s.Attributes["status"] = rschema.Int64Attribute{Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
	}), false, []Want{{"rejected", "toy_thing", "live", `AttributeName("status")`}}},
	{"object_member_removed", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "meta", func(a *rschema.ObjectAttribute) { a.AttributeTypes = map[string]attr.Type{"a": types.StringType} })
	}), false, []Want{{"reference", "toy_thing", "validate", `named "b"`}, {"values", "toy_thing", "live", "meta.b: 1 → (gone)"}}},
	{"nested_attr_removed", Resource("toy_thing", func(s *S) {
		cfg := Within(s, "cfg")
		delete(cfg, "inner")
		cfg["keep"] = rschema.StringAttribute{Optional: true} // its AtLeastOneOf named inner
	}), false, []Want{{"reference", "toy_thing", "validate", `named "inner"`}, {"values", "toy_thing", "live", `cfg.inner: "tfcompat" → (gone)`}, {"values", "toy_thing", "live", `cfg.inner: "tfcompat-2" → (gone)`}}},
	{"nested_attr_required", Resource("toy_thing", func(s *S) {
		Within(s, "cfg")["inner"] = rschema.StringAttribute{Required: true}
	}), false, []Want{{"rejected", "toy_thing", "fresh", `attribute "inner" is required`}}}, // only a config with keep set and inner absent shows it: cfg carries AtLeastOneOf(inner, keep); a shape, so it is planned, not validated apart
	{"nested_single_to_list", Resource("toy_thing", func(s *S) {
		s.Attributes["cfg"] = rschema.ListNestedAttribute{Optional: true, NestedObject: rschema.NestedAttributeObject{Attributes: Within(s, "cfg")}}
	}), false, []Want{{"rejected", "toy_thing", "validate", "list of object required"}, {"reference", "toy_thing", "validate", "cfg.inner — "}, {"reference", "toy_thing", "validate", "cfg.keep — "}}},
	{"list_to_set", Resource("toy_thing", func(s *S) {
		s.Attributes["items"] = rschema.SetNestedAttribute{Optional: true, NestedObject: rschema.NestedAttributeObject{Attributes: Within(s, "items")}}
	}), false, []Want{{"reference", "toy_thing", "validate", "items — Invalid index"}, {"reference", "toy_thing", "validate", "items.k — Invalid index"}, {"reference", "toy_thing", "validate", "items.v — Invalid index"}}},
	{"item_attr_removed", Resource("toy_thing", func(s *S) { delete(Within(s, "items"), "v") }), false,
		[]Want{{"reference", "toy_thing", "validate", `named "v"`}, {"values", "toy_thing", "live", `items[0].v: "tfcompat" → (gone)`}, {"values", "toy_thing", "live", `items[0].v: "tfcompat-2" → (gone)`}}},
	{"block_to_attr", Resource("toy_thing", func(s *S) {
		s.Attributes["rule"] = rschema.ListNestedAttribute{Optional: true, NestedObject: rschema.NestedAttributeObject{Attributes: Within(s, "rule")}}
		delete(s.Blocks, "rule")
	}), false, []Want{{"rejected", "toy_thing", "fresh", `Blocks of type "rule" are not expected here`}, {"worse", "toy_thing", "live", "NEW plans update"}, {"values", "toy_thing", "fresh", "rule: [] → null"}}},
	{"attr_to_block", Resource("toy_thing", func(s *S) {
		s.Blocks["cfg"] = rschema.SingleNestedBlock{Attributes: Within(s, "cfg")}
		delete(s.Attributes, "cfg")
	}), true, []Want{{"rejected", "toy_thing", "validate", `Did you mean to define a block of type "cfg"`},
		{"rejected", "toy_thing", "validate", "At least one attribute out of [cfg.inner."}, {"rejected", "toy_thing", "validate", "At least one attribute out of [cfg.keep."}}}, // and, a framework quirk users would meet too: the block's AtLeastOneOf now fires on configs without it
	{"version_bumped", Resource("toy_thing", func(s *S) { s.Version = 1 }), false,
		[]Want{{"rejected", "toy_thing", "live", "Unable to Upgrade Resource State"}}},
	{"new_required", Resource("toy_thing", func(s *S) { s.Attributes["extra"] = rschema.StringAttribute{Required: true} }), true,
		[]Want{{"rejected", "toy_thing", "validate", `"extra" is required`}}},
	{"new_optional_computed_default", Resource("toy_thing", func(s *S) {
		s.Attributes["extra"] = rschema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("x")}
	}), false, []Want{{"worse", "toy_thing", "live", "NEW plans update"}}},
	{"resource_removed", DropResource("toy_other"), true, []Want{{"rejected", "toy_other", "validate", `resource type "toy_other"`}}},
	{"datasource_removed", DropDataSource("toy_thing"), true, []Want{{"rejected", "data.toy_thing", "validate", `data source "toy_thing"`}}},
	{"datasource_attr_removed", DataSource("toy_thing", func(s *dschema.Schema) { delete(s.Attributes, "out") }), false,
		[]Want{{"reference", "data.toy_thing", "validate", `named "out"`}}},
	{"datasource_computed_to_list", DataSource("toy_thing", func(s *dschema.Schema) {
		s.Attributes["id"] = dschema.ListAttribute{Computed: true, ElementType: types.StringType}
	}), false, []Want{{"reference", "data.toy_thing", "validate", "cannot convert list of string to string"}}},
	{"provider_required_added", ProviderSchema(func(s *pschema.Schema) { s.Attributes["region"] = pschema.StringAttribute{Required: true} }), true,
		[]Want{{"rejected", "provider", "fresh", `"region" is required`}}},
	{"provider_attr_removed", ProviderSchema(func(s *pschema.Schema) { delete(s.Attributes, "endpoint") }), true,
		[]Want{{"rejected", "provider", "fresh", `"endpoint" is not expected`}}}, // seen only because a resource is configured through the block that sets it, at plan
	{"provider_validator_added", ProviderValidate(func(ctx context.Context, req provider.ValidateConfigRequest, resp *provider.ValidateConfigResponse) {
		var endpoint types.String
		req.Config.GetAttribute(ctx, path.Root("endpoint"), &endpoint)
		if endpoint.IsNull() {
			resp.Diagnostics.AddError("endpoint now mandatory", "set endpoint")
		}
	}), true, []Want{{"rejected", "provider", "fresh", "endpoint now mandatory"}}}, // terraform runs provider ValidateConfig at plan, not validate
	{"sensitive_added", Resource("toy_thing", func(s *S) { Edit(s.Attributes, "token", func(a *rschema.StringAttribute) { a.Sensitive = true }) }), false,
		[]Want{{"worse", "toy_thing", "live", "NEW plans update"}}},
	{"plan_panics", ResourcePlan("toy_thing", func(_ context.Context, req resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {
		if !req.State.Raw.IsNull() {
			panic("toy: ModifyPlan panics on existing state")
		}
	}), true, []Want{{"provider_exited", "provider", "live", "exited mid-run"}}},
	// What the value search exists for, on toy_gauge — a type whose limits the
	// dictionary alone cannot satisfy: each change narrows a rule whose edge
	// the tool only knows because a probe made OLD state it, or because the
	// description names it. Each is silent without that.
	{"enum_undocumented_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "shade", func(a *rschema.StringAttribute) {
			a.Validators = []validator.String{stringvalidator.OneOf("red", "green")}
		})
	}), false, []Want{{"rejected", "toy_gauge", "validate", `got: "blue"`}}},
	{"int_enum_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "qty", func(a *rschema.Int64Attribute) { a.Validators = []validator.Int64{int64validator.OneOf(1, 2, 4)} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 8"}}},
	{"range_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "level", func(a *rschema.Int64Attribute) { a.Validators = []validator.Int64{int64validator.Between(1, 50)} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 100"}}},
	{"range_added", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "slots", func(a *rschema.Int64Attribute) { a.Validators = []validator.Int64{int64validator.AtMost(1000)} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 9007199254740992"}}},
	{"at_most_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "quota", func(a *rschema.Int64Attribute) { a.Validators = []validator.Int64{int64validator.AtMost(5)} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 10"}}},
	{"float_range_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "ratio", func(a *rschema.Float64Attribute) {
			a.Validators = []validator.Float64{float64validator.Between(0.5, 1.5)}
		})
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 2.5"}}},
	{"enum_case_tightened", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "speed", func(a *rschema.StringAttribute) {
			a.Validators = []validator.String{stringvalidator.OneOf("standard", "fast")}
		})
	}), false, []Want{{"rejected", "toy_gauge", "validate", `got: "STANDARD"`}}},
	{"length_max_added", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "label", func(a *rschema.StringAttribute) { a.Validators = []validator.String{stringvalidator.LengthAtMost(64)} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 4097"}}},
	{"length_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "handle", func(a *rschema.StringAttribute) {
			a.Validators = []validator.String{stringvalidator.LengthBetween(2, 20)}
		})
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 40"}}},
	{"nonempty_added", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "label", func(a *rschema.StringAttribute) { a.Validators = []validator.String{stringvalidator.LengthAtLeast(1)} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 0"}}},
	{"long_enum_narrowed", Resource("toy_gauge", func(s *S) {
		kinds := make([]string, 13)
		for i := range kinds {
			kinds[i] = fmt.Sprintf("k%d", i+1)
		}
		Edit(s.Attributes, "kind", func(a *rschema.StringAttribute) { a.Validators = []validator.String{stringvalidator.OneOf(kinds...)} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", `got: "k14"`}}},
	{"list_size_max_added", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "features", func(a *rschema.ListAttribute) {
			a.Validators = append(a.Validators, listvalidator.SizeAtMost(4))
		})
	}), false, []Want{{"rejected", "toy_gauge", "validate", "got: 6"}}},
	{"list_size_max_narrowed", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "ports", func(a *rschema.ListAttribute) { a.Validators = []validator.List{listvalidator.SizeAtMost(4)} })
	}), false, []Want{{"rejected", "toy_thing", "validate", "got: 8"}}},
	{"list_elem_enum_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "features", func(a *rschema.ListAttribute) {
			a.Validators = []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("a", "b", "c", "d", "f"))}
		})
	}), false, []Want{{"rejected", "toy_gauge", "validate", `got: "e"`}}},
	{"dynamic_kind_narrowed", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "extra", func(a *rschema.DynamicAttribute) { a.Validators = []validator.Dynamic{toy.Kinds("string")} })
	}), false, []Want{{"rejected", "toy_gauge", "validate", "not one of the allowed types"}}},
	// A requirement added between two fields shows only on a configuration
	// with one present and the other absent: the covering configuration with
	// that one leaf taken back out, kept at validate for exactly this.
	{"requires_together_added", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "color", func(a *rschema.StringAttribute) {
			a.Validators = append(a.Validators, stringvalidator.AlsoRequires(path.MatchRoot("token")))
		})
	}), false, []Want{{"rejected", "toy_thing", "validate", `Attribute "token" must be specified when "color" is specified`}}},
	{"replace_if_value", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "shade", func(a *rschema.StringAttribute) {
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplaceIf(
				func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
					resp.RequiresReplace = req.PlanValue.ValueString() == "green"
				}, "green forces replacement", "green forces replacement"))
		})
	}), false, []Want{{"worse", "toy_gauge", "live", `replace_paths [["shade"]]`}}},
	{"interaction_only_rule", ResourcePlan("toy_thing", func(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
		if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
			return
		}
		var c0, c1, t0, t1 types.String
		req.State.GetAttribute(ctx, path.Root("color"), &c0)
		req.Plan.GetAttribute(ctx, path.Root("color"), &c1)
		req.State.GetAttribute(ctx, path.Root("tier"), &t0)
		req.Plan.GetAttribute(ctx, path.Root("tier"), &t1)
		if !c0.Equal(c1) && !t0.Equal(t1) {
			resp.Diagnostics.AddError("color and tier cannot change together", "an interaction-only rule: either alone is fine")
		}
	}), false, []Want{{"rejected", "toy_thing", "live", "color and tier cannot change together"}}},
	// A compound change: the computed leaf's new type rejects every at-rest
	// witness of the type with the same words, and only taking the composite
	// apart under NEW lets the default's own at-rest verdict through.
	{"computed_type_and_default_changed", Resource("toy_thing", func(s *S) {
		s.Attributes["status"] = rschema.Int64Attribute{Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
		Edit(s.Attributes, "size", func(a *rschema.Int64Attribute) { a.Default = int64default.StaticInt64(2) })
	}), false, []Want{{"rejected", "toy_thing", "live", `AttributeName("status")`}, {"worse", "toy_thing", "live", "NEW plans update"}, {"values", "toy_thing", "fresh", "size: 1 → 2"}}},
	// Out of reach, and asserted silent so that the day something catches it is
	// noticed: a plan-time rule against a leaf's fifth value — later values
	// are validated, never planned.
	{"plan_rejects_off", ResourcePlan("toy_thing", modeUnplannable("off")), false, nil},
	// Compatible loosenings: silence.
	{"range_widened", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "level", func(a *rschema.Int64Attribute) { a.Validators = []validator.Int64{int64validator.Between(1, 200)} })
	}), false, nil},
	{"enum_value_added", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "shade", func(a *rschema.StringAttribute) {
			a.Validators = []validator.String{stringvalidator.OneOf("red", "green", "blue", "cyan")}
		})
	}), false, nil},
	{"length_cap_raised", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "handle", func(a *rschema.StringAttribute) {
			a.Validators = []validator.String{stringvalidator.LengthBetween(2, 80)}
		})
	}), false, nil},
	{"case_loosened", Resource("toy_gauge", func(s *S) {
		Edit(s.Attributes, "shade", func(a *rschema.StringAttribute) {
			a.Validators = []validator.String{stringvalidator.OneOfCaseInsensitive("red", "green", "blue")}
		})
	}), false, nil},
	{"size_cap_raised", Resource("toy_thing", func(s *S) {
		Edit(s.Attributes, "ports", func(a *rschema.ListAttribute) { a.Validators = []validator.List{listvalidator.SizeAtMost(16)} })
	}), false, nil},
	// Compatible changes: silence.
	{"required_to_optional", Resource("toy_thing", func(s *S) { s.Attributes["name"] = rschema.StringAttribute{Optional: true} }), false, nil},
	{"requires_replace_removed", Resource("toy_thing", func(s *S) { s.Attributes["zone"] = rschema.StringAttribute{Optional: true} }), false, nil},
	{"new_optional", Resource("toy_thing", func(s *S) { s.Attributes["extra"] = rschema.StringAttribute{Optional: true} }), false, nil},
	{"new_computed", Resource("toy_thing", func(s *S) {
		s.Attributes["extra"] = rschema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
	}), false, nil},
	{"version_bumped_with_upgrader", Resource("toy_thing", func(s *S) { s.Version = 1 }).And(
		ResourceUpgraders("toy_thing", map[int64]resource.StateUpgrader{0: {StateUpgrader: func(_ context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
			resp.DynamicValue = &tfprotov6.DynamicValue{JSON: req.RawState.JSON}
		}}})), false, nil},
}

// modeUnplannable is a plan-time rule refusing one value of mode.
func modeUnplannable(value string) func(context.Context, resource.ModifyPlanRequest, *resource.ModifyPlanResponse) {
	return func(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
		var mode types.String
		if req.Plan.Raw.IsNull() {
			return
		}
		req.Config.GetAttribute(ctx, path.Root("mode"), &mode)
		if mode.ValueString() == value {
			resp.Diagnostics.AddError("mode "+value+" is no longer plannable", "plan-time rule")
		}
	}
}

// destroyRefused is a plan-time rule refusing a destroy over a state when accepts.
func destroyRefused(when func(context.Context, tfsdk.State) bool) func(context.Context, resource.ModifyPlanRequest, *resource.ModifyPlanResponse) {
	return func(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
		if req.Plan.Raw.IsNull() && when(ctx, req.State) {
			resp.Diagnostics.AddError("no longer destroyable", "plan-time rule")
		}
	}
}

// replacing adds RequiresReplace to a string attribute.
func replacing(a *rschema.StringAttribute) {
	a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplace())
}

func TestToy(t *testing.T) { runCases(t, toy.New, nil, cases, excusesNothing) }

// gated is the toy with two provider settings that are valid only together and
// only without endpoint: neither one change at a time nor every setting at once
// reaches them, so without a seed the search reports them.
type gated struct{ provider.Provider }

func newGated() provider.Provider { return gated{toy.New()} }

func (g gated) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	g.Provider.Schema(ctx, req, resp)
	resp.Schema.Attributes["left"] = pschema.StringAttribute{Optional: true}
	resp.Schema.Attributes["right"] = pschema.StringAttribute{Optional: true}
	resp.Schema.Attributes["note"] = pschema.StringAttribute{Optional: true}
}

func (g gated) ValidateConfig(ctx context.Context, req provider.ValidateConfigRequest, resp *provider.ValidateConfigResponse) {
	var left, right, endpoint types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("left"), &left)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("right"), &right)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("endpoint"), &endpoint)...)
	if left.IsNull() != right.IsNull() || !left.IsNull() && !endpoint.IsNull() {
		resp.Diagnostics.AddError("gated", "left and right go together, without endpoint")
	}
}

func TestSettingsOnlyValidTogetherNeedASeed(t *testing.T) {
	Run(t, newGated, []Case{{"identity", nil, false, []Want{{"uncovered", "provider", "", "left —"}, {"uncovered", "provider", "", "right —"}}}})
}

// A seed that OLD refuses is said, unless it only names what OLD does not have.
func TestARefusedSeedIsReported(t *testing.T) {
	seeds := []map[string]any{{"left": "a", "right": "b"}, {"left": "a"}, {"left": "a", "right": "b", "later": "c"}}
	RunSeeded(t, newGated, seeds, []Case{{"identity", nil, false, []Want{{"uncovered", "provider", "", "seed refused by OLD"}}}})
}

func TestASeedCoversSettingsOnlyValidTogether(t *testing.T) {
	seeds := []map[string]any{{"left": "a", "right": "b", "note": "c"}}
	RunSeeded(t, newGated, seeds, []Case{
		{"identity", nil, false, nil},
		// note is set by the seed too, and the search's own block for it still counts.
		{"note_needs_left", ProviderValidate(func(ctx context.Context, req provider.ValidateConfigRequest, resp *provider.ValidateConfigResponse) {
			var left, note types.String
			resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("left"), &left)...)
			resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("note"), &note)...)
			if left.IsNull() && !note.IsNull() {
				resp.Diagnostics.AddError("note refused", "note now needs left")
			}
		}), true, []Want{{"rejected", "provider", "fresh", "note now needs left"}}},
		{"seeded_setting_refused", ProviderValidate(func(ctx context.Context, req provider.ValidateConfigRequest, resp *provider.ValidateConfigResponse) {
			var left types.String
			resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("left"), &left)...)
			if !left.IsNull() {
				resp.Diagnostics.AddError("left refused", "left is no longer accepted")
			}
		}), true, []Want{{"rejected", "provider", "fresh", "left is no longer accepted"}}},
	})
}

// OLD validates a volume with no page but refuses to plan it. So label and locked
// have to be checked on configurations that have a page, or OLD against itself
// has findings. And NEW still has to validate a volume with no page, and the
// report must not say that no user has one.
func TestARuleOnlyThePlanApplies(t *testing.T) {
	runCases(t, toy.WithVolume, nil, []Case{
		{"identity", nil, false, nil},
		{"plan_requires_label", ResourcePlan("toy_volume", func(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
			var label types.String
			if req.Plan.Raw.IsNull() {
				return
			}
			req.Config.GetAttribute(ctx, path.Root("label"), &label)
			if label.IsNull() {
				resp.Diagnostics.AddError("label is required", "plan-time rule")
			}
		}), false, []Want{{"rejected", "toy_volume", "fresh", "label is required"}}}, // needs a page and no label: with no page, OLD's own rule fires first
		{"destroy_refused_unlocked", ResourcePlan("toy_volume", destroyRefused(func(context.Context, tfsdk.State) bool { return true })), false,
			[]Want{{"rejected", "toy_volume", "destroy", "no longer destroyable"}}}, // a destroy is planned only once an edit unlocks, and only configurations OLD plans are edited
		{"pages_required_at_validate", Resource("toy_volume", func(s *S) {
			Edit(s.Blocks, "page", func(b *rschema.SetNestedBlock) { b.Validators = []validator.Set{setvalidator.IsRequired()} })
		}), false, []Want{{"rejected", "toy_volume", "validate", "Block page must have a configuration value"}}}, // OLD's rule, moved to validate, where it also breaks an import
	}, func(t *testing.T, _ Case, r tfcompat.Report) {
		if len(r.PlanOnly) != 1 || !strings.HasPrefix(r.PlanOnly[0], "toy_volume.page — OLD: No pages") || len(r.Required) > 0 {
			t.Errorf("paths OLD refuses to have absent only at plan: %v, at validate too: %v; want toy_volume.page in the first list only", r.PlanOnly, r.Required)
		}
	})
}

// OLD's observation is plain data and a pure function of OLD, the seeds,
// terraform and the tool: observed twice it marshals to the same bytes, and NEW judged
// against the unmarshalled copy gets the same report as against the original.
func TestObservationIsData(t *testing.T) {
	if what, ok := os.LookupEnv(envServe); ok { // this process is a provider serving for the test below
		_, name, _ := strings.Cut(what, "/")
		serve(toy.New, cases, name)
	}
	terraform := terraformOrSkip(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	side := func(name string) tfcompat.Provider {
		return tfcompat.Provider{Path: self, Args: []string{"-test.run=^" + t.Name() + "$"}, Env: []string{envServe + "=" + t.Name() + "/" + name}}
	}
	opts := func() tfcompat.Options {
		work, err := os.MkdirTemp("", "tfc")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if !t.Failed() { // a failure's evidence stays readable
				_ = os.RemoveAll(work)
			}
		})
		return tfcompat.Options{Old: side(""), New: side("default_changed"), Addr: "registry.terraform.io/tfcompattest/toy", Terraform: terraform, Work: work}
	}
	report := func(o tfcompat.Options, obs *tfcompat.Observed) string {
		var b strings.Builder
		tfcompat.NewReport(o, "toy", "toy+", obs).Text(&b)
		// the header names times, and the two work directories differ
		return strings.ReplaceAll(b.String()[strings.Index(b.String(), "\ncorpus"):], o.Work, "WORK")
	}
	o1, o2 := opts(), opts()
	first, err := tfcompat.ObserveOld(o1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := tfcompat.ObserveOld(o2)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if string(a) != string(b) {
		for dir, data := range map[string][]byte{o1.Work: a, o2.Work: b} {
			if err := os.WriteFile(filepath.Join(dir, "observed.json"), data, 0o644); err != nil {
				t.Error(err)
			}
		}
		t.Fatalf("two observations of the same OLD differ (kept as observed.json under %s and %s)", o1.Work, o2.Work)
	}
	var revived tfcompat.Observed
	if err := json.Unmarshal(a, &revived); err != nil {
		t.Fatal(err)
	}
	if again, _ := json.Marshal(&revived); string(again) != string(a) {
		t.Fatalf("the observation does not survive a round trip through JSON intact")
	}
	if err := tfcompat.ObserveNew(o1, first); err != nil {
		t.Fatal(err)
	}
	o2.Old.Path = "/nonexistent/old-is-not-needed" // this change draws no objection to a composite (only planned values differ), so NEW's half asks nothing of OLD; one that did would have OLD plan the parts first
	if err := tfcompat.ObserveNew(o2, &revived); err != nil {
		t.Fatal(err)
	}
	direct, viaJSON := report(o1, first), report(o2, &revived)
	if direct != viaJSON {
		t.Errorf("NEW judged against the unmarshalled observation reports differently:\n%s\nversus\n%s", viaJSON, direct)
	}
	if !strings.Contains(direct, "✗ worse") {
		t.Errorf("expected the change to be found:\n%s", direct)
	}
	// A change NEW objects to in composites makes parts stages, which stand
	// beside OLD's observation — here a revived one, so OLD's binary is asked
	// only for the parts: what was observed of OLD is not rewritten.
	var third tfcompat.Observed
	if err := json.Unmarshal(a, &third); err != nil {
		t.Fatal(err)
	}
	o3 := opts()
	o3.New = side("computed_type_and_default_changed")
	if err := tfcompat.ObserveNew(o3, &third); err != nil {
		t.Fatal(err)
	}
	if len(third.Further) == 0 {
		t.Errorf("expected the compound change to be taken apart in parts stages")
	}
	if again, _ := json.Marshal(&third); string(again) != string(a) {
		t.Errorf("putting NEW to the observation rewrote what was observed of OLD")
	}
}

// A change that cannot apply to the base fails its case before anything is served.
func TestMiswrittenChange(t *testing.T) {
	for name, c := range map[string]Change{
		"no such resource":    Resource("toy_nothing", func(*S) {}),
		"no such data source": DropDataSource("toy_other"),
		"wrong Go type":       Resource("toy_thing", func(s *S) { Edit(s.Attributes, "size", func(a *rschema.StringAttribute) { a.Sensitive = true }) }),
		"not nested":          Resource("toy_thing", func(s *S) { Within(s, "name") }),
	} {
		if err := c.try(toy.New()); err == nil {
			t.Errorf("%s: applied without complaint", name)
		} else {
			t.Logf("%s: %v", name, err)
		}
	}
	if err := cases[1].Change.try(toy.New()); err != nil {
		t.Errorf("%s: %v", cases[1].Name, err)
	}
}

// excusesNothing is what the toy adds to "no findings" for OLD against
// itself: a real provider may have optional paths OLD never accepts as absent
// or leaves with one value, and the report lists rather than finds those; the
// toy's one such leaf is servers.type, so here every optional path was left out once, every
// settable path set and every computed leaf held. And what the run asks of
// terraform and the providers is what it costs: these are the toy's figures
// today and are only allowed to come down (search rounds are bounded looser
// than today's 3: later value sources add rounds by design, and the bound
// guards against runaway re-proposal).
func excusesNothing(t *testing.T, c Case, r tfcompat.Report) {
	if c.Change != nil {
		return
	}
	for _, ts := range r.Types {
		if ts.Set != ts.Settable || ts.Absent != ts.Optional || ts.Held != ts.Computed {
			t.Errorf("%s: set %d/%d, absent %d/%d, held %d/%d", ts.Type, ts.Set, ts.Settable, ts.Absent, ts.Optional, ts.Held, ts.Computed)
		}
	}
	e := r.Economy
	inv, planned, validated := e.Old.Invocations+e.New.Invocations, e.Old.Planned+e.New.Planned, e.Old.Validated+e.New.Validated
	if inv > 28 || planned > 555 || validated > 734 || r.Rounds > 8 {
		t.Errorf("the run got dearer: %d terraform invocations, %d instances planned, %d blocks validated, %d search rounds (allowed 28, 555, 734, 8)", inv, planned, validated, r.Rounds)
	}
}
