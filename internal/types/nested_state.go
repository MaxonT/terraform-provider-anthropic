// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package types

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// UseStateForUnknownNested is the nested-attribute counterpart of the
// framework's UseStateForUnknown plan modifier, applied from a resource's
// ModifyPlan.
//
// On update the framework re-plans every unconfigured computed attribute as
// unknown. Top-level attributes pin their prior value with UseStateForUnknown,
// but that modifier is wrong below the top level: it copies a null prior value
// when the enclosing object did not exist yet (a union arm the configuration
// just switched to), which contradicts the server default on apply, and inside
// a list it copies from whatever item happened to sit at the same index. So
// nested attributes carry no such modifier and every update showed them as
// "(known after apply)" — including values, like tool permission policies,
// that reviewers and policy checks need to see.
//
// This keeps the prior value of an unknown, unconfigured nested attribute when
// the value can be trusted to stay: every enclosing object exists in the prior
// state, and every enclosing list or map item is otherwise unchanged — all of
// the item's known planned values equal the prior item's (a collection of
// primitives inside the item is compared element by element; values inside
// deeper list items are judged at their own level). Items that moved, were
// inserted, or were edited keep their unknowns, as do attributes inside sets
// (no stable item identity) and top-level attributes (left to their own
// modifiers).
//
// An item also keeps its unknowns while it holds a value the configuration sets
// but does not know until apply (an interpolation), which may turn out to be an
// edit. Terraform plans again during the apply, once it knows the value, and
// fails with "Provider produced inconsistent final plan" if a value the first
// plan showed as known is unknown in the second.
func UseStateForUnknownNested(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, nested NestedPlan) {
	if req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() || !req.State.Raw.IsKnown() {
		return // create or destroy: nothing to carry forward
	}
	planned, err := KeepPriorNestedValues(resp.Plan.Raw, req.State.Raw, req.Config.Raw, nested)
	if err != nil {
		// Leaving values unknown is always safe; report rather than fail the plan.
		resp.Diagnostics.AddWarning("Could not carry prior nested values into the plan", err.Error())
		return
	}
	resp.Plan.Raw = planned
}

// NestedPlan names the nested attributes UseStateForUnknownNested treats
// specially. Names are dot-separated attribute names with list and map keys
// left out ("schedule.upcoming_runs_at").
type NestedPlan struct {
	// Volatile attributes are rewritten by the server on its own (a schedule's
	// next run times). On a real update they are planned unknown, as a
	// top-level volatile attribute is, so the apply can return the new value;
	// pinning the old one would fail as an inconsistent result. On a plan that
	// changes nothing else they keep their prior value, or the unknown alone
	// would read as a change on every plan.
	Volatile []string
	// Identity attributes are the required attributes of a nested object
	// ("agent.id"). When one changes, the object is a different one, so none
	// of its prior values are carried over: the previous agent's version is
	// not the new agent's.
	Identity []string
}

// KeepPriorNestedValues returns plan with each unknown nested value replaced by
// its prior state value where UseStateForUnknownNested's conditions hold. The
// inputs are the raw plan, prior state and configuration of one resource, and
// the attribute names NestedPlan describes.
func KeepPriorNestedValues(plan, state, config tftypes.Value, nested NestedPlan) (tftypes.Value, error) {
	pinned, err := keepPriorValues(plan, state, config, nested)
	if err != nil || len(nested.Volatile) == 0 {
		return pinned, err
	}
	// A volatile value is rewritten only by a real update: one where the plan,
	// with every prior value carried over, still differs from the state in
	// something other than the volatile values themselves (ReplanVolatile makes
	// the same judgement for top-level attributes). Then the volatile values
	// are planned unknown for the apply to fill in; otherwise they keep the
	// prior value keepPriorValues gave them.
	volatile := make(map[string]bool, len(nested.Volatile))
	for _, name := range nested.Volatile {
		volatile[name] = true
	}
	if equalIgnoringNested(pinned, state, volatile) {
		return pinned, nil
	}
	return unknownNested(pinned, volatile)
}

// keepPriorValues carries prior values into the plan's unknown nested values,
// volatile ones included.
func keepPriorValues(plan, state, config tftypes.Value, nested NestedPlan) (tftypes.Value, error) {
	// Verdicts for "is this list/map item unchanged?", keyed by item path, so
	// an item with many computed leaves is compared once.
	itemUnchanged := map[string]bool{}
	// Identity attributes by the name of the object that holds them.
	identities := map[string][]string{}
	for _, name := range nested.Identity {
		if dot := strings.LastIndex(name, "."); dot > 0 {
			identities[name[:dot]] = append(identities[name[:dot]], name[dot+1:])
		}
	}

	return tftypes.Transform(plan, func(path *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() {
			return v, nil
		}
		steps := path.Steps()
		if len(steps) < 2 {
			return v, nil // top-level: handled by the attribute's own plan modifiers
		}
		for _, s := range steps {
			if _, isSetItem := s.(tftypes.ElementKeyValue); isSetItem {
				return v, nil
			}
		}
		if len(identities) > 0 && identityChanged(plan, state, steps, identities) {
			return v, nil
		}

		// Only unconfigured values: an unknown the configuration produced (an
		// interpolation not known until apply) must reach the provider as-is.
		if cv, ok := valueAt(config, path); !ok || !cv.IsNull() {
			return v, nil
		}
		// The prior value must exist: walking through a null or missing
		// ancestor (a newly chosen union arm, an appended list item) fails.
		prior, ok := valueAt(state, path)
		if !ok || !prior.IsKnown() || !prior.Type().Equal(v.Type()) {
			return v, nil
		}

		// Every enclosing list/map item must be otherwise unchanged.
		for i, s := range steps {
			switch s.(type) {
			case tftypes.ElementKeyInt, tftypes.ElementKeyString:
				itemPath := tftypes.NewAttributePathWithSteps(steps[:i+1])
				key := itemPath.String()
				unchanged, seen := itemUnchanged[key]
				if !seen {
					unchanged = itemMatchesPrior(plan, state, config, itemPath)
					itemUnchanged[key] = unchanged
				}
				if !unchanged {
					return v, nil
				}
			}
		}
		return prior, nil
	})
}

// nestedName is the dot-separated attribute name of a path, list and map keys
// left out: the form NestedPlan names take.
func nestedName(steps []tftypes.AttributePathStep) string {
	names := make([]string, 0, len(steps))
	for _, s := range steps {
		if name, ok := s.(tftypes.AttributeName); ok {
			names = append(names, string(name))
		}
	}
	return strings.Join(names, ".")
}

// equalIgnoringNested reports whether plan and state are equal once the named
// nested values are left out on both sides.
func equalIgnoringNested(plan, state tftypes.Value, names map[string]bool) bool {
	blank := func(root tftypes.Value) (tftypes.Value, error) {
		return tftypes.Transform(root, func(path *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
			if steps := path.Steps(); len(steps) >= 2 && names[nestedName(steps)] {
				return tftypes.NewValue(v.Type(), nil), nil
			}
			return v, nil
		})
	}
	p, perr := blank(plan)
	s, serr := blank(state)
	if perr != nil || serr != nil {
		return plan.Equal(state)
	}
	return p.Equal(s)
}

// unknownNested returns plan with each named nested value it holds replaced by
// an unknown value of its planned type. A value inside a null or unknown object
// is not visited: the object is already null or unknown as a whole.
func unknownNested(plan tftypes.Value, names map[string]bool) (tftypes.Value, error) {
	return tftypes.Transform(plan, func(path *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if steps := path.Steps(); len(steps) >= 2 && names[nestedName(steps)] {
			return tftypes.NewValue(v.Type(), tftypes.UnknownValue), nil
		}
		return v, nil
	})
}

// identityChanged reports whether an object enclosing the attribute at steps
// has an identity attribute whose planned value is not its prior value. An
// identity not yet known (an interpolation) counts as changed.
func identityChanged(plan, state tftypes.Value, steps []tftypes.AttributePathStep, identities map[string][]string) bool {
	names := make([]string, 0, len(steps))
	for i, s := range steps[:len(steps)-1] {
		name, ok := s.(tftypes.AttributeName)
		if !ok {
			continue
		}
		names = append(names, string(name))
		ids := identities[strings.Join(names, ".")]
		if len(ids) == 0 {
			continue
		}
		// The holder of a list or map's identities is the item, not the
		// collection: the identity sits after the item's key.
		holder := i + 1
		for holder < len(steps)-1 {
			if _, isAttr := steps[holder].(tftypes.AttributeName); isAttr {
				break
			}
			holder++
		}
		for _, id := range ids {
			idPath := tftypes.NewAttributePathWithSteps(append(append([]tftypes.AttributePathStep{}, steps[:holder]...), tftypes.AttributeName(id)))
			planned, okPlan := valueAt(plan, idPath)
			prior, okPrior := valueAt(state, idPath)
			if !okPlan || !okPrior || !planned.IsKnown() || !planned.Equal(prior) {
				return true
			}
		}
	}
	return false
}

// valueAt resolves path inside root, reporting false when any step is missing
// or passes through a null or unknown value.
func valueAt(root tftypes.Value, path *tftypes.AttributePath) (tftypes.Value, bool) {
	found, _, err := tftypes.WalkAttributePath(root, path)
	if err != nil {
		return tftypes.Value{}, false
	}
	v, ok := found.(tftypes.Value)
	return v, ok
}

// itemMatchesPrior reports whether the planned list/map item at path agrees
// with the prior item at the same position on every value the plan already
// knows, with no configured value still to come that could change that.
// Position pairs the items; their known values tell them apart — so a
// reordered or inserted item copies nothing as long as items carry a
// configured identity (a union arm, a name, an id), which every list of
// objects in the generated schemas does. Items with no known distinguishing
// value would be conflated: the trade-off UseStateForUnknown itself makes.
func itemMatchesPrior(plan, state, config tftypes.Value, path *tftypes.AttributePath) bool {
	planned, ok := valueAt(plan, path)
	if !ok {
		return false
	}
	prior, ok := valueAt(state, path)
	if !ok {
		return false
	}
	configured, ok := valueAt(config, path)
	if !ok {
		return false
	}
	return consistent(planned, prior, configured)
}

// unconfigured stands in for the configured value of anything the configuration
// leaves out. It reads as a known null, as do the children looked up in it.
var unconfigured tftypes.Value

// consistent reports whether a planned value agrees with its prior value
// wherever the plan is known, and still will once the configuration is fully
// known. A value the configuration sets but does not know yet may resolve to
// anything, so it never agrees. An unknown the configuration leaves out is the
// server's to fill, and matches anything.
//
// Nested lists and maps of objects are not compared here — their items are
// judged individually when one of their own values is visited — so an edit
// inside one inner item does not disqualify its siblings or its parent. Sets are
// compared in full: nothing beneath a set element is ever visited (set elements
// have no stable address), so a changed element must count against the item
// here.
func consistent(planned, prior, configured tftypes.Value) bool {
	return agree(planned, prior, configured, false)
}

// agree is consistent with a choice of depth: inFull compares nested
// collections of objects too, as everything beneath a set element must be.
func agree(planned, prior, configured tftypes.Value, inFull bool) bool {
	if !configured.IsKnown() {
		return false
	}
	if !planned.IsKnown() {
		return true
	}
	if planned.IsNull() || prior.IsNull() || !prior.IsKnown() {
		return planned.IsNull() && prior.IsNull()
	}
	if !planned.Type().Equal(prior.Type()) {
		return false
	}
	switch typ := planned.Type().(type) {
	case tftypes.Object:
		return mapConsistent(planned, prior, configured, inFull)
	case tftypes.Map:
		return (!inFull && typ.ElementType.Is(tftypes.Object{})) || mapConsistent(planned, prior, configured, inFull)
	case tftypes.List:
		return (!inFull && typ.ElementType.Is(tftypes.Object{})) || listConsistent(planned, prior, configured, inFull)
	case tftypes.Tuple:
		return listConsistent(planned, prior, configured, inFull)
	case tftypes.Set:
		return setConsistent(planned, prior, configured)
	default:
		return planned.Equal(prior)
	}
}

// mapConsistent pairs object attributes or map entries by name: the same
// names, each planned value agreeing with its prior one.
func mapConsistent(planned, prior, configured tftypes.Value, inFull bool) bool {
	var p, s, c map[string]tftypes.Value
	if planned.As(&p) != nil || prior.As(&s) != nil || configured.As(&c) != nil {
		return planned.Equal(prior)
	}
	if len(p) != len(s) {
		return false
	}
	for name, pv := range p {
		sv, ok := s[name]
		if !ok || !agree(pv, sv, c[name], inFull) {
			return false
		}
	}
	return true
}

// listConsistent pairs list or tuple elements by position: the same length,
// each planned element agreeing with its prior one.
func listConsistent(planned, prior, configured tftypes.Value, inFull bool) bool {
	var p, s, c []tftypes.Value
	if planned.As(&p) != nil || prior.As(&s) != nil || configured.As(&c) != nil {
		return planned.Equal(prior)
	}
	if configured.IsNull() {
		c = make([]tftypes.Value, len(p)) // unconfigured, and so are its elements
	}
	if len(p) != len(s) || len(p) != len(c) {
		return false
	}
	for i := range p {
		if !agree(p[i], s[i], c[i], inFull) {
			return false
		}
	}
	return true
}

// setConsistent has no positions to pair by, in the prior set or the configured
// one. So a set that holds an interpolation anywhere never agrees. Otherwise any
// unknown beneath it is the server's to fill: the sets must be the same size and
// every planned element must find a distinct prior element it agrees with in
// full — a known element an equal one, a partly known element one matching all
// its known parts, however deep.
func setConsistent(planned, prior, configured tftypes.Value) bool {
	if !configured.IsFullyKnown() {
		return false
	}
	var p, s []tftypes.Value
	if planned.As(&p) != nil || prior.As(&s) != nil {
		return planned.Equal(prior)
	}
	if len(p) != len(s) {
		return false
	}
	matched := make([]bool, len(s))
	for _, pv := range p {
		found := false
		for i, sv := range s {
			if !matched[i] && agree(pv, sv, unconfigured, true) {
				matched[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
