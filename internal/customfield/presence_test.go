// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRequiresReplaceIfPresenceChanged(t *testing.T) {
	attrTypes := map[string]attr.Type{"token": types.StringType}
	object := func(token string) types.Object {
		return types.ObjectValueMust(attrTypes, map[string]attr.Value{"token": types.StringValue(token)})
	}
	null := types.ObjectNull(attrTypes)
	unknown := types.ObjectUnknown(attrTypes)

	// The framework skips replacement on create and destroy, which it detects
	// from the whole resource being null, so both sides carry a live resource.
	resource := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})

	cases := map[string]struct {
		state, plan types.Object
		want        bool
	}{
		"added":           {state: null, plan: object("a"), want: true},
		"removed":         {state: object("a"), plan: null, want: true},
		"child edited":    {state: object("a"), plan: object("b"), want: false},
		"unchanged":       {state: object("a"), plan: object("a"), want: false},
		"still absent":    {state: null, plan: null, want: false},
		"plan unknown":    {state: null, plan: unknown, want: false},
		"unknown to null": {state: unknown, plan: null, want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			req := planmodifier.ObjectRequest{
				State:       tfsdk.State{Raw: resource},
				Plan:        tfsdk.Plan{Raw: resource},
				StateValue:  tc.state,
				PlanValue:   tc.plan,
				ConfigValue: tc.plan,
			}
			resp := &planmodifier.ObjectResponse{PlanValue: tc.plan}
			RequiresReplaceIfPresenceChanged().PlanModifyObject(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if resp.RequiresReplace != tc.want {
				t.Fatalf("RequiresReplace = %v, want %v", resp.RequiresReplace, tc.want)
			}
		})
	}
}
