// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_memory_store + anthropic_beta_memory. Run with:
//
//	TF_ACC=1 ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_memory/ -run TestAccMemory -v
package beta_memory_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A memory create must be clean, and a content edit rewrites the server's
// derived volatile fields (content_sha256, memory_version_id) without an
// inconsistency. Creating a memory also bumps the parent store's updated_at;
// that server-side move must not read as a perpetual diff on the store.
func TestAccMemory_contentEdit(t *testing.T) {
	suffix := acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + memoryConfig(suffix, "first version of the note"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("anthropic_beta_memory.test", "id"),
					resource.TestCheckResourceAttr("anthropic_beta_memory.test", "content", "first version of the note"),
					resource.TestCheckResourceAttrSet("anthropic_beta_memory.test", "content_sha256"),
					resource.TestCheckResourceAttrSet("anthropic_beta_memory.test", "memory_version_id"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + memoryConfig(suffix, "first version of the note"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Editing content is an in-place update; derived fields move.
				Config: tacc.ProviderConfig(t) + memoryConfig(suffix, "second version, edited"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_memory.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("anthropic_beta_memory.test", "content", "second version, edited"),
			},
			{
				// Import round-trips: importing by id yields state equivalent to
				// what the config would create (write-only/derived fields aside).
				ResourceName: "anthropic_beta_memory.test",
				// Child of a parent resource: import needs "<parent_id>/<id>".
				ImportStateIdFunc: func(st *terraform.State) (string, error) {
					rs := st.RootModule().Resources["anthropic_beta_memory.test"]
					return rs.Primary.Attributes["memory_store_id"] + "/" + rs.Primary.ID, nil
				},
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"memory_store_id"},
			},
		},
	})
}

func memoryConfig(suffix, content string) string {
	return `
resource "anthropic_beta_memory_store" "test" {
  name                = "tf-acc-store-` + suffix + `"
  deletion_protection = false
}

resource "anthropic_beta_memory" "test" {
  memory_store_id = anthropic_beta_memory_store.test.id
  path            = "/acc/notes-` + suffix + `.md"
  content         = "` + content + `"
}
`
}
