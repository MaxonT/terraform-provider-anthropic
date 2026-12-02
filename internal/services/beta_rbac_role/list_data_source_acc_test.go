// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for the anthropic_beta_rbac_roles data source. Claude Enterprise only: run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the roles scope> go test ./internal/services/beta_rbac_role/ -run TestAccRBACRoles -v
package beta_rbac_role_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// An organization may have no custom roles, so the test only requires the
// list to read: `items.#` is set even when it is zero.
func TestAccRBACRoles_dataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_beta_rbac_roles" "all" {}
`,
				Check: resource.TestCheckResourceAttrSet("data.anthropic_beta_rbac_roles.all", "items.#"),
			},
		},
	})
}
