// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_memory_store. Run with:
//
//	TF_ACC=1 ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_memory_store/ -run TestAccMemoryStore -v
package beta_memory_store_test

import (
	"context"
	"os"
	"regexp"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// Removing one metadata key, the whole metadata argument, or the description
// from config must clear it on the API. The update endpoint keeps whatever a
// request leaves out, so the provider has to send each null itself. State
// straight after an update cannot show that it did: it holds the planned
// values, not the response. So each update is followed by a step that plans
// the same config again: its refresh reads the store back from the API, where
// anything the server kept would be a change to plan, and the same checks then
// run on what was read.
func TestAccMemoryStore_clearMetadataAndDescription(t *testing.T) {
	suffix := acctest.RandString(8)
	const addr = "anthropic_beta_memory_store.test"

	twoKeys := memoryStoreConfig(suffix, `
  description         = "Notes for one end user."
  metadata            = { a = "1", b = "2" }`)
	oneKey := memoryStoreConfig(suffix, `
  description         = "Notes for one end user."
  metadata            = { a = "1" }`)
	bare := memoryStoreConfig(suffix, "")

	oneKeyLeft := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "metadata.%", "1"),
		resource.TestCheckResourceAttr(addr, "metadata.a", "1"),
		resource.TestCheckNoResourceAttr(addr, "metadata.b"),
		resource.TestCheckResourceAttr(addr, "description", "Notes for one end user."),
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

// memoryStoreConfig is a memory store with the given optional arguments. It
// turns deletion protection off, so that the harness can destroy the store
// afterwards.
func memoryStoreConfig(suffix, optionals string) string {
	return `
resource "anthropic_beta_memory_store" "test" {
  name                = "tf-acc-store-` + suffix + `"
  deletion_protection = false` + optionals + `
}
`
}

// A memory store is protected unless its configuration says otherwise: a plan
// to destroy it fails and the store stays. Turning protection off on its own
// updates the store in place and writes nothing to it, after which the harness
// can destroy it.
func TestAccMemoryStore_deletionProtection(t *testing.T) {
	name := "tf-acc-store-protected-" + acctest.RandString(8)
	const addr = "anthropic_beta_memory_store.test"
	// A refusal at apply has the same summary, so the pattern also matches how
	// the refusal of a plan begins.
	refused := regexp.MustCompile(`Memory store is protected from deletion[\s\S]+This\s+plan\s+destroys\s+the\s+memory\s+store`)
	config := func(protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_beta_memory_store" "test" {
  name = "` + name + `"
  ` + protection + `
}
`
	}
	var storeID, updatedAt string
	// The harness cannot destroy a store that is still protected, so a step
	// that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if storeID != "" {
			client := anthropic.NewClient()
			_, _ = client.Beta.MemoryStores.Delete(context.Background(), storeID, anthropic.BetaMemoryStoreDeleteParams{})
		}
	})

	// Protection is off, and the store is otherwise as it was.
	unprotected := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "deletion_protection", "false"),
		resource.TestCheckResourceAttrPtr(addr, "id", &storeID),
		resource.TestCheckResourceAttrPtr(addr, "updated_at", &updatedAt),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The cleanup above has only the ANTHROPIC_* variables to go by.
			if os.Getenv("TF_ACC_PROVIDER_SETTINGS") != "" {
				t.Skip("this test needs TF_ACC_PROVIDER_SETTINGS unset: after a failed step it removes the protected store with the " +
					"credentials in the ANTHROPIC_* variables, which may not reach a store created under those settings")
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
						storeID = v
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
				// The plan starts by reading the store from the API, and would
				// create a store that is gone.
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(addr, "id", &storeID),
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
