// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_rbac_group_member. Claude Enterprise only: run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_USER_ID=<user_...> TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the groups and members scopes> go test ./internal/services/beta_rbac_group_member/ -run TestAccRBACGroupMember -v
package beta_rbac_group_member_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A membership has no GET of its own: it reads back through the group's member
// list. The test adds a member to a fresh group, checks the second plan is
// empty, and imports it by <rbac_group_id>/<user_id>.
func TestAccRBACGroupMember_roundTrip(t *testing.T) {
	name := "tf-acc-group-" + acctest.RandString(8)
	userID := tacc.UserID(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + rbacGroupMemberConfig(name, userID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_rbac_group_member.test", "user_id", userID),
					resource.TestCheckResourceAttrPair("anthropic_beta_rbac_group_member.test", "rbac_group_id", "anthropic_beta_rbac_group.test", "id"),
					resource.TestCheckResourceAttrSet("anthropic_beta_rbac_group_member.test", "created_at"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + rbacGroupMemberConfig(name, userID),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:      "anthropic_beta_rbac_group_member.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["anthropic_beta_rbac_group_member.test"]
					if !ok {
						return "", fmt.Errorf("anthropic_beta_rbac_group_member.test not in state")
					}
					return rs.Primary.Attributes["rbac_group_id"] + "/" + rs.Primary.Attributes["user_id"], nil
				},
			},
		},
	})
}

func rbacGroupMemberConfig(name, userID string) string {
	return `
resource "anthropic_beta_rbac_group" "test" {
  name                = "` + name + `"
  deletion_protection = false
}

resource "anthropic_beta_rbac_group_member" "test" {
  rbac_group_id = anthropic_beta_rbac_group.test.id
  user_id       = "` + userID + `"
}
`
}
