// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for the anthropic_models data source. Read-only, and needs a
// credential that acts in a workspace (an Admin API key is rejected): run with
//
//	TF_ACC=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<workspace key> go test ./internal/services/model/ -run TestAccModels -v
package model_test

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// The list stops at max_items, every model has an id, and each filter keeps
// only its own stage. The retired list may be empty, but its check still fails
// if the filter is dropped, because the unfiltered list holds active models.
// No model is named, so the test keeps passing as models are released and
// retired.
func TestAccModels_dataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_models" "active" {
  model_lifecycle = ["active"]
  max_items       = 3
}

data "anthropic_models" "retired" {
  model_lifecycle = ["retired"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("data.anthropic_models.active", "items.#", regexp.MustCompile(`^[1-3]$`)),
					checkModels("data.anthropic_models.active", "active"),
					checkModels("data.anthropic_models.retired", "retired"),
				),
			},
		},
	})
}

// checkModels asserts that every model in a list has an id and is in the given
// lifecycle stage.
func checkModels(name, lifecycle string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("%s is not in state", name)
		}
		attrs := rs.Primary.Attributes
		count, err := strconv.Atoi(attrs["items.#"])
		if err != nil {
			return fmt.Errorf("%s: items.# = %q: %w", name, attrs["items.#"], err)
		}
		for i := range count {
			if attrs[fmt.Sprintf("items.%d.id", i)] == "" {
				return fmt.Errorf("%s: items.%d has no id", name, i)
			}
			if got := attrs[fmt.Sprintf("items.%d.model_lifecycle", i)]; got != lifecycle {
				return fmt.Errorf("%s: items.%d.model_lifecycle = %q, want %q", name, i, got, lifecycle)
			}
		}
		return nil
	}
}
