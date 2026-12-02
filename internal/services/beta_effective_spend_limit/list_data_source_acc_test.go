// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for the anthropic_beta_effective_spend_limits data source. Claude Enterprise only: run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the spend limits scope> go test ./internal/services/beta_effective_spend_limit/ -run TestAccEffectiveSpendLimits -v
package beta_effective_spend_limit_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// Every member has an effective limit row, whether it comes from their own
// limit, a group's or the seat tier's default. Which `source` arm is set
// depends on that, so the test checks the fields every row carries.
func TestAccEffectiveSpendLimits_dataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_beta_effective_spend_limits" "all" {
  max_items = 5
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.anthropic_beta_effective_spend_limits.all", "items.0.currency"),
					resource.TestCheckResourceAttrSet("data.anthropic_beta_effective_spend_limits.all", "items.0.period"),
					resource.TestCheckResourceAttrSet("data.anthropic_beta_effective_spend_limits.all", "items.0.period_to_date_spend"),
				),
			},
		},
	})
}
