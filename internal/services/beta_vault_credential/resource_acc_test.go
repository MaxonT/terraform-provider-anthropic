// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_vault + anthropic_beta_vault_credential. Run with:
//
//	TF_ACC=1 ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_vault_credential/ -run TestAccVaultCredential -v
package beta_vault_credential_test

import (
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// The bearer token is write-only: it is sent on create, never stored in state,
// and sent again only when token_wo_version changes. Changing the token alone
// is invisible to Terraform (there is nothing to compare it with); bumping the
// version, or renaming, is a clean in-place update. Guards the union arm
// preservation on decode and the create-vs-update body handling for the auth
// choice object.
func TestAccVaultCredential_bearerLifecycle(t *testing.T) {
	suffix := acctest.RandString(8)
	const url = "https://example-server.modelcontextprotocol.io/sse"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "first-token", 1, "tf-acc-cred", url),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("anthropic_beta_vault_credential.test", "id"),
					resource.TestCheckResourceAttr("anthropic_beta_vault_credential.test", "display_name", "tf-acc-cred"),
					resource.TestCheckResourceAttr("anthropic_beta_vault_credential.test", "auth.static_bearer.token_wo_version", "1"),
					resource.TestCheckNoResourceAttr("anthropic_beta_vault_credential.test", "auth.static_bearer.token_wo"),
				),
			},
			{
				// Re-applying identical config: no drift.
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "first-token", 1, "tf-acc-cred", url),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A new token with the same version: Terraform cannot see it.
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "unseen-token", 1, "tf-acc-cred", url),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Bumping the version sends the token; renaming rides along.
				// Both are in-place updates.
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "rotated-token", 2, "tf-acc-cred-renamed", url),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_vault_credential.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_vault_credential.test", "auth.static_bearer.token_wo_version", "2"),
					resource.TestCheckNoResourceAttr("anthropic_beta_vault_credential.test", "auth.static_bearer.token_wo"),
				),
			},
			{
				// mcp_server_url is create-only: changing it must replace.
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "rotated-token", 2, "tf-acc-cred-renamed", "https://other-server.example.com/sse"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_vault_credential.test", plancheck.ResourceActionReplace),
					},
				},
			},
			{
				// Import round-trips everything the API returns. The token is
				// not in state either way; its version is configuration only.
				ResourceName:            "anthropic_beta_vault_credential.test",
				ImportStateIdFunc:       importID("anthropic_beta_vault_credential.test"),
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auth.static_bearer.token_wo_version", "vault_id"},
			},
		},
	})
}

// Removing one metadata key, or the whole metadata argument, from config must
// delete the keys on the API. The update endpoint keeps every key a request
// leaves out, so the provider has to send each one as null. The token version
// never changes here, so the updates carry no secret. State straight after an
// update cannot show that the keys went: it holds the planned values, not the
// response. So each update is followed by a step that plans the same config
// again: its refresh reads the credential back from the API, where a key the
// server kept would be a change to plan, and the same checks then run on what
// was read.
func TestAccVaultCredential_clearMetadata(t *testing.T) {
	suffix := acctest.RandString(8)
	const addr = "anthropic_beta_vault_credential.test"

	twoKeys := credConfigWithOptionals(suffix, `
  metadata     = { a = "1", b = "2" }`)
	oneKey := credConfigWithOptionals(suffix, `
  metadata     = { a = "1" }`)
	bare := credConfigWithOptionals(suffix, "")

	oneKeyLeft := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "metadata.%", "1"),
		resource.TestCheckResourceAttr(addr, "metadata.a", "1"),
		resource.TestCheckNoResourceAttr(addr, "metadata.b"),
	)
	cleared := resource.TestCheckNoResourceAttr(addr, "metadata.%")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + twoKeys,
				Check:  resource.TestCheckResourceAttr(addr, "metadata.%", "2"),
			},
			{
				// Drop one key: it alone goes, its sibling stays.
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
				// Drop the metadata argument.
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

// The API stores MCP URLs canonicalized (trailing slash dropped, host
// lower-cased); a config written the way the docs write it — with the slash —
// must still converge, and must never plan the replacement a real
// mcp_server_url change would.
func TestAccVaultCredential_urlNormalization(t *testing.T) {
	suffix := acctest.RandString(8)
	const written = "https://Example-Server.modelcontextprotocol.io/sse/"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "token", 1, "tf-acc-cred", written),
				// State keeps the user's spelling; the canonical read-back is
				// absorbed by semantic equality, not written over the config.
				Check: resource.TestCheckResourceAttr("anthropic_beta_vault_credential.test", "auth.static_bearer.mcp_server_url", written),
			},
			{
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "token", 1, "tf-acc-cred", written),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Rewriting the config in canonical form is not a change either.
				Config: tacc.ProviderConfig(t) + credConfig(suffix, "token", 1, "tf-acc-cred", "https://example-server.modelcontextprotocol.io/sse"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// The API refuses an update that adds or removes an OAuth credential's refresh
// block, so either change must plan a replacement. Rotating the refresh token
// inside the block is still an in-place update, including right after an import.
func TestAccVaultCredential_refreshPresence(t *testing.T) {
	suffix := acctest.RandString(8)
	const addr = "anthropic_beta_vault_credential.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + oauthConfig(suffix, 0),
				Check:  resource.TestCheckNoResourceAttr(addr, "auth.mcp_oauth.refresh.client_id"),
			},
			{
				Config: tacc.ProviderConfig(t) + oauthConfig(suffix, 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionReplace)},
				},
				Check: resource.TestCheckResourceAttr(addr, "auth.mcp_oauth.refresh.client_id", "tf-acc-client"),
			},
			{
				// Import reads the refresh block back, token_endpoint_auth
				// included: an import that left it empty would make the next
				// plan replace the credential.
				ResourceName:      addr,
				ImportStateIdFunc: importID(addr),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"auth.mcp_oauth.access_token_wo_version",
					"auth.mcp_oauth.refresh.refresh_token_wo_version",
					"vault_id",
				},
			},
			{
				Config: tacc.ProviderConfig(t) + oauthConfig(suffix, 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "auth.mcp_oauth.refresh.refresh_token_wo_version", "2"),
					resource.TestCheckNoResourceAttr(addr, "auth.mcp_oauth.access_token_wo"),
					resource.TestCheckNoResourceAttr(addr, "auth.mcp_oauth.refresh.refresh_token_wo"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + oauthConfig(suffix, 0),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionReplace)},
				},
				Check: resource.TestCheckNoResourceAttr(addr, "auth.mcp_oauth.refresh.client_id"),
			},
		},
	})
}

func TestAccVaultCredential_clientSecretBasic(t *testing.T) {
	testClientSecretRotation(t, "client_secret_basic")
}

func TestAccVaultCredential_clientSecretPost(t *testing.T) {
	testClientSecretRotation(t, "client_secret_post")
}

// The client secret is write-only inside a union arm of the refresh block.
// Bumping its version must send it in place. The API returns only the arm's
// type, so the arm has to survive the read-back for the next plan to stay empty.
func testClientSecretRotation(t *testing.T, arm string) {
	suffix := acctest.RandString(8)
	const addr = "anthropic_beta_vault_credential.test"
	secretAttr := "auth.mcp_oauth.refresh.token_endpoint_auth." + arm + ".client_secret_wo"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + oauthClientSecretConfig(suffix, arm, "tok-CLIENT-424242", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(addr, "id"),
					resource.TestCheckResourceAttr(addr, secretAttr+"_version", "1"),
					resource.TestCheckNoResourceAttr(addr, secretAttr),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + oauthClientSecretConfig(suffix, arm, "tok-CLIENT-424242", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A new secret with the same version: Terraform cannot see it.
				Config: tacc.ProviderConfig(t) + oauthClientSecretConfig(suffix, arm, "tok-UNSEEN-424242", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + oauthClientSecretConfig(suffix, arm, "tok-ROTATED-424242", 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, secretAttr+"_version", "2"),
					resource.TestCheckNoResourceAttr(addr, secretAttr),
				),
			},
			{
				// Import reads the arm back from the API's type alone.
				ResourceName:      addr,
				ImportStateIdFunc: importID(addr),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"auth.mcp_oauth.access_token_wo_version",
					"auth.mcp_oauth.refresh.refresh_token_wo_version",
					secretAttr + "_version",
					"vault_id",
				},
			},
		},
	})
}

// The secret value is write-only, and bumping its version must send it in place.
// secret_name cannot change, so a rotation must leave it out of the request and
// must not replace the credential.
func TestAccVaultCredential_environmentVariableLifecycle(t *testing.T) {
	suffix := acctest.RandString(8)
	const addr = "anthropic_beta_vault_credential.test"
	const secretAttr = "auth.environment_variable.secret_value_wo"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + envVarConfig(suffix, "tok-ENVVAR-424242", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(addr, "id"),
					resource.TestCheckResourceAttr(addr, "auth.environment_variable.secret_name", "TF_ACC_SECRET"),
					resource.TestCheckResourceAttr(addr, "auth.environment_variable.networking.limited.allowed_hosts.0", "api.example.com"),
					resource.TestCheckResourceAttr(addr, "auth.environment_variable.injection_location.header", "true"),
					resource.TestCheckResourceAttr(addr, "auth.environment_variable.injection_location.body", "true"),
					resource.TestCheckResourceAttr(addr, secretAttr+"_version", "1"),
					resource.TestCheckNoResourceAttr(addr, secretAttr),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + envVarConfig(suffix, "tok-ENVVAR-424242", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A new secret with the same version: Terraform cannot see it.
				Config: tacc.ProviderConfig(t) + envVarConfig(suffix, "tok-UNSEEN-424242", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + envVarConfig(suffix, "tok-ROTATED-424242", 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, secretAttr+"_version", "2"),
					resource.TestCheckNoResourceAttr(addr, secretAttr),
				),
			},
			{
				ResourceName:            addr,
				ImportStateIdFunc:       importID(addr),
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{secretAttr + "_version", "vault_id"},
			},
		},
	})
}

// importID is the "<parent_id>/<id>" import needs for a child of a parent
// resource.
func importID(addr string) resource.ImportStateIdFunc {
	return func(st *terraform.State) (string, error) {
		rs := st.RootModule().Resources[addr]
		return rs.Primary.Attributes["vault_id"] + "/" + rs.Primary.ID, nil
	}
}

// credConfigWithOptionals is a static bearer credential with the given
// optional arguments.
func credConfigWithOptionals(suffix, optionals string) string {
	return `
resource "anthropic_beta_vault" "test" {
  display_name        = "tf-acc-vault-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_beta_vault_credential" "test" {
  vault_id     = anthropic_beta_vault.test.id
  display_name = "tf-acc-cred"` + optionals + `
  auth = {
    static_bearer = {
      token_wo         = "tok-BEARER-424242"
      token_wo_version = 1
      mcp_server_url   = "https://example-server.modelcontextprotocol.io/sse"
    }
  }
}
`
}

// oauthConfig is an MCP OAuth credential; refreshVersion 0 leaves out the
// refresh block, and any other value sets it with that
// refresh_token_wo_version.
func oauthConfig(suffix string, refreshVersion int) string {
	return oauthConfigWithEndpointAuth(suffix, refreshVersion, `{ none = {} }`)
}

// oauthClientSecretConfig is an MCP OAuth credential whose token endpoint
// authenticates with the given client secret arm.
func oauthClientSecretConfig(suffix, arm, secret string, secretVersion int) string {
	return oauthConfigWithEndpointAuth(suffix, 1, `{
          `+arm+` = {
            client_secret_wo         = "`+secret+`"
            client_secret_wo_version = `+strconv.Itoa(secretVersion)+`
          }
        }`)
}

func oauthConfigWithEndpointAuth(suffix string, refreshVersion int, endpointAuth string) string {
	refresh := ""
	if refreshVersion > 0 {
		refresh = `
      refresh = {
        client_id                = "tf-acc-client"
        refresh_token_wo         = "tok-REFRESH-424242"
        refresh_token_wo_version = ` + strconv.Itoa(refreshVersion) + `
        token_endpoint           = "https://auth.example.com/token"
        token_endpoint_auth      = ` + endpointAuth + `
      }`
	}
	return `
resource "anthropic_beta_vault" "test" {
  display_name        = "tf-acc-vault-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_beta_vault_credential" "test" {
  vault_id     = anthropic_beta_vault.test.id
  display_name = "tf-acc-oauth"
  auth = {
    mcp_oauth = {
      access_token_wo         = "tok-ACCESS-424242"
      access_token_wo_version = 1
      mcp_server_url          = "https://example-server.modelcontextprotocol.io/sse"` + refresh + `
    }
  }
}
`
}

// envVarConfig is an environment variable credential. It leaves out
// injection_location, so the API's default comes back in state.
func envVarConfig(suffix, secret string, secretVersion int) string {
	return `
resource "anthropic_beta_vault" "test" {
  display_name        = "tf-acc-vault-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_beta_vault_credential" "test" {
  vault_id     = anthropic_beta_vault.test.id
  display_name = "tf-acc-env"
  auth = {
    environment_variable = {
      secret_name             = "TF_ACC_SECRET"
      secret_value_wo         = "` + secret + `"
      secret_value_wo_version = ` + strconv.Itoa(secretVersion) + `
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

func credConfig(suffix, token string, tokenVersion int, displayName, url string) string {
	return `
resource "anthropic_beta_vault" "test" {
  display_name        = "tf-acc-vault-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_beta_vault_credential" "test" {
  vault_id     = anthropic_beta_vault.test.id
  display_name = "` + displayName + `"
  auth = {
    static_bearer = {
      token_wo         = "` + token + `"
      token_wo_version = ` + strconv.Itoa(tokenVersion) + `
      mcp_server_url   = "` + url + `"
    }
  }
}
`
}
