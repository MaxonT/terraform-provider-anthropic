// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customvalidator_test

import (
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/customvalidator"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSoleElement(t *testing.T) {
	strings := func(values ...string) types.List {
		elements := make([]attr.Value, len(values))
		for i, v := range values {
			elements[i] = types.StringValue(v)
		}
		return types.ListValueMust(types.StringType, elements)
	}
	for name, tc := range map[string]struct {
		value   types.List
		warning bool
	}{
		"alone":   {strings("unrestricted"), false},
		"others":  {strings("us", "eu"), false},
		"mixed":   {strings("us", "unrestricted"), true},
		"null":    {types.ListNull(types.StringType), false},
		"unknown": {types.ListUnknown(types.StringType), false},
		"unknown element": {
			types.ListValueMust(types.StringType, []attr.Value{types.StringUnknown(), types.StringValue("us")}),
			false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			resp := validator.ListResponse{}
			req := validator.ListRequest{Path: path.Root("geos"), ConfigValue: tc.value}
			customvalidator.SoleElement("unrestricted").ValidateList(ctx, req, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("must never be an error: %v", resp.Diagnostics)
			}
			if got := resp.Diagnostics.WarningsCount() > 0; got != tc.warning {
				t.Fatalf("warning = %v, want %v: %v", got, tc.warning, resp.Diagnostics)
			}
		})
	}
}
