// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0
// Modified by Anthropic.

package customfield

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ basetypes.DynamicTypable                    = (*NormalizedDynamicType)(nil)
	_ basetypes.DynamicValuableWithSemanticEquals = (*NormalizedDynamicValue)(nil)
	_ planmodifier.Dynamic                        = (*NormalizingDynamicPlanModifier)(nil)
)

type NormalizedDynamicType struct {
	basetypes.DynamicType
}

func (t NormalizedDynamicType) ValueFromDynamic(ctx context.Context, in types.Dynamic) (basetypes.DynamicValuable, diag.Diagnostics) {
	return RawNormalizedDynamicValue(in), nil
}

func (t NormalizedDynamicType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.DynamicType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}

	dynValue, ok := attrValue.(types.Dynamic)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}

	dynValuable, diags := t.ValueFromDynamic(ctx, dynValue)
	if diags.HasError() {
		return nil, fmt.Errorf("unexpected error converting DynamicValue to DynamicValuableWithSemanticEquals: %v", diags)
	}

	return dynValuable, nil

}

func (t NormalizedDynamicType) ValueType(context.Context) attr.Value {
	return NormalizedDynamicValue{}
}

func (t NormalizedDynamicType) Equal(o attr.Type) bool {
	other, ok := o.(NormalizedDynamicType)
	if !ok {
		return false
	}

	return t.DynamicType.Equal(other.DynamicType)
}

func (t NormalizedDynamicType) String() string {
	return "Normalized" + t.DynamicType.String()
}

type NormalizedDynamicValue struct {
	types.Dynamic
}

func (v NormalizedDynamicValue) Type(context.Context) attr.Type {
	return NormalizedDynamicType{}
}

func RawNormalizedDynamicValue(in types.Dynamic) NormalizedDynamicValue {
	return NormalizedDynamicValue{in}
}

func RawNormalizedDynamicValueFrom(in attr.Value) NormalizedDynamicValue {
	return NormalizedDynamicValue{basetypes.NewDynamicValue(in)}
}

func (v NormalizedDynamicValue) ToDynamicValue(ctx context.Context) (types.Dynamic, diag.Diagnostics) {
	return v.Dynamic, nil
}
