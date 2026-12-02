// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_rbac_group. Claude Enterprise only: run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the groups scope> go test ./internal/services/beta_rbac_group/ -run TestAccRBACGroup -v
package beta_rbac_group_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A group is created as a direct (not SCIM) group and reads back without
// drift. The test then renames it in place, finds it with the data source,
// and imports it by ID into equivalent state.
func TestAccRBACGroup_roundTrip(t *testing.T) {
	name := "tf-acc-group-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + rbacGroupConfig(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_rbac_group.test", "name", name),
					resource.TestCheckResourceAttrSet("anthropic_beta_rbac_group.test", "id"),
					resource.TestCheckResourceAttr("anthropic_beta_rbac_group.test", "source_type", "direct"),
					resource.TestCheckResourceAttrPair("data.anthropic_beta_rbac_group.by_id", "name", "anthropic_beta_rbac_group.test", "name"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + rbacGroupConfig(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + rbacGroupConfig(name+"-renamed"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_rbac_group.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("anthropic_beta_rbac_group.test", "name", name+"-renamed"),
			},
			{
				ResourceName:      "anthropic_beta_rbac_group.test",
				ImportState:       true,
				ImportStateVerify: true,
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
		},
	})
}

// rbacGroupConfig turns deletion protection off, so that the harness can
// destroy the group afterwards.
func rbacGroupConfig(name string) string {
	return `
resource "anthropic_beta_rbac_group" "test" {
  name                = "` + name + `"
  deletion_protection = false
}

data "anthropic_beta_rbac_group" "by_id" {
  rbac_group_id = anthropic_beta_rbac_group.test.id
}
`
}
