// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type MapLike interface {
	basetypes.MapValuable
	ValueAttr(ctx context.Context) (any, diag.Diagnostics)
	NullValue(ctx context.Context) MapLike
	UnknownValue(ctx context.Context) MapLike
	KnownValue(ctx context.Context, T any) MapLike
}

var _ MapLike = (*Map[basetypes.StringValue])(nil)

func (v Map[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.MapValue
	if tv.ElementType(ctx) == nil {
		tv = NullMap[T](ctx).MapValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v Map[T]) NullValue(ctx context.Context) MapLike {
	return NullMap[T](ctx)
}

func (v Map[T]) UnknownValue(ctx context.Context) MapLike {
	return UnknownMap[T](ctx)
}

func (v Map[T]) KnownValue(ctx context.Context, values any) MapLike {
	r, _ := NewMap[T](ctx, values)
	return r
}

// A null map and an empty map mean the same thing (no entries).
func (v Map[T]) MapSemanticEquals(_ context.Context, o basetypes.MapValuable) (bool, diag.Diagnostics) {
	other, ok := o.(Map[T])
	if !ok {
		return false, nil
	}
	if mapEmptyish(v.MapValue) && mapEmptyish(other.MapValue) {
		return true, nil
	}
	return v.MapValue.Equal(other.MapValue), nil
}

func (v Map[T]) Value(ctx context.Context) (map[string]T, diag.Diagnostics) {
	ts := map[string]T{}
	for key, elem := range v.MapValue.Elements() {
		ts[key] = elem.(T)
	}
	return ts, nil
}
