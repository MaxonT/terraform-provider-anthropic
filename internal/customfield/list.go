// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type ListLike interface {
	ValueAttr(ctx context.Context) (any, diag.Diagnostics)
	NullValue(ctx context.Context) ListLike
	UnknownValue(ctx context.Context) ListLike
	KnownValue(ctx context.Context, T any) ListLike
	IsNullOrUnknown() bool
	attr.Value
}

var _ ListLike = (*List[basetypes.StringValue])(nil)

func (v List[T]) ToTerraformValue(ctx context.Context) (tftypes.Value, error) {
	tv := v.ListValue
	if tv.ElementType(ctx) == nil {
		tv = NullList[T](ctx).ListValue
	}
	return tv.ToTerraformValue(ctx)
}

func (v List[T]) NullValue(ctx context.Context) ListLike {
	return NullList[T](ctx)
}

func (v List[T]) UnknownValue(ctx context.Context) ListLike {
	return UnknownList[T](ctx)
}

func (v List[T]) KnownValue(ctx context.Context, values any) ListLike {
	r, _ := NewList[T](ctx, values)
	return r
}

func (v List[T]) IsNullOrUnknown() bool {
	return v.IsNull() || v.IsUnknown()
}

func (v List[T]) Value(ctx context.Context) ([]T, diag.Diagnostics) {
	ts := []T{}
	for _, elem := range v.ListValue.Elements() {
		ts = append(ts, elem.(T))
	}
	return ts, nil
}

func Strings(list List[basetypes.StringValue]) []string {
	values := []string{}
	for _, elem := range list.Elements() {
		if s := elem.(basetypes.StringValue); !s.IsNull() && !s.IsUnknown() {
			values = append(values, s.ValueString())
		}
	}
	return values
}
