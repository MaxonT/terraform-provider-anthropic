// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/tidwall/gjson"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
)

// The API replaces `match` whole, and a claim must be a string: it answers a
// null claim with a 400. So an update sends only the claims in the plan, and a
// removed claim is left out rather than sent as null.
func TestUpdateSendsOnlyThePlannedClaims(t *testing.T) {
	const twoClaims = `{"claims": {"actor": "bot", "environment": "prod"}, "subject_prefix": "repo:acme/deploys"}`
	for _, tc := range []struct {
		name   string
		stored string
		plan   string
		want   string
	}{
		{
			name:   "a removed claim",
			stored: twoClaims,
			plan:   `{"claims": {"environment": "prod"}, "subject_prefix": "repo:acme/deploys"}`,
			want:   `{"claims":{"environment":"prod"},"subject_prefix":"repo:acme/deploys"}`,
		},
		{
			name:   "claims removed",
			stored: twoClaims,
			plan:   `{"subject_prefix": "repo:acme/deploys"}`,
			want:   `{"claims":{},"subject_prefix":"repo:acme/deploys"}`,
		},
		{
			name:   "an added claim and a changed one",
			stored: twoClaims,
			plan:   `{"claims": {"actor": "bot", "environment": "staging", "ref": "main"}, "subject_prefix": "repo:acme/deploys"}`,
			want:   `{"claims":{"actor":"bot","environment":"staging","ref":"main"},"subject_prefix":"repo:acme/deploys"}`,
		},
		{
			name:   "never any claims",
			stored: `{"subject_prefix": "repo:acme/deploys"}`,
			plan:   `{"subject_prefix": "repo:acme/releases"}`,
			want:   `{"subject_prefix":"repo:acme/releases"}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			api := &fakeRule{}
			rule := func(match string) tfsdk.State {
				m := api.model(t, "")
				m.Match = &FederationRuleMatchModel{}
				if err := apijson.Unmarshal([]byte(match), m.Match); err != nil {
					t.Fatal(err)
				}
				return stateOf(t, m)
			}
			prior := rule(tc.stored)

			resp := &resource.UpdateResponse{State: prior}
			api.resource(t).Update(ctx, resource.UpdateRequest{Plan: tfsdk.Plan(rule(tc.plan)), State: prior}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if len(api.updates) != 1 {
				t.Fatalf("updates = %q", api.updates)
			}
			if got := gjson.Get(api.updates[0], "match").Raw; got != tc.want {
				t.Errorf("match = %s, want %s", got, tc.want)
			}
		})
	}
}
