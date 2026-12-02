// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_agent_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaAgentsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_agent.BetaAgentsDataSourceModel)(nil)
	schema := beta_agent.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
