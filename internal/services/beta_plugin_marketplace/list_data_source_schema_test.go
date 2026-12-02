// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_plugin_marketplace_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_plugin_marketplace"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaPluginMarketplacesDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_plugin_marketplace.BetaPluginMarketplacesDataSourceModel)(nil)
	schema := beta_plugin_marketplace.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
