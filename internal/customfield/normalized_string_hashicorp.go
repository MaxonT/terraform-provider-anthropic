// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0
// Modified by Anthropic.

package customfield

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// A NormalizedString is a string attribute whose value the server stores in
// a canonical form: two values are semantically equal when they normalize to
// the same string, so a config value that reads back canonicalized ("…/v1/"
// -> "…/v1", "GitHub.com" -> "github.com") is not drift and — for a
// replace-on-change attribute — not a replacement. The user's spelling stays
// in state (the framework keeps the prior value when the new one is
// semantically equal). N selects the normalization; each instantiation is a
// distinct type the schema, the models and apijson agree on.
type NormalizedString[N Normalizer] struct {
	basetypes.StringValue
}

// NormalizedStringType is the attribute type of NormalizedString[N].
type NormalizedStringType[N Normalizer] struct {
	basetypes.StringType
}

var (
	_ basetypes.StringTypable                    = URLStringType{}
	_ basetypes.StringValuableWithSemanticEquals = URLString{}
	_ NormalizedStringValuable                   = URLString{}
	_ NormalizedStringValuable                   = CaseInsensitiveString{}
)

// --- constructors ---

func NewNormalizedStringNull[N Normalizer]() NormalizedString[N] {
	return NormalizedString[N]{StringValue: basetypes.NewStringNull()}
}

func NewNormalizedStringUnknown[N Normalizer]() NormalizedString[N] {
	return NormalizedString[N]{StringValue: basetypes.NewStringUnknown()}
}

func NewNormalizedStringValue[N Normalizer](value string) NormalizedString[N] {
	return NormalizedString[N]{StringValue: basetypes.NewStringValue(value)}
}

func NewNormalizedStringPointerValue[N Normalizer](value *string) NormalizedString[N] {
	return NormalizedString[N]{StringValue: basetypes.NewStringPointerValue(value)}
}

// --- type ---

func (t NormalizedStringType[N]) String() string {
	var n N
	return "customfield." + n.Name() + "StringType"
}

func (t NormalizedStringType[N]) ValueType(context.Context) attr.Value {
	return NormalizedString[N]{}
}

func (t NormalizedStringType[N]) Equal(o attr.Type) bool {
	other, ok := o.(NormalizedStringType[N])
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t NormalizedStringType[N]) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return NormalizedString[N]{StringValue: in}, nil
}

func (t NormalizedStringType[N]) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}
	stringValuable, diags := t.ValueFromString(ctx, stringValue)
	if diags.HasError() {
		return nil, fmt.Errorf("unexpected error converting StringValue to StringValuable: %v", diags)
	}
	return stringValuable, nil
}

// --- value ---

func (v NormalizedString[N]) Type(context.Context) attr.Type {
	return NormalizedStringType[N]{}
}

func (v NormalizedString[N]) Equal(o attr.Value) bool {
	other, ok := o.(NormalizedString[N])
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

// StringSemanticEquals: equal after normalization. Null/unknown never reach
// here (the framework only asks about known values).
func (v NormalizedString[N]) StringSemanticEquals(_ context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	newValue, ok := newValuable.(NormalizedString[N])
	if !ok {
		diags.AddError(
			"Semantic Equality Check Error",
			"An unexpected value type was received while performing semantic equality checks. "+
				"Please report this to the provider developers.\n\n"+
				"Expected Value Type: "+fmt.Sprintf("%T", v)+"\n"+
				"Got Value Type: "+fmt.Sprintf("%T", newValuable),
		)
		return false, diags
	}
	var n N
	return n.Normalize(v.ValueString()) == n.Normalize(newValue.ValueString()), diags
}
