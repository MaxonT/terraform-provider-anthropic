// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_memory_store_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_memory_store"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaMemoryStoreDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_memory_store.BetaMemoryStoreDataSourceModel)(nil)
	schema := beta_memory_store.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
