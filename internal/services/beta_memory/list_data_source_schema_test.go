// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_memory_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_memory"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaMemoriesDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_memory.BetaMemoriesDataSourceModel)(nil)
	schema := beta_memory.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
