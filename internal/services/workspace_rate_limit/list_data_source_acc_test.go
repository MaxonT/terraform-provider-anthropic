// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for the anthropic_workspace_rate_limits data source. Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/workspace_rate_limit/ -run TestAccWorkspaceRateLimits -v
//
// Destroy archives the workspace that TestAccWorkspaceRateLimits_dataSource
// creates, which is permanent. TestAccWorkspaceRateLimits_listedWorkspace
// creates nothing, and needs a workspace besides the default one.
package workspace_rate_limit_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A new workspace has no overrides of its own, so its list is empty until
// include_inherited adds what it takes from the organization.
func TestAccWorkspaceRateLimits_dataSource(t *testing.T) {
	name := "tf-acc-wrl-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
resource "anthropic_workspace" "test" {
  name                = "` + name + `"
  deletion_protection = false
}

data "anthropic_workspace_rate_limits" "own" {
  workspace_id = anthropic_workspace.test.id
}

data "anthropic_workspace_rate_limits" "inherited" {
  workspace_id      = anthropic_workspace.test.id
  include_inherited = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.anthropic_workspace_rate_limits.own", "items.#", "0"),
					resource.TestCheckResourceAttrSet("data.anthropic_workspace_rate_limits.inherited", "items.0.limits.0.type"),
				),
			},
		},
	})
}

// The limits of a workspace that is already there, so the test also runs where
// anthropic_workspace is not available. The list leaves out the default
// workspace, whose limits not every organization can read.
func TestAccWorkspaceRateLimits_listedWorkspace(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_workspaces" "listed" {
  max_items = 1
}

data "anthropic_workspace_rate_limits" "inherited" {
  workspace_id      = data.anthropic_workspaces.listed.items[0].id
  include_inherited = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.anthropic_workspace_rate_limits.inherited", "items.0.workspace_id", "data.anthropic_workspaces.listed", "items.0.id"),
					resource.TestCheckResourceAttrSet("data.anthropic_workspace_rate_limits.inherited", "items.0.limits.0.type"),
				),
			},
		},
	})
}
