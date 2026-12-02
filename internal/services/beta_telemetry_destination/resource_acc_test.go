// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for anthropic_beta_telemetry_destination and its two data sources.
// Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/beta_telemetry_destination/ -run TestAccTelemetryDestination -v
//
// On platform = "aws", AWS credentials and TF_ACC_PROVIDER_SETTINGS=<the body of
// a provider block on aws> replace the last two. The block has to pin
// aws_account_id, which rules out an API key. On platform = "google_cloud" the
// provider refuses these types, so the first plan fails.
//
// The organization must have telemetry destinations enabled for that kind of
// credential, or the create fails with a 404 or a 401. It can hold 10
// destinations, so it must have fewer.
//
// TestAccTelemetryDestination_workspaces also creates two workspaces. Destroy
// archives them, which is permanent.
package beta_telemetry_destination_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const (
	destinationAddr     = "anthropic_beta_telemetry_destination.test"
	destinationDataAddr = "data.anthropic_beta_telemetry_destination.test"
)

// The API checks only the form of endpoint_url on a write, so no collector has
// to exist. It never returns a header's value, so only the name is checked.
func TestAccTelemetryDestination_lifecycle(t *testing.T) {
	name := "tf-acc-tdst-" + acctest.RandString(8)
	renamed := name + "-renamed"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + destinationConfig(name) + destinationListed(name, destinationAddr),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(destinationAddr, "header_names.0", "authorization"),
					resource.TestCheckResourceAttr(destinationDataAddr, "display_name", name),
					resource.TestCheckOutput("listed", "true"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + destinationConfig(renamed) + destinationListed(renamed, destinationAddr),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(destinationAddr, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(destinationAddr, tfjsonpath.New("header_names"),
							knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("authorization")})),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(destinationAddr, "header_names.0", "authorization"),
					resource.TestCheckResourceAttr(destinationDataAddr, "display_name", renamed),
					resource.TestCheckOutput("listed", "true"),
				),
			},
			{
				ResourceName:            destinationAddr,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"headers_wo_version"},
			},
			{
				Config:  tacc.ProviderConfig(t) + destinationConfig(renamed),
				Destroy: true,
			},
			{
				// Not a CheckDestroy: that needs a client of its own, and only
				// the provider reaches whatever the run's provider block names.
				Config: tacc.ProviderConfig(t) + destinationListed(renamed, ""),
				Check:  resource.TestCheckOutput("listed", "false"),
			},
		},
	})
}

// Every change of workspaces updates the destination in place. The harness
// plans again after each apply and fails on a diff, which is what checks that
// a refresh reads the same list back.
func TestAccTelemetryDestination_workspaces(t *testing.T) {
	suffix := acctest.RandString(8)
	const a, b = "anthropic_workspace.a.id", "anthropic_workspace.b.id"
	config := func(workspaces string) string {
		return tacc.ProviderConfig(t) + destinationWorkspacesConfig(suffix, workspaces)
	}
	ids := statecheck.CompareValue(compare.ValuesSame())
	sameID := func() []statecheck.StateCheck {
		return []statecheck.StateCheck{ids.AddStateValue(destinationAddr, tfjsonpath.New("id"))}
	}
	inPlace := func(workspaces string, checks ...resource.TestCheckFunc) resource.TestStep {
		return resource.TestStep{
			Config: config(workspaces),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(destinationAddr, plancheck.ResourceActionUpdate),
				},
			},
			ConfigStateChecks: sameID(),
			Check:             resource.ComposeAggregateTestCheckFunc(checks...),
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            config(`{ all = {} }`),
				ConfigStateChecks: sameID(),
			},
			inPlace(`{ include = { workspace_ids = [`+a+`, `+b+`] } }`,
				resource.TestCheckResourceAttr(destinationAddr, "workspaces.include.workspace_ids.#", "2"),
				resource.TestCheckTypeSetElemAttrPair(destinationAddr, "workspaces.include.workspace_ids.*", "anthropic_workspace.a", "id"),
				resource.TestCheckTypeSetElemAttrPair(destinationAddr, "workspaces.include.workspace_ids.*", "anthropic_workspace.b", "id"),
			),
			inPlace(`{ include = { workspace_ids = [`+a+`] } }`,
				resource.TestCheckResourceAttr(destinationAddr, "workspaces.include.workspace_ids.#", "1"),
				resource.TestCheckTypeSetElemAttrPair(destinationAddr, "workspaces.include.workspace_ids.*", "anthropic_workspace.a", "id"),
			),
			{
				ResourceName:            destinationAddr,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"headers_wo_version"},
			},
			inPlace(`{ exclude = { workspace_ids = [`+a+`] } }`,
				resource.TestCheckNoResourceAttr(destinationAddr, "workspaces.include.%"),
				resource.TestCheckResourceAttr(destinationAddr, "workspaces.exclude.workspace_ids.#", "1"),
				resource.TestCheckTypeSetElemAttrPair(destinationAddr, "workspaces.exclude.workspace_ids.*", "anthropic_workspace.a", "id"),
			),
			inPlace(`{ exclude = {} }`,
				resource.TestCheckNoResourceAttr(destinationAddr, "workspaces.exclude.workspace_ids.#"),
			),
			inPlace(`{ all = {} }`,
				resource.TestCheckNoResourceAttr(destinationAddr, "workspaces.exclude.%"),
			),
		},
	})
}

// destinationWorkspacesConfig turns deletion protection off, so that the
// harness can destroy the workspaces the test created.
func destinationWorkspacesConfig(suffix, workspaces string) string {
	return `
resource "anthropic_workspace" "a" {
  name                = "tf-acc-tdst-a-` + suffix + `"
  tags                = { purpose = "acceptance-test" }
  deletion_protection = false
}

resource "anthropic_workspace" "b" {
  name                = "tf-acc-tdst-b-` + suffix + `"
  tags                = { purpose = "acceptance-test" }
  deletion_protection = false
}

resource "anthropic_beta_telemetry_destination" "test" {
  display_name       = "tf-acc-tdst-` + suffix + `"
  endpoint_url       = "https://tf-acc-collector.example.com"
  headers_wo         = { authorization = "Bearer tf-acc" }
  headers_wo_version = 1
  traces             = { enabled = false }
  workspaces         = ` + workspaces + `
}
`
}

// With traces off, the API sends nothing to the made-up endpoint.
func destinationConfig(name string) string {
	return `
resource "anthropic_beta_telemetry_destination" "test" {
  display_name       = "` + name + `"
  endpoint_url       = "https://tf-acc-collector.example.com"
  headers_wo         = { authorization = "Bearer tf-acc" }
  headers_wo_version = 1
  traces             = { enabled = false }
  workspaces         = { all = {} }
}

data "anthropic_beta_telemetry_destination" "test" {
  destination_id = anthropic_beta_telemetry_destination.test.id
}
`
}

// destinationListed outputs whether the organization has a destination of this
// name, read after any change to dependsOn.
func destinationListed(name, dependsOn string) string {
	return `
data "anthropic_beta_telemetry_destinations" "all" {
  depends_on = [` + dependsOn + `]
}

output "listed" {
  value = contains(data.anthropic_beta_telemetry_destinations.all.items[*].display_name, "` + name + `")
}
`
}
