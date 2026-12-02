// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_tunnel"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaTunnelsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_tunnel.BetaTunnelsDataSourceModel)(nil)
	schema := beta_tunnel.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
