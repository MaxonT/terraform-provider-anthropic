// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_vault and its data source. Run with:
//
//	TF_ACC=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_vault/ -run TestAcc -v
//
// The last four skip unless TF_ACC_PROVIDER_SETTINGS is the body of a provider
// block on a platform. TestAccVault_deletionProtection skips if it is set.
package beta_vault_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const (
	vaultAddr     = "anthropic_beta_vault.test"
	vaultDataAddr = "data.anthropic_beta_vault.test"
)

// A destroy check must tolerate a briefly stale read instead of flaking, so a
// vault that still reads back is polled for this long before the check fails.
const (
	destroyPollInterval = 200 * time.Millisecond
	destroyPollTimeout  = 5 * time.Second
)

// Renaming a vault and changing its metadata is an in-place update, and every
// read that follows the write must return what was written: the data source
// read in the same apply, the refresh behind the next plan, and an import. A
// read that returns the earlier vault reaches users as changes nobody made.
func TestAccVault_lifecycle(t *testing.T) {
	name := "tf-acc-vault-" + acctest.RandString(8)
	renamed := name + "-renamed"

	created := tacc.ProviderConfig(t) + vaultConfig(name, `
    environment = "acceptance"
    owner       = "terraform"
`)
	// One value changes, one key goes and one arrives, so a read of the
	// earlier vault differs from this configuration in every way metadata can.
	updated := tacc.ProviderConfig(t) + vaultConfig(renamed, `
    environment = "acceptance-updated"
    team        = "sdk"
`)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		CheckDestroy:             checkVaultDestroyed(t),
		Steps: []resource.TestStep{
			{
				Config: created,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(vaultAddr, "id"),
					resource.TestCheckResourceAttr(vaultAddr, "display_name", name),
					resource.TestCheckResourceAttr(vaultAddr, "metadata.%", "2"),
					resource.TestCheckResourceAttr(vaultAddr, "metadata.environment", "acceptance"),
					resource.TestCheckResourceAttr(vaultAddr, "metadata.owner", "terraform"),
					resource.TestCheckResourceAttrSet(vaultAddr, "created_at"),
					resource.TestCheckResourceAttrSet(vaultAddr, "updated_at"),
					resource.TestCheckNoResourceAttr(vaultAddr, "archived_at"),
					resource.TestCheckResourceAttrPair(vaultDataAddr, "id", vaultAddr, "id"),
					resource.TestCheckResourceAttr(vaultDataAddr, "display_name", name),
				),
			},
			{
				// The harness plans again after the apply, with a refresh, and
				// fails the step if that plan is not empty. The data source is
				// read sooner still, inside the apply, so it is the tighter of
				// the two guards against a read that lags the update.
				Config: updated,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(vaultAddr, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(vaultAddr, "display_name", renamed),
					resource.TestCheckResourceAttr(vaultAddr, "metadata.%", "2"),
					resource.TestCheckResourceAttr(vaultAddr, "metadata.environment", "acceptance-updated"),
					resource.TestCheckResourceAttr(vaultAddr, "metadata.team", "sdk"),
					resource.TestCheckNoResourceAttr(vaultAddr, "metadata.owner"),
					resource.TestCheckResourceAttr(vaultDataAddr, "display_name", renamed),
					resource.TestCheckResourceAttr(vaultDataAddr, "metadata.%", "2"),
					resource.TestCheckResourceAttr(vaultDataAddr, "metadata.environment", "acceptance-updated"),
					resource.TestCheckResourceAttr(vaultDataAddr, "metadata.team", "sdk"),
				),
			},
			{
				// The plan a user runs after their apply: the refreshed vault
				// must match the configuration that was just applied.
				Config: updated,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The API returns every attribute of a vault, so the import must
				// equal what the update recorded. deletion_protection is the
				// provider's own setting, which an import starts at its default
				// whatever the configuration says.
				ResourceName:            vaultAddr,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
		},
	})
}

// vaultConfig is a vault and a data source that reads it by id. metadata is
// the body of the vault's metadata map. Deletion protection is off, so that
// the harness can destroy the vault afterwards.
//
// Terraform reads a data source that refers to a resource with pending changes
// only once they are applied, so in an update step this read follows the write
// within the same apply.
func vaultConfig(displayName, metadata string) string {
	return `
resource "anthropic_beta_vault" "test" {
  display_name        = "` + displayName + `"
  deletion_protection = false
  metadata = {` + metadata + `  }
}

data "anthropic_beta_vault" "test" {
  vault_id = anthropic_beta_vault.test.id
}
`
}

// checkVaultDestroyed requires every vault the configuration managed to read
// as not found. Only a successful read is polled, since that is what a stale
// read looks like. Any other error fails the check at once, with the client's
// own retries off: it does not say whether the vault is gone, and trying again
// would hide it.
func checkVaultDestroyed(t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ctx := context.Background()
		client := anthropic.NewClient(option.WithMaxRetries(0))
		for name, rs := range s.RootModule().Resources {
			// Data sources share the type, and destroy does not delete what
			// they read.
			if rs.Type != "anthropic_beta_vault" || strings.HasPrefix(name, "data.") {
				continue
			}
			id := rs.Primary.ID
			start := time.Now()
			readBack := false
			for {
				_, err := client.Beta.Vaults.Get(ctx, id, anthropic.BetaVaultGetParams{})
				var apiErr *anthropic.Error
				if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
					break
				}
				if err != nil {
					return fmt.Errorf("reading vault %s after destroy: %w", id, err)
				}
				if time.Since(start) >= destroyPollTimeout {
					return fmt.Errorf("vault %s still exists %s after destroy", id, destroyPollTimeout)
				}
				readBack = true
				time.Sleep(destroyPollInterval)
			}
			// Tolerated, but worth seeing: a lag here is one users can meet.
			if readBack {
				t.Logf("vault %s was still readable for up to %s after destroy", id, time.Since(start).Round(time.Millisecond))
			}
		}
		return nil
	}
}

// Removing one metadata key, or the whole metadata argument, from config must
// delete the keys on the API. The update endpoint keeps every key a request
// leaves out, so the provider has to send each one as null. State straight
// after an update cannot show that it did: it holds the planned values, not
// the response. So each update is followed by a step that plans the same
// config again: its refresh reads the vault back from the API, where a key the
// server kept would be a change to plan, and the same checks then run on what
// was read.
func TestAccVault_clearMetadata(t *testing.T) {
	suffix := acctest.RandString(8)
	const addr = "anthropic_beta_vault.test"

	twoKeys := vaultConfigWithOptionals(suffix, `
  metadata            = { a = "1", b = "2" }`)
	oneKey := vaultConfigWithOptionals(suffix, `
  metadata            = { a = "1" }`)
	bare := vaultConfigWithOptionals(suffix, "")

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

// vaultConfigWithOptionals is a vault with the given optional arguments. It
// turns deletion protection off, so that the harness can destroy the vault
// afterwards.
func vaultConfigWithOptionals(suffix, optionals string) string {
	return `
resource "anthropic_beta_vault" "test" {
  display_name        = "tf-acc-vault-` + suffix + `"
  deletion_protection = false` + optionals + `
}
`
}

// A vault is protected unless its configuration says otherwise: a plan to
// destroy it fails and the vault stays. Turning protection off on its own
// updates the vault in place and writes nothing to it, after which the harness
// can destroy it.
func TestAccVault_deletionProtection(t *testing.T) {
	name := "tf-acc-vault-protected-" + acctest.RandString(8)
	// A refusal at apply has the same summary, so the pattern also matches how
	// the refusal of a plan begins.
	refused := regexp.MustCompile(`Vault is protected from deletion[\s\S]+This\s+plan\s+destroys\s+the\s+vault`)
	config := func(protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_beta_vault" "test" {
  display_name = "` + name + `"
  ` + protection + `
}
`
	}
	var vaultID, updatedAt string
	// The harness cannot destroy a vault that is still protected, so a step
	// that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if vaultID != "" {
			client := anthropic.NewClient()
			_, _ = client.Beta.Vaults.Delete(context.Background(), vaultID, anthropic.BetaVaultDeleteParams{})
		}
	})

	// Protection is off, and the vault is otherwise as it was.
	unprotected := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(vaultAddr, "deletion_protection", "false"),
		resource.TestCheckResourceAttrPtr(vaultAddr, "id", &vaultID),
		resource.TestCheckResourceAttrPtr(vaultAddr, "updated_at", &updatedAt),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The cleanup above has only the ANTHROPIC_* variables to go by.
			if os.Getenv("TF_ACC_PROVIDER_SETTINGS") != "" {
				t.Skip("this test needs TF_ACC_PROVIDER_SETTINGS unset: after a failed step it removes the protected vault with the " +
					"credentials in the ANTHROPIC_* variables, which may not reach a vault created under those settings")
			}
			tacc.PreCheck(t)
		},
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		CheckDestroy:             checkVaultDestroyed(t),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(vaultAddr, "deletion_protection", "true"),
					resource.TestCheckResourceAttrWith(vaultAddr, "id", func(v string) error {
						vaultID = v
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
				// The plan starts by reading the vault from the API, and would
				// create a vault that is gone.
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(vaultAddr, "id", &vaultID),
					resource.TestCheckResourceAttrWith(vaultAddr, "updated_at", func(v string) error {
						updatedAt = v
						return nil
					}),
				),
			},
			{
				Config: config("deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(vaultAddr, plancheck.ResourceActionUpdate),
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

// The data source has no page size to set and the API returns 20 vaults to a
// page, so 21 vaults are the fewest that need a second page.
func TestAccVaults_dataSourcePaging(t *testing.T) {
	name := "tf-acc-vault-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
resource "anthropic_beta_vault" "test" {
  count               = 21
  display_name        = "` + name + `-${count.index}"
  deletion_protection = false
}

data "anthropic_beta_vaults" "all" {
  depends_on = [anthropic_beta_vault.test]
}

output "missing" {
  value = join(",", setsubtract(anthropic_beta_vault.test[*].id, data.anthropic_beta_vaults.all.items[*].id))
}
`,
				Check: resource.TestCheckOutput("missing", ""),
			},
		},
	})
}

// A block that names an account the credentials do not belong to, or a
// workspace that does not exist, stops the run before the vault is created.
func TestAccProvider_wrongTargetIsRefused(t *testing.T) {
	tacc.PlatformPreCheck(t, "aws", "google_cloud")

	// Each check reports every failure under one summary, so the patterns also
	// match the detail that only a wrong target gets. A gateway can refuse the
	// made-up workspace as malformed (400) or as unknown (404).
	for setting, tc := range map[string]struct {
		wrong   string
		refusal string
	}{
		"aws_account_id": {wrong: "000000000000", refusal: `AWS account check failed[\s\S]+credentials\s+belong\s+to\s+account`},
		"workspace_id":   {wrong: "wrkspc_01TfAccNoSuchWorkspace", refusal: `Workspace check failed[\s\S]+":\s+(400\s+Bad\s+Request|404\s+Not\s+Found)`},
	} {
		t.Run(setting, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { tacc.PreCheck(t) },
				ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      tacc.ProviderConfigWith(t, setting, tc.wrong) + vaultConfigWithOptionals(acctest.RandString(8), ""),
						ExpectError: regexp.MustCompile(tc.refusal),
					},
				},
			})
		})
	}
}

// Pointing the provider block of a platform's vault at the Anthropic API is an
// error, sends nothing and leaves the state as it was.
func TestAccVault_platformSwitchIsRefused(t *testing.T) {
	vault := vaultConfigWithOptionals(acctest.RandString(8), "")
	// "unchecked" configures the block without a request, so the key is never used.
	switched := `
provider "anthropic" {
  organization_id = "unchecked"
  api_key         = "never-sent"
}
` + vault
	sent := countRequests(t)
	var sentBeforeSwitch int64

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PlatformPreCheck(t, "aws", "google_cloud") },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + vault,
			},
			{
				PreConfig: func() {
					sentBeforeSwitch = sent.Load()
					if sentBeforeSwitch == 0 {
						t.Fatal("no request was counted while the vault was created, so the count cannot show that the switch sends none")
					}
				},
				Config:      switched,
				ExpectError: regexp.MustCompile(`Resource belongs to another endpoint`),
			},
			{
				// The harness destroys with the last step's configuration.
				PreConfig: func() {
					if n := sent.Load() - sentBeforeSwitch; n != 0 {
						t.Errorf("requests sent by the switched block: %d; want 0", n)
					}
				},
				Config: tacc.ProviderConfig(t) + vault,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// countRequests counts what the provider sends for the rest of the test: the
// harness runs it in this process, where it builds each client on
// http.DefaultTransport.
func countRequests(t *testing.T) *atomic.Int64 {
	t.Helper()
	var sent atomic.Int64
	transport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		sent.Add(1)
		return transport.RoundTrip(r)
	})
	t.Cleanup(func() { http.DefaultTransport = transport })
	return &sent
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A vault stays where it was created: a block that names another region,
// project, location or workspace is an error and leaves the state as it was.
// Configure probes the new target first, and what a gateway answers for one it
// does not serve decides whether that probe or the vault's own record refuses.
func TestAccVault_targetChangeIsRefused(t *testing.T) {
	tacc.PlatformPreCheck(t, "aws", "google_cloud")

	for setting, tc := range map[string]struct {
		changed string
		orElse  string // for a block already set to changed
		refusal string
	}{
		"aws_region":            {changed: "us-west-2", orElse: "us-east-1", refusal: `Resource belongs to another location|Workspace check failed`},
		"google_cloud_project":  {changed: "tf-acc-no-such-project", refusal: `Resource belongs to another location|Workspace check failed`},
		"google_cloud_location": {changed: "us-east5", orElse: "global", refusal: `Resource belongs to another location|Workspace check failed`},
		"workspace_id":          {changed: "wrkspc_01TfAccNoSuchWorkspace", refusal: `Resource belongs to another workspace|Workspace check failed`},
	} {
		t.Run(setting, func(t *testing.T) {
			vault := vaultConfigWithOptionals(acctest.RandString(8), "")
			changed := tacc.ProviderConfigWith(t, setting, tc.changed)
			if changed == tacc.ProviderConfig(t) {
				changed = tacc.ProviderConfigWith(t, setting, tc.orElse)
			}

			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { tacc.PreCheck(t) },
				ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: tacc.ProviderConfig(t) + vault,
					},
					{
						Config:      changed + vault,
						ExpectError: regexp.MustCompile(tc.refusal),
					},
					{
						// The harness destroys with the last step's configuration.
						Config: tacc.ProviderConfig(t) + vault,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
						},
					},
				},
			})
		})
	}
}

// One configuration manages a vault on a platform and a vault on the Anthropic
// API. The first-party block takes its credentials from the ANTHROPIC_*
// variables, which the platform's block must ignore, and its organization from
// TF_ACC_ORGANIZATION_ID.
func TestAccVault_firstPartyAndPlatformBlocks(t *testing.T) {
	name := "tf-acc-vault-" + acctest.RandString(8)
	// Not an alias: the harness serves every alias of a provider from one
	// server, which keeps only the last block configured. Terraform starts a
	// provider for each alias, as the harness does for a second name.
	config := tacc.ProviderConfig(t) + `
provider "anthropicfirstparty" {
  organization_id = "` + tacc.OrganizationID() + `"
}

resource "anthropic_beta_vault" "platform" {
  display_name        = "` + name + `-platform"
  deletion_protection = false
}

resource "anthropic_beta_vault" "first_party" {
  provider            = anthropicfirstparty
  display_name        = "` + name + `-first-party"
  deletion_protection = false
}
`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tacc.PlatformPreCheck(t, "aws", "google_cloud")
			if tacc.OrganizationID() == "" {
				t.Skip("this test needs TF_ACC_ORGANIZATION_ID set to the scratch organization's UUID, and credentials for it in the ANTHROPIC_* variables")
			}
		},
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"anthropic":           tacc.ProtoV6ProviderFactories["anthropic"],
			"anthropicfirstparty": tacc.ProtoV6ProviderFactories["anthropic"],
		},
		Steps: []resource.TestStep{
			{
				Config: config,
				Check:  checkOnlyOnAnthropicAPI("anthropic_beta_vault.first_party", "anthropic_beta_vault.platform"),
			},
		},
	})
}

// checkOnlyOnAnthropicAPI reads both vaults with the ANTHROPIC_* credentials:
// the Anthropic API must have the first and not the second.
func checkOnlyOnAnthropicAPI(present, absent string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ctx := context.Background()
		client := anthropic.NewClient(option.WithMaxRetries(0))
		resources := s.RootModule().Resources

		if _, err := client.Beta.Vaults.Get(ctx, resources[present].Primary.ID, anthropic.BetaVaultGetParams{}); err != nil {
			return fmt.Errorf("reading %s on the Anthropic API: %w", present, err)
		}
		_, err := client.Beta.Vaults.Get(ctx, resources[absent].Primary.ID, anthropic.BetaVaultGetParams{})
		var apiErr *anthropic.Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
			return fmt.Errorf("reading %s on the Anthropic API: got %v; want 404 Not Found", absent, err)
		}
		return nil
	}
}
