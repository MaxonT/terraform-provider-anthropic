// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package types_test

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
)

var (
	stringSetT = tftypes.Set{ElementType: tftypes.String}
	machineT   = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"name":       tftypes.String,
		"updated_at": tftypes.String,
		"tags":       stringSetT,
		"settings":   tftypes.Object{AttributeTypes: map[string]tftypes.Type{"tags": stringSetT}},
	}}
)

func set(el tftypes.Type, items ...tftypes.Value) tftypes.Value {
	return tftypes.NewValue(tftypes.Set{ElementType: el}, items)
}

// A machine whose volatile fields are updated_at and the top-level tags; the
// same-named nested settings.tags is not volatile.
func machine(name, updatedAt string, tags ...string) tftypes.Value {
	items := make([]tftypes.Value, len(tags))
	for i, tag := range tags {
		items[i] = str(tag)
	}
	return obj(machineT, map[string]tftypes.Value{
		"name":       str(name),
		"updated_at": str(updatedAt),
		"tags":       set(tftypes.String, items...),
		"settings": obj(machineT.AttributeTypes["settings"].(tftypes.Object), map[string]tftypes.Value{
			"tags": set(tftypes.String, str("nested")),
		}),
	})
}

// A volatile field moving on its own is not an update; any other field is.
func TestEqualIgnoringVolatile(t *testing.T) {
	state := machine("a", "t1", "x")
	if !helpers.EqualIgnoringVolatile(machine("a", "t2", "y"), state, "updated_at", "tags") {
		t.Fatal("plans differing only in volatile fields must compare equal")
	}
	if helpers.EqualIgnoringVolatile(machine("b", "t1", "x"), state, "updated_at", "tags") {
		t.Fatal("a change outside the volatile fields must compare unequal")
	}
}

// The named top-level attributes become unknown with their planned type,
// primitives and collections alike; everything else — including a same-named
// nested attribute — is untouched, and absent names are ignored.
func TestUnknownAttributes(t *testing.T) {
	got, err := helpers.UnknownAttributes(machine("a", "t1", "x", "y"), "updated_at", "tags", "absent")
	if err != nil {
		t.Fatalf("UnknownAttributes: %v", err)
	}
	assertUnknown(t, at(t, got, attrName("updated_at")))
	assertUnknown(t, at(t, got, attrName("tags")))
	if typ := at(t, got, attrName("tags")).Type(); !typ.Equal(stringSetT) {
		t.Fatalf("tags changed type to %s", typ)
	}
	assertValue(t, at(t, got, attrName("name")), str("a"))
	assertValue(t, at(t, got, attrName("settings"), attrName("tags")), set(tftypes.String, str("nested")))
}

var (
	placeT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String}}
	deskT  = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"place":  placeT,
		"region": tftypes.String,
		"floor":  tftypes.String,
		"label":  tftypes.String,
	}}
	deskSchema = schema.Schema{Attributes: map[string]schema.Attribute{
		"place": schema.SingleNestedAttribute{Required: true, Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Required: true},
		}},
		"region": schema.StringAttribute{Optional: true, Computed: true},
		"floor":  schema.StringAttribute{Optional: true},
		"label":  schema.StringAttribute{Optional: true},
	}}
	// Every attribute of a desk but its label.
	fixedInDesk = []path.Path{path.Root("place"), path.Root("region"), path.Root("floor")}
)

func desk(place string, region, floor, label any) tftypes.Value {
	return obj(deskT, map[string]tftypes.Value{
		"place":  obj(placeT, map[string]tftypes.Value{"id": str(place)}),
		"region": str(region),
		"floor":  str(floor),
		"label":  str(label),
	})
}

func planDesk(state, plan, config tftypes.Value) (resource.ModifyPlanRequest, *resource.ModifyPlanResponse) {
	req := resource.ModifyPlanRequest{
		State:  tfsdk.State{Raw: state, Schema: deskSchema},
		Plan:   tfsdk.Plan{Raw: plan, Schema: deskSchema},
		Config: tfsdk.Config{Raw: config, Schema: deskSchema},
	}
	return req, &resource.ModifyPlanResponse{Plan: req.Plan}
}

func TestChangedFixed(t *testing.T) {
	absent := tftypes.NewValue(deskT, nil)
	state := desk("p1", "us", "2", "old")
	changed := func(name string) helpers.FixedChange { return helpers.FixedChange{Path: path.Root(name)} }
	removed := func(name string) helpers.FixedChange {
		return helpers.FixedChange{Path: path.Root(name), Removed: true}
	}
	same := func(a, b helpers.FixedChange) bool { return a.Path.Equal(b.Path) && a.Removed == b.Removed }

	for name, c := range map[string]struct {
		state, plan, config tftypes.Value
		want                []helpers.FixedChange
	}{
		"a change inside a fixed object": {state, desk("p2", "us", "2", "old"), desk("p2", "us", "2", "old"), []helpers.FixedChange{changed("place")}},
		"several changes, in the order of fixed": {
			state, desk("p2", "eu", nil, "old"), desk("p2", "eu", nil, "old"),
			[]helpers.FixedChange{changed("place"), changed("region"), removed("floor")},
		},
		"a change to another attribute":                {state, desk("p1", "us", "2", "new"), desk("p1", "us", "2", "new"), nil},
		"a fixed attribute left to the API is unknown": {state, desk("p1", unknown(tftypes.String), "2", "old"), desk("p1", nil, "2", "old"), nil},
		"a fixed attribute left to the API is kept":    {state, state, desk("p1", nil, "2", "old"), nil},
		"a create":  {absent, state, state, nil},
		"a destroy": {state, absent, absent, nil},
	} {
		t.Run(name, func(t *testing.T) {
			req, resp := planDesk(c.state, c.plan, c.config)

			got := helpers.ChangedFixed(context.Background(), req, resp, fixedInDesk...)
			replaces := helpers.Replaces(context.Background(), req, resp, fixedInDesk...)

			if resp.Diagnostics.HasError() {
				t.Fatalf("ChangedFixed: %v", resp.Diagnostics)
			}
			if !slices.EqualFunc(got, c.want, same) {
				t.Errorf("ChangedFixed = %v, want %v", got, c.want)
			}
			if replaces != (len(c.want) > 0) {
				t.Errorf("Replaces = %t with changes %v", replaces, c.want)
			}
		})
	}
}

// A plan that an earlier check has failed needs no word on what it replaces.
func TestChangedFixedAfterAnError(t *testing.T) {
	moved := desk("p2", "us", "2", "old")
	req, resp := planDesk(desk("p1", "us", "2", "old"), moved, moved)
	resp.Diagnostics.AddError("earlier", "an earlier check failed")

	got := helpers.ChangedFixed(context.Background(), req, resp, fixedInDesk...)
	replaces := helpers.Replaces(context.Background(), req, resp, fixedInDesk...)

	if len(got) > 0 {
		t.Errorf("ChangedFixed = %v, want none", got)
	}
	if replaces {
		t.Error("Replaces = true, want false")
	}
}
