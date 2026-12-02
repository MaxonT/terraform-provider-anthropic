// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ ListLike = (*Set[basetypes.StringValue])(nil)

func (v Set[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.SetValue
	if tv.ElementType(ctx) == nil {
		tv = NullSet[T](ctx).SetValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v Set[T]) NullValue(ctx context.Context) ListLike {
	return NullSet[T](ctx)
}

func (v Set[T]) UnknownValue(ctx context.Context) ListLike {
	return UnknownSet[T](ctx)
}

func (v Set[T]) KnownValue(ctx context.Context, values any) ListLike {
	r, _ := NewSet[T](ctx, values)
	return r
}

func (v Set[T]) IsNullOrUnknown() bool {
	return v.IsNull() || v.IsUnknown()
}

func (v Set[T]) Value(ctx context.Context) ([]T, diag.Diagnostics) {
	ts := []T{}
	for _, elem := range v.SetValue.Elements() {
		ts = append(ts, elem.(T))
	}
	return ts, nil
}
