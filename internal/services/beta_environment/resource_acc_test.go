// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_environment. Run with:
//
//	TF_ACC=1 ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_environment/ -run TestAccEnvironment -v
//
// Every test but TestAccEnvironment_deletionProtection creates its environment
// with deletion protection off, so that the harness can destroy it afterwards.
package beta_environment_test

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// The config union (cloud) with nested choice objects (networking) and a
// packages block where the user sets only pip must create cleanly and read
// back with no drift: guards the nested-union decoder route and the
// grounding of unset (unknown) package managers to null after apply.
func TestAccEnvironment_cloudRoundTrip(t *testing.T) {
	name := "tf-acc-env-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + envConfig(name, "Networked sandbox.", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_environment.test", "name", name),
					resource.TestCheckResourceAttrSet("anthropic_beta_environment.test", "id"),
					resource.TestCheckResourceAttr("anthropic_beta_environment.test", "config.cloud.packages.pip.#", "2"),
					resource.TestCheckResourceAttr("anthropic_beta_environment.test", "config.cloud.networking.limited.allow_mcp_servers", "true"),
				),
			},
			{
				// The refresh must not corrupt the nested union.
				Config: tacc.ProviderConfig(t) + envConfig(name, "Networked sandbox.", true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A nested flag change is an in-place update.
				Config: tacc.ProviderConfig(t) + envConfig(name, "Updated.", false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_environment.test", plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// Import round-trips: importing by id yields state equivalent to
				// what the config would create (write-only/derived fields aside).
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ResourceName:            "anthropic_beta_environment.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
		},
	})
}

// Removing one metadata key, the whole metadata argument, or the description
// from config must clear it on the API. The update endpoint keeps whatever a
// request leaves out, so the provider has to send each null itself. State
// straight after an update cannot show that it did: it holds the planned
// values, not the response. So each update is followed by a step that plans
// the same config again: its refresh reads the environment back from the API,
// where anything the server kept would be a change to plan, and the same
// checks then run on what was read.
func TestAccEnvironment_clearMetadataAndDescription(t *testing.T) {
	name := "tf-acc-env-" + acctest.RandString(8)
	const addr = "anthropic_beta_environment.test"

	twoKeys := envConfigWithOptionals(name, `
  description         = "Networked sandbox."
  metadata            = { a = "1", b = "2" }`)
	oneKey := envConfigWithOptionals(name, `
  description         = "Networked sandbox."
  metadata            = { a = "1" }`)
	bare := envConfigWithOptionals(name, "")

	oneKeyLeft := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "metadata.%", "1"),
		resource.TestCheckResourceAttr(addr, "metadata.a", "1"),
		resource.TestCheckNoResourceAttr(addr, "metadata.b"),
		resource.TestCheckResourceAttr(addr, "description", "Networked sandbox."),
	)
	cleared := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckNoResourceAttr(addr, "metadata.%"),
		resource.TestCheckNoResourceAttr(addr, "description"),
	)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + twoKeys,
				Check:  resource.TestCheckResourceAttr(addr, "metadata.%", "2"),
			},
			{
				// Drop one key: it alone goes, its sibling and the description stay.
				Config: tacc.ProviderConfig(t) + oneKey,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
					},
				},
				Check: oneKeyLeft,
			},
			{
				// Read back from the API: nothing to plan, and the same state.
				Config: tacc.ProviderConfig(t) + oneKey,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: oneKeyLeft,
			},
			{
				// Drop the metadata argument and the description.
				Config: tacc.ProviderConfig(t) + bare,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
					},
				},
				Check: cleared,
			},
			{
				Config: tacc.ProviderConfig(t) + bare,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: cleared,
			},
		},
	})
}

// The server lower-cases allowed_hosts; a mixed-case host in config must not
// read back as drift.
func TestAccEnvironment_hostCaseNormalization(t *testing.T) {
	name := "tf-acc-env-" + acctest.RandString(8)
	cfg := strings.Replace(envConfig(name, "Mixed-case host.", true), `"api.example.com"`, `"API.Example.com"`, 1)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + cfg,
				Check:  resource.TestCheckResourceAttr("anthropic_beta_environment.test", "config.cloud.networking.limited.allowed_hosts.0", "API.Example.com"),
			},
			{
				Config: tacc.ProviderConfig(t) + cfg,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// The API returns hosts in lower case, while state keeps each host as the
// configuration spells it. Changing only a host's case is still an edit, so it
// plans one in-place update and nothing after that. The edit must also apply
// when another host in the list is unknown until apply and turns out to be the
// one already stored. The flags beside the list stay unset, so the empty plans
// also show that the values the API picks for them hold.
func TestAccEnvironment_recasedHostPlansOneUpdate(t *testing.T) {
	name := "tf-acc-env-" + acctest.RandString(8)
	const addr = "anthropic_beta_environment.test"
	const limited = "config.cloud.networking.limited"
	cfg := func(hosts string) string {
		return `
resource "anthropic_beta_environment" "test" {
  name                = "` + name + `"
  deletion_protection = false

  config = {
    cloud = {
      networking = {
        limited = {
          allowed_hosts = [` + hosts + `]
        }
      }
    }
  }
}
`
	}
	lowerCase := cfg(`"api.example.com", "files.example.com"`)
	besideUnknown := cfg(`"API.Example.com", terraform_data.late.output`) + `
resource "terraform_data" "late" {
  input = "files.example.com"
}
`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + cfg(`"API.Example.com", "files.example.com"`),
				Check:  resource.TestCheckResourceAttrSet(addr, limited+".allow_mcp_servers"),
			},
			{
				// Only the first host's case changes.
				Config: tacc.ProviderConfig(t) + lowerCase,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(addr, limited+".allowed_hosts.0", "api.example.com"),
			},
			{
				Config: tacc.ProviderConfig(t) + lowerCase,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Only the first host's case changes again. terraform_data.late is
				// new in this step, so the plan does not know its output yet.
				Config: tacc.ProviderConfig(t) + besideUnknown,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(addr, tfjsonpath.New("config").AtMapKey("cloud").AtMapKey("networking").
							AtMapKey("limited").AtMapKey("allowed_hosts").AtSliceIndex(1)),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, limited+".allowed_hosts.0", "API.Example.com"),
					resource.TestCheckResourceAttr(addr, limited+".allowed_hosts.1", "files.example.com"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + besideUnknown,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// An environment is protected unless its configuration says otherwise: a plan
// to destroy it fails and the environment stays. Turning protection off on its
// own updates the environment in place and writes nothing to it, after which
// the harness can destroy it. The configuration leaves parts of `config` to the
// server's defaults, which must not count as a change.
func TestAccEnvironment_deletionProtection(t *testing.T) {
	name := "tf-acc-env-protected-" + acctest.RandString(8)
	const addr = "anthropic_beta_environment.test"
	// A refusal at apply has the same summary, so the pattern also matches how
	// the refusal of a plan begins.
	refused := regexp.MustCompile(`Environment is protected from deletion[\s\S]+This\s+plan\s+destroys\s+the\s+environment`)
	config := func(protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_beta_environment" "test" {
  name = "` + name + `"
  ` + protection + `

  config = {
    cloud = {
      networking = {
        limited = {
          allowed_hosts = ["api.example.com"]
        }
      }
    }
  }
}
`
	}
	var environmentID, updatedAt string
	// The harness cannot destroy an environment that is still protected, so a
	// step that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if environmentID != "" {
			client := anthropic.NewClient()
			_, _ = client.Beta.Environments.Delete(context.Background(), environmentID, anthropic.BetaEnvironmentDeleteParams{})
		}
	})

	// Protection is off, and the environment is otherwise as it was.
	unprotected := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "deletion_protection", "false"),
		resource.TestCheckResourceAttrPtr(addr, "id", &environmentID),
		resource.TestCheckResourceAttrPtr(addr, "updated_at", &updatedAt),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The cleanup above has only the ANTHROPIC_* variables to go by.
			if os.Getenv("TF_ACC_PROVIDER_SETTINGS") != "" {
				t.Skip("this test needs TF_ACC_PROVIDER_SETTINGS unset: after a failed step it removes the protected environment with the " +
					"credentials in the ANTHROPIC_* variables, which may not reach an environment created under those settings")
			}
			tacc.PreCheck(t)
		},
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "deletion_protection", "true"),
					resource.TestCheckResourceAttrWith(addr, "id", func(v string) error {
						environmentID = v
						return nil
					}),
				),
			},
			{
				Config:      config(""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				// The plan starts by reading the environment from the API, and
				// would create an environment that is gone.
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(addr, "id", &environmentID),
					resource.TestCheckResourceAttrWith(addr, "updated_at", func(v string) error {
						updatedAt = v
						return nil
					}),
				),
			},
			{
				Config: config("deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
					},
				},
				Check: unprotected,
			},
			{
				// Read back from the API, where a write would show.
				Config: config("deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: unprotected,
			},
		},
	})
}

// envConfigWithOptionals is envConfig's environment with the given optional
// arguments in place of its description.
func envConfigWithOptionals(name, optionals string) string {
	return `
resource "anthropic_beta_environment" "test" {
  name                = "` + name + `"
  deletion_protection = false` + optionals + `

  config = {
    cloud = {
      networking = {
        limited = {
          allow_mcp_servers      = true
          allow_package_managers = true
          allowed_hosts          = ["api.example.com"]
        }
      }
      packages = {
        pip = ["pandas", "numpy"]
      }
    }
  }
}
`
}

func envConfig(name, description string, allowMCP bool) string {
	mcp := "false"
	if allowMCP {
		mcp = "true"
	}
	return `
resource "anthropic_beta_environment" "test" {
  name                = "` + name + `"
  description         = "` + description + `"
  deletion_protection = false

  config = {
    cloud = {
      networking = {
        limited = {
          allow_mcp_servers      = ` + mcp + `
          allow_package_managers = true
          allowed_hosts          = ["api.example.com"]
        }
      }
      packages = {
        pip = ["pandas", "numpy"]
      }
    }
  }
}
`
}
