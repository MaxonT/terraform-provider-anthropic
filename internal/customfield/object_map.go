// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type NestedObjectMapLike interface {
	basetypes.MapValuable
	AsStructMap(ctx context.Context) (any, diag.Diagnostics)
	NullValue(ctx context.Context) NestedObjectMapLike
	UnknownValue(ctx context.Context) NestedObjectMapLike
	KnownValue(ctx context.Context, T any) NestedObjectMapLike
}

var _ NestedObjectMapLike = (*NestedObjectMap[basetypes.StringValue])(nil)

func (v NestedObjectMap[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.MapValue
	if tv.ElementType(ctx) == nil {
		tv = NullObjectMap[T](ctx).MapValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v NestedObjectMap[T]) NullValue(ctx context.Context) NestedObjectMapLike {
	return NullObjectMap[T](ctx)
}

func (v NestedObjectMap[T]) UnknownValue(ctx context.Context) NestedObjectMapLike {
	return UnknownObjectMap[T](ctx)
}

func (v NestedObjectMap[T]) KnownValue(ctx context.Context, anyValues any) NestedObjectMapLike {
	r, diags := NewObjectMap(ctx, anyValues.(map[string]T))
	if diags.HasError() {
		panic(fmt.Errorf("unexpected error creating NestedObjectMap: %v", diags))
	}
	return r
}

// A null map and an empty map mean the same thing (no entries).
func (v NestedObjectMap[T]) MapSemanticEquals(_ context.Context, o basetypes.MapValuable) (bool, diag.Diagnostics) {
	other, ok := o.(NestedObjectMap[T])
	if !ok {
		return false, nil
	}
	if mapEmptyish(v.MapValue) && mapEmptyish(other.MapValue) {
		return true, nil
	}
	return v.MapValue.Equal(other.MapValue), nil
}

func mapEmptyish(m basetypes.MapValue) bool {
	return m.IsNull() || (!m.IsUnknown() && len(m.Elements()) == 0)
}

func (v NestedObjectMap[T]) Value(ctx context.Context) (map[string]attr.Value, diag.Diagnostics) {
	return v.MapValue.Elements(), nil
}
