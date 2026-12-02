// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_bedrock_agent. Run with AWS credentials and:
//
//	TF_ACC=1 TF_ACC_PROVIDER_SETTINGS=<the body of a provider block on bedrock> TF_ACC_BEDROCK_ROLE_ARN=<role ARN> go test ./internal/services/beta_bedrock_agent/ -run TestAccBedrock -v
//
// TF_ACC_BEDROCK_MODEL names another inference profile, for a region outside
// the US. Each test creates real agents and archives them at the end, which
// cannot be undone. None starts a session, so no model or gateway is called.
package beta_bedrock_agent_test

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const (
	addr = "anthropic_beta_bedrock_agent.test"

	customTool = `
  tools = [{
    custom = {
      name         = "get_weather"
      description  = "Look up the weather for a city."
      input_schema = jsonencode({ type = "object", properties = { city = { type = "string" } } })
    }
  }]`
)

var (
	// Amazon Bedrock takes an inference profile ID, not a Claude model name.
	model = cmp.Or(os.Getenv("TF_ACC_BEDROCK_MODEL"), "us.anthropic.claude-sonnet-5-5")

	plansNothing  = resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	plansAnUpdate = resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)}}

	// An import starts deletion_protection at its default, whatever the
	// configuration says.
	imports = resource.TestStep{
		ResourceName:            addr,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"deletion_protection"},
	}
)

// suite is what each test starts from. Building it skips the test unless the
// run is set up for Amazon Bedrock.
type suite struct {
	client   *anthropic.Client
	provider string
	role     string
	name     string
}

func newSuite(t *testing.T) suite {
	t.Helper()
	return suite{
		client:   tacc.BedrockClient(t),
		role:     tacc.BedrockRoleARN(t),
		provider: tacc.ProviderConfig(t),
		name:     "tf-acc-" + acctest.RandString(8),
	}
}

// agent is one resource block with the given further arguments.
func (s suite) agent(label, arguments string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_bedrock_agent" %[1]q {
  name               = "%[2]s-%[1]s"
  model              = { id = %[3]q }
  execution_identity = { aws_role = { role_arn = %[4]q } }
%[5]s
}
`, label, s.name, model, s.role, arguments)
}

// config is the agent under test, with deletion protection off so that the
// harness can destroy it.
func (s suite) config(arguments string) string {
	return s.provider + s.agent("test", "  deletion_protection = false"+arguments)
}

// run runs the steps, then checks that the destroy archived every agent.
func (s suite) run(t *testing.T, steps ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps:                    steps,
		CheckDestroy: func(state *terraform.State) error {
			for name, r := range state.RootModule().Resources {
				if r.Type != "anthropic_beta_bedrock_agent" {
					continue
				}
				agent, err := s.client.Beta.Bedrock.Agents.Get(context.Background(), r.Primary.ID, anthropic.BetaBedrockAgentGetParams{})
				if err != nil {
					return err
				}
				if agent.ArchivedAt.IsZero() {
					return fmt.Errorf("%s (%s) is not archived", name, r.Primary.ID)
				}
			}
			return nil
		},
	})
}

// Create, an unchanged apply, an update in place that makes a new version, both
// data sources, and an import.
func TestAccBedrockAgent_basic(t *testing.T) {
	s := newSuite(t)
	const dataSources = `
data "anthropic_beta_bedrock_agent" "test" {
  agent_id   = anthropic_beta_bedrock_agent.test.id
  depends_on = [anthropic_beta_bedrock_agent.test]
}

data "anthropic_beta_bedrock_agents" "all" {
  depends_on = [anthropic_beta_bedrock_agent.test]
}
`
	described := s.config(`
  description = "Summarizes incident reports."`) + dataSources

	s.run(t,
		resource.TestStep{
			Config: s.config(""),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "model.id", model),
				resource.TestCheckResourceAttr(addr, "execution_identity.aws_role.role_arn", s.role),
				resource.TestCheckResourceAttr(addr, "version", "1"),
				resource.TestCheckResourceAttrSet(addr, "resource_arn"),
			),
		},
		resource.TestStep{Config: s.config(""), ConfigPlanChecks: plansNothing},
		resource.TestStep{
			Config:           described,
			ConfigPlanChecks: plansAnUpdate,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "version", "2"),
				resource.TestCheckResourceAttrPair("data."+addr, "description", addr, "description"),
				resource.TestCheckTypeSetElemNestedAttrs("data.anthropic_beta_bedrock_agents.all", "items.*", map[string]string{"name": s.name + "-test"}),
			),
		},
		resource.TestStep{Config: described, ConfigPlanChecks: plansNothing},
		imports,
	)
}

// The kinds of tool, skill and MCP server that only Amazon Bedrock has must
// settle and import. Switching to another kind of tool and dropping the rest
// must clear them on the API, which keeps whatever an update leaves out.
func TestAccBedrockAgent_toolsSkillsAndMCPServers(t *testing.T) {
	s := newSuite(t)
	// No such gateway exists: saving an agent does not call it.
	account := strings.Split(s.role, ":")[4]
	full := s.config(`
  mcp_servers = [{
    aws_agentcore_gateway = {
      name        = "tickets"
      gateway_arn = "arn:aws:bedrock-agentcore:us-east-2:` + account + `:gateway/tickets-a1b2c3d4e5"
    }
  }]
  skills = [{ sandbox_path = { path = "/workspace/skills" } }]
  tools = [
    { agent_toolset_20260401 = { configs = [{ bash = { permission_policy = "always_ask" } }] } },
    { mcp_toolset = { mcp_server_name = "tickets" } },
    { memory_toolset_20261030 = { configs = [{ name = "memory_delete", enabled = false }] } },
  ]`)
	cleared := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "tools.#", "1"),
		resource.TestCheckResourceAttr(addr, "tools.0.custom.name", "get_weather"),
		resource.TestCheckNoResourceAttr(addr, "mcp_servers.#"),
		resource.TestCheckNoResourceAttr(addr, "skills.#"),
	)

	s.run(t,
		resource.TestStep{
			Config: full,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "mcp_servers.0.aws_agentcore_gateway.name", "tickets"),
				resource.TestCheckResourceAttr(addr, "skills.0.sandbox_path.path", "/workspace/skills"),
				resource.TestCheckResourceAttr(addr, "tools.2.memory_toolset_20261030.configs.0.enabled", "false"),
			),
		},
		resource.TestStep{Config: full, ConfigPlanChecks: plansNothing},
		imports,
		resource.TestStep{Config: s.config(customTool), ConfigPlanChecks: plansAnUpdate, Check: cleared},
		resource.TestStep{Config: s.config(customTool), ConfigPlanChecks: plansNothing, Check: cleared},
	)
}

// Removing a metadata key, the metadata argument or an optional string must
// clear it on the API. State right after an update holds the planned values, so
// each update is followed by a plan whose refresh reads the agent back.
func TestAccBedrockAgent_clearMetadataAndScalars(t *testing.T) {
	s := newSuite(t)
	const scalars = `
  description = "Summarizes incident reports."
  system      = "You are a careful summarizer."`
	twoKeys := s.config(scalars + `
  metadata = { a = "1", b = "2" }`)
	oneKey := s.config(scalars + `
  metadata = { a = "1" }`)
	bare := s.config("")

	oneKeyLeft := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "metadata.%", "1"),
		resource.TestCheckResourceAttr(addr, "metadata.a", "1"),
	)
	cleared := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckNoResourceAttr(addr, "metadata.%"),
		resource.TestCheckNoResourceAttr(addr, "description"),
		resource.TestCheckNoResourceAttr(addr, "system"),
	)

	s.run(t,
		resource.TestStep{Config: twoKeys, Check: resource.TestCheckResourceAttr(addr, "metadata.%", "2")},
		resource.TestStep{Config: oneKey, ConfigPlanChecks: plansAnUpdate, Check: oneKeyLeft},
		resource.TestStep{Config: oneKey, ConfigPlanChecks: plansNothing, Check: oneKeyLeft},
		resource.TestStep{Config: bare, ConfigPlanChecks: plansAnUpdate, Check: cleared},
		resource.TestStep{Config: bare, ConfigPlanChecks: plansNothing, Check: cleared},
	)
}

// The API returns an empty list for a list that is empty and for one that is
// unset, and an import reads both as unset. So a configuration that writes
// `mcp_servers = []` plans one update after an import, which changes nothing.
func TestAccBedrockAgent_importWithEmptyLists(t *testing.T) {
	s := newSuite(t)
	unset := s.config("")
	empty := s.config(`
  mcp_servers = []
  skills      = []
  tools       = []`)
	unchanged := resource.TestCheckResourceAttr(addr, "version", "1")

	s.run(t,
		resource.TestStep{Config: empty},
		resource.TestStep{
			ResourceName: addr,
			ImportState:  true,
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				for _, list := range []string{"mcp_servers.#", "skills.#", "tools.#"} {
					if count, set := states[0].Attributes[list]; set {
						return fmt.Errorf("%s = %s after an import, want it unset", list, count)
					}
				}
				return nil
			},
		},
		// The state an import leaves, then the plan that follows it.
		resource.TestStep{Config: unset, Check: unchanged},
		resource.TestStep{Config: empty, ConfigPlanChecks: plansAnUpdate, Check: unchanged},
		resource.TestStep{Config: empty, ConfigPlanChecks: plansNothing, Check: unchanged},
	)
}

// The API rewrites a coordinator's agents (`self` becomes a reference to the
// agent's own version). The plan must still settle, and dropping the argument
// must clear it.
func TestAccBedrockAgent_multiagent(t *testing.T) {
	s := newSuite(t)
	worker := s.agent("worker", "  deletion_protection = false")
	coordinator := s.config(`
  multiagent = {
    coordinator = {
      agents = [
        { agent = { id = anthropic_beta_bedrock_agent.worker.id, version = anthropic_beta_bedrock_agent.worker.version } },
        { self = {} },
      ]
    }
  }`) + worker
	alone := s.config("") + worker

	s.run(t,
		resource.TestStep{
			Config: coordinator,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "multiagent.coordinator.agents.#", "2"),
				resource.TestCheckResourceAttrPair(addr, "multiagent.coordinator.agents.0.agent.id", "anthropic_beta_bedrock_agent.worker", "id"),
			),
		},
		resource.TestStep{Config: coordinator, ConfigPlanChecks: plansNothing},
		resource.TestStep{
			Config:           alone,
			ConfigPlanChecks: plansAnUpdate,
			Check:            resource.TestCheckNoResourceAttr(addr, "multiagent.coordinator.agents.#"),
		},
		resource.TestStep{Config: alone, ConfigPlanChecks: plansNothing},
	)
}

// An agent is protected unless its configuration says otherwise: a plan to
// destroy it fails, and so does one that replaces it for another role. Turning
// protection on or off writes nothing to the agent, so it makes no new version.
func TestAccBedrockAgent_deletionProtection(t *testing.T) {
	s := newSuite(t)
	protected := s.provider + s.agent("test", "")
	otherRole := s
	otherRole.role += "-other"

	var agentID, updatedAt string
	// The harness cannot destroy a protected agent, so a step that fails while
	// protection is on would leave it behind.
	t.Cleanup(func() {
		if agentID != "" {
			_, _ = s.client.Beta.Bedrock.Agents.Archive(context.Background(), agentID, anthropic.BetaBedrockAgentArchiveParams{})
		}
	})
	unprotected := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "deletion_protection", "false"),
		resource.TestCheckResourceAttr(addr, "version", "1"),
		resource.TestCheckResourceAttrPtr(addr, "id", &agentID),
		resource.TestCheckResourceAttrPtr(addr, "updated_at", &updatedAt),
	)

	s.run(t,
		resource.TestStep{
			Config: s.config(""),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrWith(addr, "id", func(v string) error { agentID = v; return nil }),
				resource.TestCheckResourceAttrWith(addr, "updated_at", func(v string) error { updatedAt = v; return nil }),
			),
		},
		resource.TestStep{
			Config:           protected,
			ConfigPlanChecks: plansAnUpdate,
			Check:            resource.TestCheckResourceAttr(addr, "deletion_protection", "true"),
		},
		resource.TestStep{
			Config:      protected,
			Destroy:     true,
			ExpectError: regexp.MustCompile(`Agent is protected from deletion[\s\S]+This\s+plan\s+destroys\s+the\s+agent`),
		},
		resource.TestStep{
			Config:      s.provider + otherRole.agent("test", ""),
			ExpectError: regexp.MustCompile(`Agent is protected from deletion[\s\S]+execution_identity`),
		},
		resource.TestStep{Config: protected, ConfigPlanChecks: plansNothing},
		resource.TestStep{Config: s.config(""), ConfigPlanChecks: plansAnUpdate, Check: unprotected},
		resource.TestStep{Config: s.config(""), ConfigPlanChecks: plansNothing, Check: unprotected},
	)
}
