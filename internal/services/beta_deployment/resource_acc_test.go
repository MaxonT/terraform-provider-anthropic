// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_deployment. Run with:
//
//	TF_ACC=1 ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_deployment/ -run TestAccDeployment -v
package beta_deployment_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A scheduled deployment with a repository mount and a memory store must
// create, read back without drift, and take in-place updates:
//   - the mount's token is write-only: never in state, sent again on every
//     update (the resources list is replaced whole), rotated with its version;
//   - the schedule's next run times are server-owned: a cron change must not
//     fail as an inconsistent result, and removing the schedule clears it;
//   - initial_events is typed, four unions deep. It reads back as written: the
//     document's context and the outcome's max_iterations are left out and must
//     stay absent, or the no-op plan would show them.
func TestAccDeployment_scheduledLifecycle(t *testing.T) {
	name := "tf-acc-depl-" + acctest.RandString(8)
	const res = "anthropic_beta_deployment.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + deploymentConfig(name, "0 9 * * 1-5", "first-token", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(res, "id"),
					resource.TestCheckResourceAttr(res, "status", "active"),
					resource.TestCheckResourceAttr(res, "agent.agent.version", "1"),
					resource.TestCheckResourceAttr(res, "schedule.cron.timezone", "America/Los_Angeles"),
					resource.TestCheckResourceAttr(res, "initial_events.0.user_message.content.1.document.title", "Orders export"),
					resource.TestCheckResourceAttr(res, "initial_events.1.user_define_outcome.rubric.text.content", "Covers revenue, refunds and the top products."),
					resource.TestCheckNoResourceAttr(res, "initial_events.1.user_define_outcome.max_iterations"),
					resource.TestCheckResourceAttrSet(res, "schedule.cron.upcoming_runs_at.0"),
					resource.TestCheckResourceAttr(res, "resources.0.github_repository.authorization_token_wo_version", "1"),
					resource.TestCheckNoResourceAttr(res, "resources.0.github_repository.authorization_token_wo"),
				),
			},
			{
				// Re-applying identical config: no drift.
				Config: tacc.ProviderConfig(t) + deploymentConfig(name, "0 9 * * 1-5", "first-token", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A new token with the same version: Terraform cannot see it.
				Config: tacc.ProviderConfig(t) + deploymentConfig(name, "0 9 * * 1-5", "unseen-token", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A cron change is an in-place update. The whole resources list
				// is sent, token included, and the next run times move.
				Config: tacc.ProviderConfig(t) + deploymentConfig(name, "30 6 * * *", "unseen-token", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(res, "schedule.cron.expression", "30 6 * * *"),
			},
			{
				// Bumping the version sends the token again.
				Config: tacc.ProviderConfig(t) + deploymentConfig(name, "30 6 * * *", "rotated-token", 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// Removing the schedule clears it: the deployment is manual-only.
				Config: tacc.ProviderConfig(t) + deploymentConfig(name, "", "rotated-token", 2),
				Check:  resource.TestCheckNoResourceAttr(res, "schedule.cron.expression"),
			},
			{
				Config: tacc.ProviderConfig(t) + deploymentConfig(name, "", "rotated-token", 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The version is provider-only: an import cannot know it.
				ResourceName:            res,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resources.0.github_repository.authorization_token_wo_version"},
			},
		},
	})
}

// deploymentConfig is the lifecycle test's configuration. cron is the schedule's
// expression; "" gives a deployment with no schedule. What the deployment uses
// has deletion protection off, so that the harness can destroy it afterwards.
func deploymentConfig(name, cron, token string, tokenVersion int) string {
	schedule := "null"
	if cron != "" {
		schedule = fmt.Sprintf(`{ cron = { expression = %q, timezone = "America/Los_Angeles" } }`, cron)
	}
	return fmt.Sprintf(`
resource "anthropic_beta_environment" "test" {
  name                = %[1]q
  deletion_protection = false
}

resource "anthropic_beta_agent" "test" {
  name                = %[1]q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
}

resource "anthropic_beta_memory_store" "test" {
  name                = %[1]q
  deletion_protection = false
}

resource "anthropic_beta_deployment" "test" {
  name           = %[1]q
  agent          = { agent = { id = anthropic_beta_agent.test.id } }
  environment_id = anthropic_beta_environment.test.id

  initial_events = [
    {
      user_message = {
        content = [
          { text = { text = "Summarize yesterday's orders." } },
          {
            document = {
              title  = "Orders export"
              source = { text = { data = "order,total\n1234,20.00", media_type = "text/plain" } }
            }
          },
        ]
      }
    },
    {
      user_define_outcome = {
        description = "A one-page summary"
        rubric      = { text = { content = "Covers revenue, refunds and the top products." } }
      }
    },
  ]

  resources = [
    {
      github_repository = {
        url                            = "https://github.com/anthropics/anthropic-sdk-go"
        authorization_token_wo         = %[2]q
        authorization_token_wo_version = %[3]d
      }
    },
    {
      memory_store = {
        memory_store_id = anthropic_beta_memory_store.test.id
        access          = "read_only"
      }
    },
  ]

  schedule = %[4]s
}
`, name, token, tokenVersion, schedule)
}

// Repointing a deployment at another agent, with no version, must resolve that
// agent's own latest version. The previous agent's version is not carried
// over: agent A is at version 2 and agent B has only version 1.
func TestAccDeployment_repointAgent(t *testing.T) {
	name := "tf-acc-depl-" + acctest.RandString(8)
	const res = "anthropic_beta_deployment.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + repointConfig(name, "one", "{ agent = { id = anthropic_beta_agent.a.id, version = anthropic_beta_agent.a.version } }"),
				Check:  resource.TestCheckResourceAttr(res, "agent.agent.version", "1"),
			},
			{
				// A new version of agent A, followed by the deployment.
				Config: tacc.ProviderConfig(t) + repointConfig(name, "two", "{ agent = { id = anthropic_beta_agent.a.id, version = anthropic_beta_agent.a.version } }"),
				Check:  resource.TestCheckResourceAttr(res, "agent.agent.version", "2"),
			},
			{
				Config: tacc.ProviderConfig(t) + repointConfig(name, "two", "{ agent = { id = anthropic_beta_agent.b.id } }"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(res, "agent.agent.id", "anthropic_beta_agent.b", "id"),
					resource.TestCheckResourceAttr(res, "agent.agent.version", "1"),
				),
			},
		},
	})
}

func repointConfig(name, description, agent string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_environment" "test" {
  name                = %[1]q
  deletion_protection = false
}

resource "anthropic_beta_agent" "a" {
  name                = "%[1]s-a"
  description         = %[2]q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
}

resource "anthropic_beta_agent" "b" {
  name                = "%[1]s-b"
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
}

resource "anthropic_beta_deployment" "test" {
  name           = %[1]q
  agent          = %[3]s
  environment_id = anthropic_beta_environment.test.id
  initial_events = [
    { user_message = { content = [{ text = { text = "Hello." } }] } },
  ]
}
`, name, description, agent)
}
