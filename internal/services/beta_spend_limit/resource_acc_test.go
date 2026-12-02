// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_spend_limit. Claude Enterprise only (a
// Console organization sets organization and workspace limits, which are in
// an early access preview): run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_USER_ID=<user_...> TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the spend limits scope> go test ./internal/services/beta_spend_limit/ -run TestAccSpendLimit -v
//
// The member must have no spend limit of their own when the test starts:
// `set` replaces whatever is there and destroy removes it.
package beta_spend_limit_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// `set` both creates and updates, so the amount changes in place under the
// same id. The period defaults to monthly when omitted. Another period is
// another limit, so it replaces the resource.
func TestAccSpendLimit_roundTrip(t *testing.T) {
	userID := tacc.UserID(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + spendLimitConfig(userID, "12300", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_spend_limit.test", "amount", "12300"),
					resource.TestCheckResourceAttr("anthropic_beta_spend_limit.test", "period", "monthly"),
					resource.TestCheckResourceAttr("anthropic_beta_spend_limit.test", "scope.user.user_id", userID),
					resource.TestCheckResourceAttrSet("anthropic_beta_spend_limit.test", "id"),
					resource.TestCheckResourceAttrSet("anthropic_beta_spend_limit.test", "currency"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + spendLimitConfig(userID, "12300", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + spendLimitConfig(userID, "45600", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_spend_limit.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("anthropic_beta_spend_limit.test", "amount", "45600"),
			},
			{
				ResourceName:      "anthropic_beta_spend_limit.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Planned and not applied: not every organization can use every period.
				Config:             tacc.ProviderConfig(t) + spendLimitConfig(userID, "45600", "weekly"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_spend_limit.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}

func spendLimitConfig(userID, amount, period string) string {
	periodLine := ""
	if period != "" {
		periodLine = `  period = "` + period + `"` + "\n"
	}
	return `
resource "anthropic_beta_spend_limit" "test" {
  amount = "` + amount + `"
` + periodLine + `  scope = {
    user = { user_id = "` + userID + `" }
  }
}
`
}
