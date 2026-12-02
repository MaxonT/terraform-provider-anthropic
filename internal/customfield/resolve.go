// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
)

// Resolvable is implemented by the nested container types so a model walk can
// ground unknown values held inside them (their contents live in framework
// values, not addressable Go fields). ResolveUnknowns returns the container
// with every unknown inside it grounded to its typed null; the container's own
// unknown-ness is decided by the caller. resolveInner is the callback used to
// ground each extracted inner struct — the model walk, injected to avoid an
// import cycle with the apijson package.
type Resolvable interface {
	ResolveUnknowns(ctx context.Context, resolveInner func(context.Context, any)) attr.Value
}

func (v NestedObject[T]) ResolveUnknowns(ctx context.Context, resolveInner func(context.Context, any)) attr.Value {
	if v.IsNull() || v.IsUnknown() {
		return v
	}
	inner, diags := v.Value(ctx)
	if diags.HasError() || inner == nil {
		return v
	}
	resolveInner(ctx, inner)
	if rebuilt, ok := v.KnownValue(ctx, inner).(NestedObject[T]); ok {
		return rebuilt
	}
	return v
}

func (v NestedObjectList[T]) ResolveUnknowns(ctx context.Context, resolveInner func(context.Context, any)) attr.Value {
	if v.IsNull() || v.IsUnknown() {
		return v
	}
	inner, diags := v.AsStructSliceT(ctx)
	if diags.HasError() {
		return v
	}
	for i := range inner {
		resolveInner(ctx, &inner[i])
	}
	if rebuilt, ok := v.KnownValue(ctx, inner).(NestedObjectList[T]); ok {
		return rebuilt
	}
	return v
}

func (v NestedObjectSet[T]) ResolveUnknowns(ctx context.Context, resolveInner func(context.Context, any)) attr.Value {
	if v.IsNull() || v.IsUnknown() {
		return v
	}
	inner, diags := v.AsStructSliceT(ctx)
	if diags.HasError() {
		return v
	}
	for i := range inner {
		resolveInner(ctx, &inner[i])
	}
	if rebuilt, ok := v.KnownValue(ctx, inner).(NestedObjectSet[T]); ok {
		return rebuilt
	}
	return v
}

func (v NestedObjectMap[T]) ResolveUnknowns(ctx context.Context, resolveInner func(context.Context, any)) attr.Value {
	if v.IsNull() || v.IsUnknown() {
		return v
	}
	inner, diags := v.AsStructMapT(ctx)
	if diags.HasError() {
		return v
	}
	for k := range inner {
		e := inner[k]
		resolveInner(ctx, &e)
		inner[k] = e
	}
	if rebuilt, ok := v.KnownValue(ctx, inner).(NestedObjectMap[T]); ok {
		return rebuilt
	}
	return v
}
