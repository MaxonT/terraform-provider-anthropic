// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func fixedOnceSetPlan(state, config, plan types.String) *planmodifier.StringResponse {
	req := planmodifier.StringRequest{
		Path:        path.Root("key_id"),
		StateValue:  state,
		ConfigValue: config,
		PlanValue:   plan,
	}
	resp := &planmodifier.StringResponse{PlanValue: plan}
	FixedOnceSet().PlanModifyString(context.Background(), req, resp)
	return resp
}

func TestFixedOnceSet(t *testing.T) {
	a, b := types.StringValue("a"), types.StringValue("b")
	null, unknown := types.StringNull(), types.StringUnknown()

	cases := map[string]struct {
		state, config, plan types.String
		refused             bool
	}{
		"first value, also on create":   {state: null, config: a, plan: a},
		"first value not yet known":     {state: null, config: unknown, plan: unknown},
		"different value":               {state: a, config: b, plan: b, refused: true},
		"value not yet known":           {state: a, config: unknown, plan: unknown},
		"same value":                    {state: a, config: a, plan: a},
		"same value in another form":    {state: a, config: b, plan: a},
		"left out, value kept":          {state: a, config: null, plan: a},
		"left out, value not yet known": {state: a, config: null, plan: unknown},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resp := fixedOnceSetPlan(tc.state, tc.config, tc.plan)

			if got := resp.Diagnostics.HasError(); got != tc.refused {
				t.Errorf("refused = %v, want %v: %v", got, tc.refused, resp.Diagnostics)
			}
			if resp.RequiresReplace {
				t.Error("the plan replaces the resource")
			}
			if !resp.PlanValue.Equal(tc.plan) {
				t.Errorf("planned %s, want %s", resp.PlanValue, tc.plan)
			}
		})
	}
}

func TestFixedOnceSetNamesTheAttributeAndQuotesNoValue(t *testing.T) {
	diags := fixedOnceSetPlan(types.StringValue("key_old"), types.StringValue("key_new"), types.StringValue("key_new")).Diagnostics
	if len(diags) != 1 {
		t.Fatalf("want one error, got %v", diags)
	}

	if got, want := diags[0].Summary(), "key_id cannot be changed once it is set"; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
	detail := diags[0].Detail()
	for _, want := range []string{
		"If you need to change it, delete and recreate the resource.",
		"Otherwise, or to run terraform destroy, set key_id back to its current value.",
	} {
		if !strings.Contains(detail, want) {
			t.Errorf("%q does not contain %q", detail, want)
		}
	}
	for _, value := range []string{"key_old", "key_new"} {
		if strings.Contains(detail, value) {
			t.Errorf("%q quotes %q", detail, value)
		}
	}
}
