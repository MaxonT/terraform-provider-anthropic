// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory_store_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_memory_store"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaBedrockMemoryStoreDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_bedrock_memory_store.BetaBedrockMemoryStoreDataSourceModel)(nil)
	schema := beta_bedrock_memory_store.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
