// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_service_account. Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/service_account/ -run TestAccServiceAccount -v
//
// Destroy archives the service account, which is permanent.
package service_account_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A service account is created with the server's default role and reads back
// without drift. The test then changes its description in place, finds it
// with the data source, and imports it by ID into equivalent state.
func TestAccServiceAccount_roundTrip(t *testing.T) {
	name := "tf-acc-svac-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + serviceAccountConfig(name, "Created by the acceptance tests."),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_service_account.test", "name", name),
					resource.TestCheckResourceAttrSet("anthropic_service_account.test", "id"),
					resource.TestCheckResourceAttr("anthropic_service_account.test", "organization_role", "developer"),
					resource.TestCheckResourceAttrPair("data.anthropic_service_account.by_id", "name", "anthropic_service_account.test", "name"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + serviceAccountConfig(name, "Created by the acceptance tests."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + serviceAccountConfig(name, "Updated by the acceptance tests."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_service_account.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("anthropic_service_account.test", "description", "Updated by the acceptance tests."),
			},
			{
				ResourceName:      "anthropic_service_account.test",
				ImportState:       true,
				ImportStateVerify: true,
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
		},
	})
}

// serviceAccountConfig turns deletion protection off, so that the harness can
// destroy the service account afterwards.
func serviceAccountConfig(name, description string) string {
	return `
resource "anthropic_service_account" "test" {
  name                = "` + name + `"
  description         = "` + description + `"
  deletion_protection = false
}

data "anthropic_service_account" "by_id" {
  service_account_id = anthropic_service_account.test.id
}
`
}

// A service account is protected unless its configuration says otherwise: a
// plan that would archive it (a destroy, or the replacement a rename forces)
// fails without touching it, and so does one that turns protection off in the
// same change. Turning protection off on its own updates in place; after that
// the rename replaces the service account.
func TestAccServiceAccount_deletionProtection(t *testing.T) {
	name := "tf-acc-svac-protected-" + acctest.RandString(8)
	refused := regexp.MustCompile(`Service account is protected from deletion`)
	config := func(name, protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_service_account" "test" {
  name = "` + name + `"
  ` + protection + `
}
`
	}
	var serviceAccountID string
	// The harness cannot destroy a service account that is still protected, so
	// a step that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if serviceAccountID != "" {
			client := anthropic.NewClient()
			_, _ = client.Organization.ServiceAccounts.Archive(context.Background(), serviceAccountID)
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(name, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_service_account.test", "deletion_protection", "true"),
					func(st *terraform.State) error {
						serviceAccountID = st.RootModule().Resources["anthropic_service_account.test"].Primary.ID
						return nil
					},
				),
			},
			{
				Config:      config(name+"-renamed", ""),
				PlanOnly:    true,
				ExpectError: refused,
			},
			{
				Config:      config(name, ""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				// The state still says protected, so turning protection off
				// cannot ride along with the change that archives the account.
				Config:      config(name+"-renamed", "deletion_protection = false"),
				PlanOnly:    true,
				ExpectError: refused,
			},
			{
				Config: config(name, "deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_service_account.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_service_account.test", "deletion_protection", "false"),
					resource.TestCheckResourceAttrPtr("anthropic_service_account.test", "id", &serviceAccountID),
				),
			},
			{
				Config: config(name+"-renamed", "deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_service_account.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.TestCheckResourceAttrWith("anthropic_service_account.test", "id", func(v string) error {
					if v == serviceAccountID {
						return fmt.Errorf("the service account still has id %s; a rename must replace it", v)
					}
					return nil
				}),
			},
		},
	})
}
