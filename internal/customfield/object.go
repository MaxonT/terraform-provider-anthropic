// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type NestedObjectLike interface {
	basetypes.ObjectValuable
	ValueAny(ctx context.Context) (any, diag.Diagnostics)
	NullValue(ctx context.Context) NestedObjectLike
	UnknownValue(ctx context.Context) NestedObjectLike
	KnownValue(ctx context.Context, t any) NestedObjectLike
}

var _ NestedObjectLike = (*NestedObject[struct{}])(nil)

func (v NestedObject[T]) ToObjectValue(ctx context.Context) (basetypes.ObjectValue, diag.Diagnostics) {
	// if the struct is initialized as the zero value, initialize the object type
	// before returning.
	if v.ObjectValue.AttributeTypes(ctx) == nil {
		v.ObjectValue = NullObject[T](ctx).ObjectValue
	}
	return v.ObjectValue.ToObjectValue(ctx)
}

func (v NestedObject[T]) NullValue(ctx context.Context) NestedObjectLike {
	return NullObject[T](ctx)
}

func (v NestedObject[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.ObjectValue
	if v.ObjectValue.Equal(basetypes.ObjectValue{}) {
		tv = NullObject[T](ctx).ObjectValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v NestedObject[T]) UnknownValue(ctx context.Context) NestedObjectLike {
	return UnknownObject[T](ctx)
}

func (v NestedObject[T]) KnownValue(ctx context.Context, t any) NestedObjectLike {
	r, _ := NewObject(ctx, t.(*T))
	return r
}
