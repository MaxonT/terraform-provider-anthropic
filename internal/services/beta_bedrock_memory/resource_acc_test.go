// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_bedrock_memory. Run with AWS credentials and:
//
//	TF_ACC=1 TF_ACC_PROVIDER_SETTINGS=<the body of a provider block on bedrock> go test ./internal/services/beta_bedrock_memory/ -run TestAccBedrock -v
package beta_bedrock_memory_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// Create, an edit and a move in place, both data sources, an import, and a
// delete that leaves the store standing.
func TestAccBedrockMemory_basic(t *testing.T) {
	client := tacc.BedrockClient(t)
	const (
		addr      = "anthropic_beta_bedrock_memory.test"
		storeAddr = "anthropic_beta_bedrock_memory_store.test"
	)
	store := tacc.ProviderConfig(t) + `
resource "anthropic_beta_bedrock_memory_store" "test" {
  name                = "tf-acc-store-` + acctest.RandString(8) + `"
  deletion_protection = false
}
`
	config := func(path, content string) string {
		return store + fmt.Sprintf(`
resource "anthropic_beta_bedrock_memory" "test" {
  memory_store_id = anthropic_beta_bedrock_memory_store.test.id
  path            = %q
  content         = %q
}

data "anthropic_beta_bedrock_memory" "test" {
  memory_store_id = anthropic_beta_bedrock_memory_store.test.id
  memory_id       = anthropic_beta_bedrock_memory.test.id
  depends_on      = [anthropic_beta_bedrock_memory.test]
}

data "anthropic_beta_bedrock_memories" "all" {
  memory_store_id = anthropic_beta_bedrock_memory_store.test.id
  depends_on      = [anthropic_beta_bedrock_memory.test]
}
`, path, content)
	}
	first := config("/acc/notes.md", "first version of the note")
	second := config("/acc/moved.md", "second version, edited")
	plansNothing := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	var memoryID string

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: first,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrWith(addr, "id", func(v string) error { memoryID = v; return nil }),
					resource.TestCheckResourceAttrSet(addr, "content_sha256"),
					resource.TestCheckResourceAttrSet(addr, "memory_version_id"),
				),
			},
			{Config: first, ConfigPlanChecks: plansNothing},
			{
				Config: second,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(addr, "id", &memoryID),
					resource.TestCheckResourceAttr("data."+addr, "path", "/acc/moved.md"),
					resource.TestCheckResourceAttr("data."+addr, "content", "second version, edited"),
					resource.TestCheckResourceAttr("data.anthropic_beta_bedrock_memories.all", "items.#", "1"),
				),
			},
			{Config: second, ConfigPlanChecks: plansNothing},
			{
				ResourceName: addr,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					memory := state.RootModule().Resources[addr].Primary
					return memory.Attributes["memory_store_id"] + "/" + memory.ID, nil
				},
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: store,
				Check: func(state *terraform.State) error {
					_, err := client.Beta.Bedrock.MemoryStores.Memories.Get(context.Background(), memoryID, anthropic.BetaBedrockMemoryStoreMemoryGetParams{
						MemoryStoreID: state.RootModule().Resources[storeAddr].Primary.ID,
					})
					var apiErr *anthropic.Error
					if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
						return nil
					}
					return fmt.Errorf("reading %s after its delete: want a 404, got %v", memoryID, err)
				},
			},
		},
	})
}
