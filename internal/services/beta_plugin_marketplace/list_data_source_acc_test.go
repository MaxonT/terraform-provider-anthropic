// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for the anthropic_beta_plugin_marketplaces data source. Claude Enterprise only: run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the plugins scope> go test ./internal/services/beta_plugin_marketplace/ -run TestAccPluginMarketplaces -v
package beta_plugin_marketplace_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// Every Claude Enterprise organization has at least its own library
// marketplace.
func TestAccPluginMarketplaces_dataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_beta_plugin_marketplaces" "all" {}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.anthropic_beta_plugin_marketplaces.all", "items.0.id"),
					resource.TestCheckResourceAttrSet("data.anthropic_beta_plugin_marketplaces.all", "items.0.name"),
				),
			},
		},
	})
}
