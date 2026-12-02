// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_federation_rule_workspace.
// Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/federation_rule_workspace/ -run TestAccFederationRuleWorkspace -v
//
// Destroy archives the issuer, the rule, the service account and both
// workspaces, which is permanent.
package federation_rule_workspace_test

import (
	"context"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A rule bound to one workspace is enabled for a second one through the
// attachment resource. The attachment reads back without drift (the refresh
// finds its row in the rule's workspace list and fills in the workspace name
// the enable response leaves null), an attachment removed outside Terraform
// drops out of state so the next plan enables it again, and it imports by
// "<federation_rule_id>/<workspace_id>".
func TestAccFederationRuleWorkspace_roundTrip(t *testing.T) {
	suffix := acctest.RandString(8)
	config := tacc.ProviderConfig(t) + attachmentConfig(suffix)
	var ruleID, workspaceID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("anthropic_federation_rule_workspace.test", "federation_rule_id", "anthropic_federation_rule.test", "id"),
					resource.TestCheckResourceAttrPair("anthropic_federation_rule_workspace.test", "workspace_id", "anthropic_workspace.extra", "id"),
					resource.TestCheckResourceAttrPair("anthropic_federation_rule_workspace.test", "id", "anthropic_workspace.extra", "id"),
					resource.TestCheckResourceAttrSet("anthropic_federation_rule_workspace.test", "created_at"),
					resource.TestCheckResourceAttrWith("anthropic_federation_rule_workspace.test", "federation_rule_id", func(v string) error {
						ruleID = v
						return nil
					}),
					resource.TestCheckResourceAttrWith("anthropic_federation_rule_workspace.test", "workspace_id", func(v string) error {
						workspaceID = v
						return nil
					}),
				),
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.TestCheckResourceAttrPair("anthropic_federation_rule_workspace.test", "workspace_name", "anthropic_workspace.extra", "name"),
			},
			{
				// Someone disables the rule for the workspace outside Terraform.
				PreConfig: func() { removeAttachmentOutOfBand(t, ruleID, workspaceID) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_federation_rule_workspace.test", plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:      "anthropic_federation_rule_workspace.test",
				ImportState:       true,
				ImportStateIdFunc: attachmentImportID,
				ImportStateVerify: true,
			},
		},
	})
}

// attachmentImportID is the attachment's documented import id,
// <federation_rule_id>/<workspace_id>.
func attachmentImportID(s *terraform.State) (string, error) {
	m := s.RootModule().Resources["anthropic_federation_rule_workspace.test"]
	return m.Primary.Attributes["federation_rule_id"] + "/" + m.Primary.Attributes["workspace_id"], nil
}

func removeAttachmentOutOfBand(t *testing.T, ruleID, workspaceID string) {
	t.Helper()
	client := anthropic.NewClient()
	_, err := client.Beta.Organization.Federation.Rules.Workspaces.Remove(
		context.Background(),
		workspaceID,
		anthropic.BetaOrganizationFederationRuleWorkspaceRemoveParams{FederationRuleID: ruleID},
	)
	if err != nil {
		t.Fatalf("out-of-band disable: %v", err)
	}
}

func attachmentConfig(suffix string) string {
	return `
resource "anthropic_workspace" "home" {
  name                = "tf-acc-fedws-home-` + suffix + `"
  tags                = { purpose = "acceptance-test" }
  deletion_protection = false
}

resource "anthropic_workspace" "extra" {
  name                = "tf-acc-fedws-extra-` + suffix + `"
  tags                = { purpose = "acceptance-test" }
  deletion_protection = false
}

resource "anthropic_service_account" "test" {
  name                = "tf-acc-fedws-svac-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_federation_issuer" "test" {
  name                = "tf-acc-fedws-issuer-` + suffix + `"
  issuer_url          = "https://tf-acc-` + suffix + `.example.com"
  deletion_protection = false
}

resource "anthropic_federation_rule" "test" {
  name                = "tf-acc-fedws-rule-` + suffix + `"
  issuer_id           = anthropic_federation_issuer.test.id
  match               = { subject_prefix = "repo:acme/deploys:ref:refs/heads/main" }
  oauth_scope         = "workspace:developer"
  workspace_id        = anthropic_workspace.home.id
  deletion_protection = false
  target = {
    service_account = { service_account_id = anthropic_service_account.test.id }
  }
}

resource "anthropic_federation_rule_workspace" "test" {
  federation_rule_id = anthropic_federation_rule.test.id
  workspace_id       = anthropic_workspace.extra.id
}
`
}
