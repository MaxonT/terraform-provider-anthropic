// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Includes modified code from terraform-provider-cloudflare, Copyright 2026 Cloudflare, Apache-2.0.

package customfield

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type NestedObjectListLike interface {
	AsStructSlice(ctx context.Context) (any, diag.Diagnostics)
	NullValue(ctx context.Context) NestedObjectListLike
	UnknownValue(ctx context.Context) NestedObjectListLike
	KnownValue(ctx context.Context, T any) NestedObjectListLike
	IsNullOrUnknown() bool
	attr.Value
}

var _ NestedObjectListLike = (*NestedObjectList[basetypes.StringValue])(nil)

func (v NestedObjectList[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.ListValue
	if tv.ElementType(ctx) == nil {
		tv = NullObjectList[T](ctx).ListValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v NestedObjectList[T]) NullValue(ctx context.Context) NestedObjectListLike {
	return NullObjectList[T](ctx)
}

func (v NestedObjectList[T]) UnknownValue(ctx context.Context) NestedObjectListLike {
	return UnknownObjectList[T](ctx)
}

func (v NestedObjectList[T]) KnownValue(ctx context.Context, anyValues any) NestedObjectListLike {
	r, diags := NewObjectList(ctx, anyValues.([]T))
	if diags.HasError() {
		panic(fmt.Errorf("unexpected error creating NestedObjectList: %v", diags))
	}
	return r
}

func (v NestedObjectList[T]) IsNullOrUnknown() bool {
	return v.IsNull() || v.IsUnknown()
}

// A null list and an empty list mean the same thing (no items), so a user
// who omits the field is not perpetually diffed against an API that
// returns []. Everything else defers to strict equality.
func (v NestedObjectList[T]) ListSemanticEquals(_ context.Context, o basetypes.ListValuable) (bool, diag.Diagnostics) {
	other, ok := o.(NestedObjectList[T])
	if !ok {
		return false, nil
	}
	if listEmptyish(v.ListValue) && listEmptyish(other.ListValue) {
		return true, nil
	}
	return v.ListValue.Equal(other.ListValue), nil
}

// listEmptyish reports whether a list is null or has zero elements.
func listEmptyish(l basetypes.ListValue) bool {
	return l.IsNull() || (!l.IsUnknown() && len(l.Elements()) == 0)
}

func (v NestedObjectList[T]) Value(ctx context.Context) ([]attr.Value, diag.Diagnostics) {
	return v.ListValue.Elements(), nil
}
