// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_workspace and its service-account membership.
// Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/workspace/ -run TestAccWorkspace -v
//
// Destroy archives the workspace and the service account, which is permanent.
// TestAccWorkspace_dataSourceOfListedWorkspace creates nothing, and needs a
// workspace besides the default one.
package workspace_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A workspace is created with the server's defaults for colour and data
// residency and reads back without drift, including the upper-cased colour.
// The test then renames it in place, adds a service account as a member, lists
// it with the data source, and imports both by ID (the membership by its
// composite ID).
func TestAccWorkspace_roundTrip(t *testing.T) {
	suffix := acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + workspaceConfig("tf-acc-ws-"+suffix, suffix),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_workspace.test", "name", "tf-acc-ws-"+suffix),
					resource.TestCheckResourceAttrSet("anthropic_workspace.test", "id"),
					resource.TestCheckResourceAttrSet("anthropic_workspace.test", "display_color"),
					resource.TestCheckResourceAttr("anthropic_workspace.test", "data_residency.workspace_geo", "us"),
					resource.TestCheckResourceAttrPair("anthropic_workspace_service_account.test", "workspace_id", "anthropic_workspace.test", "id"),
					resource.TestCheckResourceAttr("anthropic_workspace_service_account.test", "workspace_role", "workspace_developer"),
					resource.TestCheckResourceAttrPair("data.anthropic_workspace.by_id", "name", "anthropic_workspace.test", "name"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + workspaceConfig("tf-acc-ws-"+suffix, suffix),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + workspaceConfig("tf-acc-ws-renamed-"+suffix, suffix),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_workspace.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("anthropic_workspace_service_account.test", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ResourceName:      "anthropic_workspace.test",
				ImportState:       true,
				ImportStateVerify: true,
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
			{
				ResourceName:      "anthropic_workspace_service_account.test",
				ImportState:       true,
				ImportStateIdFunc: membershipImportID,
				ImportStateVerify: true,
			},
		},
	})
}

// membershipImportID is the membership's documented import id,
// <workspace_id>/<service_account_id>.
func membershipImportID(s *terraform.State) (string, error) {
	m := s.RootModule().Resources["anthropic_workspace_service_account.test"]
	return m.Primary.Attributes["workspace_id"] + "/" + m.Primary.Attributes["service_account_id"], nil
}

// workspaceConfig turns deletion protection off, so that the harness can
// destroy what the test created.
func workspaceConfig(name, suffix string) string {
	return `
resource "anthropic_workspace" "test" {
  name                = "` + name + `"
  tags                = { purpose = "acceptance-test" }
  deletion_protection = false
}

resource "anthropic_service_account" "test" {
  name                = "tf-acc-ws-svac-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_workspace_service_account" "test" {
  workspace_id       = anthropic_workspace.test.id
  service_account_id = anthropic_service_account.test.id
  workspace_role     = "workspace_developer"
}

data "anthropic_workspace" "by_id" {
  workspace_id = anthropic_workspace.test.id
}
`
}

// A workspace is protected unless its configuration says otherwise: destroying
// it fails without archiving it. Turning protection off on its own updates the
// workspace in place, after which the harness can destroy it.
func TestAccWorkspace_deletionProtection(t *testing.T) {
	name := "tf-acc-ws-protected-" + acctest.RandString(8)
	refused := regexp.MustCompile(`Workspace is protected from deletion`)
	config := func(protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_workspace" "test" {
  name = "` + name + `"
  ` + protection + `
}
`
	}
	var workspaceID string
	// The harness cannot destroy a workspace that is still protected, so a
	// step that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if workspaceID != "" {
			client := anthropic.NewClient()
			_, _ = client.Organization.Workspaces.Archive(context.Background(), workspaceID)
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_workspace.test", "deletion_protection", "true"),
					func(st *terraform.State) error {
						workspaceID = st.RootModule().Resources["anthropic_workspace.test"].Primary.ID
						return nil
					},
				),
			},
			{
				Config:      config(""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				Config: config("deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_workspace.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_workspace.test", "deletion_protection", "false"),
					resource.TestCheckResourceAttrPtr("anthropic_workspace.test", "id", &workspaceID),
				),
			},
		},
	})
}

// A workspace keeps the geo it was created with: a plan that changes it fails,
// and once the value is put back there is nothing to plan for the same
// workspace. "us" is the only geo a configuration can name, in any letter case,
// so the change that reaches the plan is one of case.
func TestAccWorkspace_geoCannotBeChanged(t *testing.T) {
	name := "tf-acc-ws-geo-" + acctest.RandString(8)
	const addr = "anthropic_workspace.test"
	config := func(geo string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_workspace" "test" {
  name                = "` + name + `"
  deletion_protection = false
  data_residency      = { workspace_geo = "` + geo + `" }
}
`
	}
	var workspaceID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("us"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "data_residency.workspace_geo", "us"),
					resource.TestCheckResourceAttrWith(addr, "id", func(v string) error {
						workspaceID = v
						return nil
					}),
				),
			},
			{
				Config:      config("US"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`data_residency\.workspace_geo cannot be changed once it is set`),
			},
			{
				Config: config("us"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "data_residency.workspace_geo", "us"),
					resource.TestCheckResourceAttrPtr(addr, "id", &workspaceID),
				),
			},
		},
	})
}

// Changing a workspace's tags and its name in one apply updates it in place.
// On platform = "aws" the provider sends the tags in a request of their own.
func TestAccWorkspace_tagsWithAnotherField(t *testing.T) {
	suffix := acctest.RandString(8)
	config := func(name, tags string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_workspace" "test" {
  name                = "` + name + `"
  tags                = ` + tags + `
  deletion_protection = false
}
`
	}
	// One value changes, one key goes and one arrives.
	created := config("tf-acc-ws-tags-"+suffix, `{ purpose = "acceptance-test", owner = "terraform" }`)
	updated := config("tf-acc-ws-tags-renamed-"+suffix, `{ purpose = "acceptance-test-updated", team = "sdk" }`)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: created,
			},
			{
				Config: updated,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_workspace.test", plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// The data source reads by ID a workspace that the plural data source lists,
// and the two agree on it.
func TestAccWorkspace_dataSourceOfListedWorkspace(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_workspaces" "listed" {
  max_items = 1
}

data "anthropic_workspace" "by_id" {
  workspace_id = data.anthropic_workspaces.listed.items[0].id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.anthropic_workspace.by_id", "id", "data.anthropic_workspaces.listed", "items.0.id"),
					resource.TestCheckResourceAttrPair("data.anthropic_workspace.by_id", "name", "data.anthropic_workspaces.listed", "items.0.name"),
				),
			},
		},
	})
}

// allowed_inference_geos reads back as written in each form a configuration
// can give it. Left out at create, it records what the workspace was given.
// ["unrestricted"] stays that one-element list, and a list of geos keeps its
// order. Leaving the argument out again keeps the restriction, and only
// ["unrestricted"] lifts it. State straight after an apply holds the planned
// list, so each apply is followed by a step that plans the same configuration
// again: its refresh reads the workspace back, where a list that came back
// different would be a change to plan.
func TestAccWorkspace_allowedInferenceGeos(t *testing.T) {
	name := "tf-acc-ws-geos-" + acctest.RandString(8)
	const addr = "anthropic_workspace.test"
	const geos = "data_residency.allowed_inference_geos"
	config := func(dataResidency string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_workspace" "test" {
  name                = "` + name + `"
  tags                = { purpose = "acceptance-test" }
  deletion_protection = false
  ` + dataResidency + `
}
`
	}

	unset := config("")
	unrestricted := config(`data_residency = { allowed_inference_geos = ["unrestricted"] }`)
	// The default geo has to be one of the allowed ones, so both are set at once.
	usThenGlobal := config(`data_residency = {
    allowed_inference_geos = ["us", "global"]
    default_inference_geo  = "us"
  }`)
	leftOut := config(`data_residency = { default_inference_geo = "us" }`)

	// Which geos a new workspace is given can change, so only their presence is checked.
	isSet := resource.TestCheckResourceAttrSet(addr, geos+".0")
	isUnrestricted := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, geos+".#", "1"),
		resource.TestCheckResourceAttr(addr, geos+".0", "unrestricted"),
	)
	isUSThenGlobal := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, geos+".#", "2"),
		resource.TestCheckResourceAttr(addr, geos+".0", "us"),
		resource.TestCheckResourceAttr(addr, geos+".1", "global"),
		resource.TestCheckResourceAttr(addr, "data_residency.default_inference_geo", "us"),
	)
	updates := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
	}
	nothingToPlan := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: unset, Check: isSet},
			{Config: unset, ConfigPlanChecks: nothingToPlan, Check: isSet},
			// No plan check here: this is a change only if the workspace started restricted.
			{Config: unrestricted, Check: isUnrestricted},
			{Config: unrestricted, ConfigPlanChecks: nothingToPlan, Check: isUnrestricted},
			{Config: usThenGlobal, ConfigPlanChecks: updates, Check: isUSThenGlobal},
			{Config: usThenGlobal, ConfigPlanChecks: nothingToPlan, Check: isUSThenGlobal},
			{Config: leftOut, ConfigPlanChecks: nothingToPlan, Check: isUSThenGlobal},
			{Config: unrestricted, ConfigPlanChecks: updates, Check: isUnrestricted},
			{Config: unrestricted, ConfigPlanChecks: nothingToPlan, Check: isUnrestricted},
			{
				ResourceName:      addr,
				ImportState:       true,
				ImportStateVerify: true,
				// An import starts deletion_protection at its default.
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
		},
	})
}
