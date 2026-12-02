// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_federation_issuer and anthropic_federation_rule.
// Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/federation_rule/ -run TestAccFederation -v
//
// Destroy archives the issuer, the rule, the service account and the
// workspaces, which is permanent.
package federation_rule_test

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

// An issuer on the default discovery JWKS and a rule for every workspace are
// created with the server's defaults (JTI check, token lifetimes) and read back
// without drift, even though the server also reports poll status and the
// rule's workspace IDs. The test then changes a description in place, finds
// both with the singular data sources, lists them with the plural ones (the
// rules list filtered to the issuer holds only this rule), and imports by ID.
func TestAccFederation_issuerAndRuleRoundTrip(t *testing.T) {
	suffix := acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + federationConfig(suffix, "Created by the acceptance tests."),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("anthropic_federation_issuer.test", "id"),
					resource.TestCheckResourceAttr("anthropic_federation_issuer.test", "check_jti", "true"),
					resource.TestCheckResourceAttr("anthropic_federation_issuer.test", "max_jwt_lifetime_seconds", "3600"),
					resource.TestCheckResourceAttrPair("anthropic_federation_rule.test", "issuer_id", "anthropic_federation_issuer.test", "id"),
					resource.TestCheckResourceAttr("anthropic_federation_rule.test", "token_lifetime_seconds", "3600"),
					resource.TestCheckResourceAttr("anthropic_federation_rule.test", "applies_to_all_workspaces", "true"),
					resource.TestCheckResourceAttrPair("data.anthropic_federation_rule.by_id", "name", "anthropic_federation_rule.test", "name"),
					resource.TestCheckResourceAttrSet("data.anthropic_federation_issuers.all", "items.0.id"),
					resource.TestCheckResourceAttr("data.anthropic_federation_rules.of_issuer", "items.#", "1"),
					resource.TestCheckResourceAttrPair("data.anthropic_federation_rules.of_issuer", "items.0.id", "anthropic_federation_rule.test", "id"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + federationConfig(suffix, "Created by the acceptance tests."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + federationConfig(suffix, "Updated by the acceptance tests."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_federation_rule.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("anthropic_federation_issuer.test", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ResourceName:      "anthropic_federation_issuer.test",
				ImportState:       true,
				ImportStateVerify: true,
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
			{
				ResourceName:      "anthropic_federation_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
				// Only reads return the service account's display name; the
				// create and update responses this state came from leave it out.
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"target.service_account.service_account_name", "deletion_protection"},
			},
		},
	})
}

// A federation rule is protected unless its configuration says otherwise:
// destroying it fails without archiving it, and so does a change of issuer.
// Turning protection off on its own updates the rule in place, after which the
// harness can destroy it.
func TestAccFederationRule_deletionProtection(t *testing.T) {
	suffix := acctest.RandString(8)
	refused := regexp.MustCompile(`Federation rule is protected from deletion`)
	config := func(issuerID, protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_service_account" "test" {
  name                = "tf-acc-rule-protected-svac-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_federation_issuer" "test" {
  name                = "tf-acc-rule-protected-issuer-` + suffix + `"
  issuer_url          = "https://tf-acc-rule-protected-` + suffix + `.example.com"
  deletion_protection = false
}

resource "anthropic_federation_rule" "test" {
  name                      = "tf-acc-rule-protected-` + suffix + `"
  issuer_id                 = ` + issuerID + `
  match                     = { subject_prefix = "repo:acme/deploys:ref:refs/heads/main" }
  oauth_scope               = "workspace:developer"
  applies_to_all_workspaces = true
  target = {
    service_account = { service_account_id = anthropic_service_account.test.id }
  }
  ` + protection + `
}
`
	}
	const issuer = "anthropic_federation_issuer.test.id"
	var ruleID, issuerID, serviceAccountID string
	// The harness cannot destroy a rule that is still protected, or anything in
	// the same configuration, so a step that fails before protection is turned
	// off would leave them behind. The API archives an issuer only after its rules.
	t.Cleanup(func() {
		if ruleID != "" {
			client := anthropic.NewClient()
			_, _ = client.Organization.Federation.Rules.Archive(context.Background(), ruleID)
			_, _ = client.Organization.Federation.Issuers.Archive(context.Background(), issuerID)
			_, _ = client.Organization.ServiceAccounts.Archive(context.Background(), serviceAccountID)
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(issuer, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_federation_rule.test", "deletion_protection", "true"),
					func(st *terraform.State) error {
						resources := st.RootModule().Resources
						ruleID = resources["anthropic_federation_rule.test"].Primary.ID
						issuerID = resources["anthropic_federation_issuer.test"].Primary.ID
						serviceAccountID = resources["anthropic_service_account.test"].Primary.ID
						return nil
					},
				),
			},
			{
				Config:      config(issuer, ""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				// Refused at plan, so the API never sees this id.
				Config:      config(`"fdis_other"`, ""),
				ExpectError: refused,
			},
			{
				Config: config(issuer, "deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_federation_rule.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_federation_rule.test", "deletion_protection", "false"),
					resource.TestCheckResourceAttrPtr("anthropic_federation_rule.test", "id", &ruleID),
				),
			},
		},
	})
}

// A rule pointed at another workspace outside Terraform plans the workspace its
// configuration names back. The apply enables it again and leaves the other
// workspace, which may be there for a reason Terraform cannot see.
func TestAccFederationRule_workspaceChangedOutsideTerraform(t *testing.T) {
	config := tacc.ProviderConfig(t) + workspacesConfig(acctest.RandString(8), "rule", false)
	var ruleID, secondID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrWith("anthropic_federation_rule.test", "id", keep(&ruleID)),
					resource.TestCheckResourceAttrWith("anthropic_workspace.second", "id", keep(&secondID)),
				),
			},
			{
				PreConfig: func() {
					client := anthropic.NewClient()
					_, err := client.Organization.Federation.Rules.Update(context.Background(), ruleID,
						anthropic.OrganizationFederationRuleUpdateParams{WorkspaceID: anthropic.String(secondID)})
					if err != nil {
						t.Fatalf("out-of-band update: %v", err)
					}
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_federation_rule.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: enabledForBoth,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// A rule that an attachment enables for a second workspace can still be
// updated. Disabled outside Terraform for the workspace its own configuration
// names, it plans that workspace back, and the apply leaves the attachment alone.
func TestAccFederationRule_workspaceBesideAnAttachment(t *testing.T) {
	suffix := acctest.RandString(8)
	renamed := tacc.ProviderConfig(t) + workspacesConfig(suffix, "renamed", true)
	var ruleID, homeID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + workspacesConfig(suffix, "rule", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrWith("anthropic_federation_rule.test", "id", keep(&ruleID)),
					resource.TestCheckResourceAttrWith("anthropic_workspace.home", "id", keep(&homeID)),
				),
			},
			{
				Config: renamed,
				Check:  enabledForBoth,
			},
			{
				PreConfig: func() {
					client := anthropic.NewClient()
					_, err := client.Organization.Federation.Rules.Workspaces.Remove(context.Background(), homeID,
						anthropic.OrganizationFederationRuleWorkspaceRemoveParams{FederationRuleID: ruleID})
					if err != nil {
						t.Fatalf("out-of-band disable: %v", err)
					}
				},
				Config: renamed,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_federation_rule.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("anthropic_federation_rule_workspace.second", plancheck.ResourceActionNoop),
					},
				},
				Check: enabledForBoth,
			},
			{
				Config: renamed,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

var enabledForBoth = resource.ComposeAggregateTestCheckFunc(
	resource.TestCheckResourceAttr("anthropic_federation_rule.test", "workspace_ids.#", "2"),
	resource.TestCheckTypeSetElemAttrPair("anthropic_federation_rule.test", "workspace_ids.*", "anthropic_workspace.home", "id"),
	resource.TestCheckTypeSetElemAttrPair("anthropic_federation_rule.test", "workspace_ids.*", "anthropic_workspace.second", "id"),
)

// keep stores an attribute's value for a later step.
func keep(to *string) resource.CheckResourceAttrWithFunc {
	return func(v string) error {
		*to = v
		return nil
	}
}

// workspacesConfig is a rule for the workspace "home" beside a second
// workspace, which an attachment enables it for when attached is set.
func workspacesConfig(suffix, name string, attached bool) string {
	config := `
resource "anthropic_service_account" "test" {
  name                = "tf-acc-rule-ws-svac-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_federation_issuer" "test" {
  name                = "tf-acc-rule-ws-issuer-` + suffix + `"
  issuer_url          = "https://tf-acc-rule-ws-` + suffix + `.example.com"
  deletion_protection = false
}

resource "anthropic_federation_rule" "test" {
  name                = "tf-acc-rule-ws-` + name + `-` + suffix + `"
  issuer_id           = anthropic_federation_issuer.test.id
  match               = { subject_prefix = "repo:acme/deploys:ref:refs/heads/main" }
  oauth_scope         = "workspace:developer"
  workspace_id        = anthropic_workspace.home.id
  deletion_protection = false
  target = {
    service_account = { service_account_id = anthropic_service_account.test.id }
  }
}
`
	for _, workspace := range []string{"home", "second"} {
		config += `
resource "anthropic_workspace" "` + workspace + `" {
  name                = "tf-acc-rule-ws-` + workspace + `-` + suffix + `"
  tags                = { purpose = "acceptance-test" }
  deletion_protection = false
}
`
	}
	if attached {
		config += `
resource "anthropic_federation_rule_workspace" "second" {
  federation_rule_id = anthropic_federation_rule.test.id
  workspace_id       = anthropic_workspace.second.id
}
`
	}
	return config
}

func federationConfig(suffix, description string) string {
	return `
resource "anthropic_service_account" "test" {
  name                = "tf-acc-fed-svac-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_federation_issuer" "test" {
  name                = "tf-acc-issuer-` + suffix + `"
  issuer_url          = "https://tf-acc-` + suffix + `.example.com"
  deletion_protection = false
}

resource "anthropic_federation_rule" "test" {
  name                      = "tf-acc-rule-` + suffix + `"
  description               = "` + description + `"
  issuer_id                 = anthropic_federation_issuer.test.id
  match                     = { subject_prefix = "repo:acme/deploys:ref:refs/heads/main" }
  oauth_scope               = "workspace:developer"
  applies_to_all_workspaces = true
  deletion_protection       = false
  target = {
    service_account = { service_account_id = anthropic_service_account.test.id }
  }
}

data "anthropic_federation_rule" "by_id" {
  federation_rule_id = anthropic_federation_rule.test.id
}

data "anthropic_federation_issuers" "all" {
  depends_on = [anthropic_federation_issuer.test]
}

data "anthropic_federation_rules" "of_issuer" {
  issuer_id  = anthropic_federation_issuer.test.id
  depends_on = [anthropic_federation_rule.test]
}
`
}
