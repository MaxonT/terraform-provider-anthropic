// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for the anthropic_organization and anthropic_organization_users
// data sources. Organization-level but read-only: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/organization/ -run TestAccOrganization -v
package organization_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// The organization data source names the organization the run is pinned to,
// and the users data source filters by role.
func TestAccOrganization_dataSources(t *testing.T) {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttrSet("data.anthropic_organization.current", "name"),
		resource.TestMatchResourceAttr("data.anthropic_organization_users.admins", "items.#", regexp.MustCompile(`^[0-5]$`)),
	}
	if org := tacc.OrganizationID(); org != "" {
		checks = append(checks, resource.TestCheckResourceAttr("data.anthropic_organization.current", "id", org))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_organization" "current" {}

data "anthropic_organization_users" "admins" {
  roles     = ["admin"]
  max_items = 5
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(checks...),
			},
		},
	})
}
