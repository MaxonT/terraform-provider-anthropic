// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for the anthropic_rate_limits data source. Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/rate_limit/ -run TestAccRateLimits -v
package rate_limit_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// Every organization has rate limits, set by Anthropic; each entry names its
// group and carries at least one limit.
func TestAccRateLimits_dataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_rate_limits" "all" {}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.anthropic_rate_limits.all", "items.0.id"),
					resource.TestCheckResourceAttrSet("data.anthropic_rate_limits.all", "items.0.limits.0.type"),
					resource.TestCheckResourceAttrSet("data.anthropic_rate_limits.all", "items.0.limits.0.value"),
				),
			},
		},
	})
}
