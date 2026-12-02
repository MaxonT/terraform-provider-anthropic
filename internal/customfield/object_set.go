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

var _ NestedObjectListLike = (*NestedObjectSet[basetypes.StringValue])(nil)

func (v NestedObjectSet[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.SetValue
	if tv.ElementType(ctx) == nil {
		tv = NullObjectSet[T](ctx).SetValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v NestedObjectSet[T]) NullValue(ctx context.Context) NestedObjectListLike {
	return NullObjectSet[T](ctx)
}

func (v NestedObjectSet[T]) UnknownValue(ctx context.Context) NestedObjectListLike {
	return UnknownObjectSet[T](ctx)
}

func (v NestedObjectSet[T]) KnownValue(ctx context.Context, anyValues any) NestedObjectListLike {
	r, diags := NewObjectSet(ctx, anyValues.([]T))
	if diags.HasError() {
		panic(fmt.Errorf("unexpected error creating NestedObjectSet: %v", diags))
	}
	return r
}

func (v NestedObjectSet[T]) IsNullOrUnknown() bool {
	return v.IsNull() || v.IsUnknown()
}

// A null set and an empty set mean the same thing (no items).
func (v NestedObjectSet[T]) SetSemanticEquals(_ context.Context, o basetypes.SetValuable) (bool, diag.Diagnostics) {
	other, ok := o.(NestedObjectSet[T])
	if !ok {
		return false, nil
	}
	if setEmptyish(v.SetValue) && setEmptyish(other.SetValue) {
		return true, nil
	}
	return v.SetValue.Equal(other.SetValue), nil
}

func setEmptyish(s basetypes.SetValue) bool {
	return s.IsNull() || (!s.IsUnknown() && len(s.Elements()) == 0)
}

func (v NestedObjectSet[T]) Value(ctx context.Context) ([]attr.Value, diag.Diagnostics) {
	return v.SetValue.Elements(), nil
}
