// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package types

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// ReplanVolatile re-plans the named top-level attributes as unknown when a
// real update is planned; the resource calls it from ModifyPlan with its
// volatile attributes — server-rewritten values (an `updated_at`, a version
// token, a list the API recomputes) that UseStateForUnknown pinned from state
// so no-op plans stay clean. "Real update" is judged with those attributes
// excluded (EqualIgnoringVolatile) on resp.Plan, the plan as already corrected
// by the modifiers before it. Nothing happens on create or destroy. A plan that
// cannot be rewritten is an error: a pinned value the server then changes
// fails the apply as an inconsistent result anyway.
func ReplanVolatile(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, names ...string) {
	if req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() || EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, names...) {
		return
	}
	planned, err := UnknownAttributes(resp.Plan.Raw, names...)
	if err != nil {
		resp.Diagnostics.AddError("Could not mark server-rewritten values unknown in the plan", err.Error())
		return
	}
	resp.Plan.Raw = planned
}

// FixedChange is a planned change to an attribute that cannot change in place,
// so applying the plan replaces the resource.
type FixedChange struct {
	Path path.Path
	// Removed is true when the configuration leaves the argument out, which
	// clears its value, and false when it sets or changes it.
	Removed bool
}

// ChangedFixed returns the planned changes to fixed, the attributes that cannot
// change in place: the framework does not tell ModifyPlan which attributes forced
// a replacement. A create and a destroy have none. An error ends the search.
func ChangedFixed(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, fixed ...path.Path) []FixedChange {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return nil
	}
	var changes []FixedChange
	for _, p := range fixed {
		var config, planned, prior attr.Value
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, p, &config)...)
		resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, p, &planned)...)
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, p, &prior)...)
		if resp.Diagnostics.HasError() {
			return changes
		}
		if planned.Equal(prior) {
			continue
		}
		if config.IsNull() {
			// Leaving an argument out forces a replacement only if that clears its value.
			// Inside an object that is absent or not yet known, null says nothing.
			var enclosing attr.Value
			resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, p.ParentPath(), &enclosing)...)
			if resp.Diagnostics.HasError() {
				return changes
			}
			if !planned.IsNull() || enclosing.IsNull() || enclosing.IsUnknown() {
				continue
			}
		}
		changes = append(changes, FixedChange{Path: p, Removed: config.IsNull()})
	}
	return changes
}

// Replaces reports whether a change to one of fixed makes the apply create the
// resource anew. A provider is not told of a replacement that `-replace` forces.
func Replaces(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, fixed ...path.Path) bool {
	return len(ChangedFixed(ctx, req, resp, fixed...)) > 0
}

// EqualIgnoringVolatile reports whether a raw plan and raw state are equal
// once the named volatile top-level attributes are excluded. Volatile
// attributes are server-rewritten (a timestamp bumped by a child write) and
// must not by themselves count as a "real update": comparing the raw values
// including them makes ModifyPlan mark them unknown, which then differs from
// state on the next plan and self-triggers a perpetual diff.
//
// The comparison walks the two objects attribute by attribute; non-object
// values (or values that fail to decompose) fall back to plain equality.
func EqualIgnoringVolatile(plan, state tftypes.Value, names ...string) bool {
	skip := make(map[string]bool, len(names))
	for _, n := range names {
		skip[n] = true
	}

	var planAttrs, stateAttrs map[string]tftypes.Value
	if !plan.Type().Is(tftypes.Object{}) || !state.Type().Is(tftypes.Object{}) {
		return plan.Equal(state)
	}
	if plan.As(&planAttrs) != nil || state.As(&stateAttrs) != nil {
		return plan.Equal(state)
	}

	// Every non-volatile attribute must be present on both sides and equal.
	for k, pv := range planAttrs {
		if skip[k] {
			continue
		}
		sv, ok := stateAttrs[k]
		if !ok || !pv.Equal(sv) {
			return false
		}
	}
	for k := range stateAttrs {
		if skip[k] {
			continue
		}
		if _, ok := planAttrs[k]; !ok {
			return false
		}
	}
	return true
}

// UnknownAttributes returns plan with each named top-level attribute replaced
// by an unknown value of its planned type — whatever that type is, so a
// server-rewritten list or set is handled like a rewritten timestamp — for the
// apply response to fill in. Names the plan does not have are ignored.
func UnknownAttributes(plan tftypes.Value, names ...string) (tftypes.Value, error) {
	mark := make(map[string]bool, len(names))
	for _, n := range names {
		mark[n] = true
	}
	return tftypes.Transform(plan, func(path *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		steps := path.Steps()
		if len(steps) != 1 {
			return v, nil
		}
		if name, ok := steps[0].(tftypes.AttributeName); ok && mark[string(name)] {
			return tftypes.NewValue(v.Type(), tftypes.UnknownValue), nil
		}
		return v, nil
	})
}
