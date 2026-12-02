// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for anthropic_beta_organization_webhook and its two data
// sources. Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/beta_organization_webhook/ -run TestAccOrganizationWebhook -v
//
// The organization must have organization webhooks enabled, or the create fails
// with a 404.
package beta_organization_webhook_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const (
	webhookAddr     = "anthropic_beta_organization_webhook.test"
	webhookDataAddr = "data.anthropic_beta_organization_webhook.test"

	opened   = "user_profile.enforcement_action_opened"
	resolved = "user_profile.enforcement_action_resolved"
)

// An endpoint is created, reads back without drift and is found by both data
// sources. Its URL, events, name and description then change in place. Removing
// name and description from the configuration keeps them, and "" clears them.
// The test then imports the endpoint by id, destroys it, and no longer finds it.
//
// Nothing has to listen at the URL: a scratch organization raises none of these
// events, so nothing is delivered.
func TestAccOrganizationWebhook_lifecycle(t *testing.T) {
	name := "tf-acc-wep-" + acctest.RandString(8)
	renamed := name + "-renamed"
	var id string

	created := webhookConfig("https://tf-acc-receiver.example.com/first", `name = "`+name+`"`, opened, resolved)
	updated := webhookConfig("https://tf-acc-receiver.example.com/second", `name = "`+renamed+`"
  description = "Updated by the acceptance tests."`, opened)
	omitted := webhookConfig("https://tf-acc-receiver.example.com/second", "", opened)
	cleared := webhookConfig("https://tf-acc-receiver.example.com/second", `name = "`+renamed+`"
  description = ""`, opened)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + created + webhookListed(name, webhookAddr),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(webhookAddr, "id"),
					resource.TestCheckResourceAttr(webhookAddr, "enabled_events.#", "2"),
					resource.TestCheckTypeSetElemAttr(webhookAddr, "enabled_events.*", opened),
					resource.TestCheckTypeSetElemAttr(webhookAddr, "enabled_events.*", resolved),
					resource.TestCheckResourceAttr(webhookAddr, "description", ""),
					resource.TestCheckResourceAttr(webhookAddr, "state", "enabled"),
					resource.TestCheckNoResourceAttr(webhookAddr, "signing_secret"),
					resource.TestCheckResourceAttrPair(webhookDataAddr, "url", webhookAddr, "url"),
					resource.TestCheckResourceAttr(webhookDataAddr, "enabled_events.#", "2"),
					resource.TestCheckOutput("listed", "true"),
					func(st *terraform.State) error {
						id = st.RootModule().Resources[webhookAddr].Primary.ID
						return nil
					},
				),
			},
			{
				Config: tacc.ProviderConfig(t) + created + webhookListed(name, webhookAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + updated + webhookListed(renamed, webhookAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(webhookAddr, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(webhookAddr, "id", &id),
					resource.TestCheckResourceAttr(webhookDataAddr, "url", "https://tf-acc-receiver.example.com/second"),
					resource.TestCheckResourceAttr(webhookDataAddr, "name", renamed),
					resource.TestCheckResourceAttr(webhookDataAddr, "description", "Updated by the acceptance tests."),
					resource.TestCheckResourceAttr(webhookDataAddr, "enabled_events.#", "1"),
					resource.TestCheckTypeSetElemAttr(webhookDataAddr, "enabled_events.*", opened),
					resource.TestCheckOutput("listed", "true"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + omitted + webhookListed(renamed, webhookAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(webhookAddr, "name", renamed),
					resource.TestCheckResourceAttr(webhookAddr, "description", "Updated by the acceptance tests."),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + cleared + webhookListed(renamed, webhookAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(webhookAddr, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(webhookAddr, "id", &id),
					resource.TestCheckResourceAttr(webhookDataAddr, "name", renamed),
					resource.TestCheckResourceAttr(webhookDataAddr, "description", ""),
				),
			},
			{
				ResourceName:      webhookAddr,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:  tacc.ProviderConfig(t) + cleared,
				Destroy: true,
			},
			{
				// Not a CheckDestroy: that needs a client of its own, and only
				// the provider reaches whatever the run's provider block names.
				Config: tacc.ProviderConfig(t) + webhookListed(renamed, ""),
				Check:  resource.TestCheckOutput("listed", "false"),
			},
		},
	})
}

func webhookConfig(url, optional string, events ...string) string {
	list := ""
	for _, event := range events {
		list += `"` + event + `", `
	}
	return `
resource "anthropic_beta_organization_webhook" "test" {
  url            = "` + url + `"
  enabled_events = [` + list + `]
  ` + optional + `
}

data "anthropic_beta_organization_webhook" "test" {
  webhook_endpoint_id = anthropic_beta_organization_webhook.test.id
}
`
}

// webhookListed outputs whether the organization has an endpoint of this name,
// read after any change to dependsOn.
func webhookListed(name, dependsOn string) string {
	return `
data "anthropic_beta_organization_webhooks" "all" {
  depends_on = [` + dependsOn + `]
}

output "listed" {
  value = contains(data.anthropic_beta_organization_webhooks.all.items[*].name, "` + name + `")
}
`
}
