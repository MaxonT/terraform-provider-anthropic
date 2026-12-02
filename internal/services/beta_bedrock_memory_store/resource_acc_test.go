// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_bedrock_memory_store. Run with AWS credentials and:
//
//	TF_ACC=1 TF_ACC_PROVIDER_SETTINGS=<the body of a provider block on bedrock> go test ./internal/services/beta_bedrock_memory_store/ -run TestAccBedrock -v
package beta_bedrock_memory_store_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const addr = "anthropic_beta_bedrock_memory_store.test"

var (
	plansNothing  = resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	plansAnUpdate = resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)}}
)

func storeConfig(t *testing.T, name, arguments string) string {
	return tacc.ProviderConfig(t) + `
resource "anthropic_beta_bedrock_memory_store" "test" {
  name = "` + name + `"
` + arguments + `
}
`
}

// run runs the steps, then checks that the destroy deleted the store.
func run(t *testing.T, client *anthropic.Client, steps ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps:                    steps,
		CheckDestroy: func(state *terraform.State) error {
			store, created := state.RootModule().Resources[addr]
			if !created {
				return nil
			}
			_, err := client.Beta.Bedrock.MemoryStores.Get(context.Background(), store.Primary.ID, anthropic.BetaBedrockMemoryStoreGetParams{})
			var apiErr *anthropic.Error
			if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
				return nil
			}
			return fmt.Errorf("reading %s after the destroy: want a 404, got %v", store.Primary.ID, err)
		},
	})
}

// Create, an import, both data sources, and updates in place. Removing a
// metadata key, the metadata argument or the description must clear it on the
// API. State right after an update holds the planned values, so each update is
// followed by a plan whose refresh reads the store back.
func TestAccBedrockMemoryStore_basic(t *testing.T) {
	client := tacc.BedrockClient(t)
	name := "tf-acc-store-" + acctest.RandString(8)
	const dataSources = `
data "anthropic_beta_bedrock_memory_store" "test" {
  memory_store_id = anthropic_beta_bedrock_memory_store.test.id
}

data "anthropic_beta_bedrock_memory_stores" "all" {
  depends_on = [anthropic_beta_bedrock_memory_store.test]
}
`
	twoKeys := storeConfig(t, name, `
  deletion_protection = false
  backend             = { managed = {} }
  description         = "Notes for one end user."
  metadata            = { a = "1", b = "2" }`) + dataSources
	oneKey := storeConfig(t, name+"-renamed", `
  deletion_protection = false
  description         = "Notes for one end user."
  metadata            = { a = "1" }`)
	bare := storeConfig(t, name+"-renamed", `
  deletion_protection = false`)

	oneKeyLeft := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "name", name+"-renamed"),
		resource.TestCheckResourceAttr(addr, "metadata.%", "1"),
		resource.TestCheckResourceAttr(addr, "metadata.a", "1"),
	)
	cleared := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckNoResourceAttr(addr, "metadata.%"),
		resource.TestCheckNoResourceAttr(addr, "description"),
	)

	run(t, client,
		resource.TestStep{
			Config: twoKeys,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "metadata.%", "2"),
				resource.TestCheckResourceAttrSet(addr, "resource_arn"),
				resource.TestCheckResourceAttrPair("data."+addr, "description", addr, "description"),
				resource.TestCheckTypeSetElemNestedAttrs("data.anthropic_beta_bedrock_memory_stores.all", "items.*", map[string]string{"name": name}),
			),
		},
		resource.TestStep{
			ResourceName:      addr,
			ImportState:       true,
			ImportStateVerify: true,
			// An import starts this at its default, whatever the configuration says.
			ImportStateVerifyIgnore: []string{"deletion_protection"},
		},
		// Dropping `backend` keeps the stored one: it must not replace the store.
		resource.TestStep{Config: oneKey, ConfigPlanChecks: plansAnUpdate, Check: oneKeyLeft},
		resource.TestStep{Config: oneKey, ConfigPlanChecks: plansNothing, Check: oneKeyLeft},
		resource.TestStep{Config: bare, ConfigPlanChecks: plansAnUpdate, Check: cleared},
		resource.TestStep{Config: bare, ConfigPlanChecks: plansNothing, Check: cleared},
	)
}

// A memory store is protected unless its configuration says otherwise: a plan
// to destroy it fails. Turning protection on or off writes nothing to the store.
func TestAccBedrockMemoryStore_deletionProtection(t *testing.T) {
	client := tacc.BedrockClient(t)
	name := "tf-acc-store-protected-" + acctest.RandString(8)
	protected := storeConfig(t, name, "")
	open := storeConfig(t, name, "  deletion_protection = false")

	var storeID, updatedAt string
	// The harness cannot destroy a protected store, so a step that fails while
	// protection is on would leave it behind.
	t.Cleanup(func() {
		if storeID != "" {
			_, _ = client.Beta.Bedrock.MemoryStores.Delete(context.Background(), storeID, anthropic.BetaBedrockMemoryStoreDeleteParams{})
		}
	})
	unprotected := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "deletion_protection", "false"),
		resource.TestCheckResourceAttrPtr(addr, "id", &storeID),
		resource.TestCheckResourceAttrPtr(addr, "updated_at", &updatedAt),
	)

	run(t, client,
		resource.TestStep{
			Config: open,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrWith(addr, "id", func(v string) error { storeID = v; return nil }),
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
			ExpectError: regexp.MustCompile(`Memory store is protected from deletion[\s\S]+This\s+plan\s+destroys\s+the\s+memory\s+store`),
		},
		resource.TestStep{Config: protected, ConfigPlanChecks: plansNothing},
		resource.TestStep{Config: open, ConfigPlanChecks: plansAnUpdate, Check: unprotected},
		resource.TestStep{Config: open, ConfigPlanChecks: plansNothing, Check: unprotected},
	)
}
