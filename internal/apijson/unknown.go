// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apijson

import (
	"context"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

// ResolveUnknowns grounds every framework value still marked unknown after a
// response decode to its typed null. The API response is the ground truth: a
// field the response does not mention has no value, and Terraform requires all
// values to be known after apply. Without this, a computed field the server
// omits (e.g. package lists the user never set) stays unknown and the apply is
// rejected with "provider returned invalid result object after apply".
//
// It walks the model struct in place. Only unknown leaves change; known values
// (including known nulls) are left alone, so this never overrides real data.
func ResolveUnknowns(ctx context.Context, model any) {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	resolveUnknowns(ctx, v)
}

func resolveUnknowns(ctx context.Context, v reflect.Value) {
	switch v.Kind() {
	case reflect.Struct:
		// Framework values are leaves (resolveLeaf says so); anything else is a
		// plain model struct to recurse into.
		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			if !f.CanSet() {
				continue
			}
			if resolveLeaf(ctx, f) {
				continue
			}
			resolveUnknowns(ctx, f)
		}
	case reflect.Pointer:
		if !v.IsNil() {
			resolveUnknowns(ctx, v.Elem())
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			resolveUnknowns(ctx, v.Index(i))
		}
	case reflect.Map:
		// Map elements are not addressable: resolve a copy and store it back.
		iter := v.MapRange()
		for iter.Next() {
			elem := reflect.New(v.Type().Elem()).Elem()
			elem.Set(iter.Value())
			if !resolveLeaf(ctx, elem) {
				resolveUnknowns(ctx, elem)
			}
			v.SetMapIndex(iter.Key(), elem)
		}
	}
}

// resolveLeaf replaces an unknown framework value with its typed null. Returns
// true when v is a framework value (whether or not it needed resolving), so
// the caller does not recurse into its internals. A known nested container
// (customfield NestedObject / NestedObjectList / ...) holds its contents in
// framework values rather than addressable Go fields, so it grounds its own
// inner unknowns via the Resolvable interface, re-entering this walk for each
// inner struct.
func resolveLeaf(ctx context.Context, f reflect.Value) bool {
	val, ok := f.Interface().(attr.Value)
	if !ok {
		return false
	}
	if val.IsUnknown() {
		typ := val.Type(ctx)
		nullValue, err := typ.ValueFromTerraform(ctx, tftypes.NewValue(typ.TerraformType(ctx), nil))
		if err == nil && nullValue != nil && f.CanSet() && reflect.TypeOf(nullValue) == f.Type() {
			f.Set(reflect.ValueOf(nullValue))
		}
		return true
	}
	if r, ok := val.(customfield.Resolvable); ok && f.CanSet() {
		rebuilt := r.ResolveUnknowns(ctx, ResolveUnknowns)
		if rebuilt != nil && reflect.TypeOf(rebuilt) == f.Type() {
			f.Set(reflect.ValueOf(rebuilt))
		}
	}
	return true
}
