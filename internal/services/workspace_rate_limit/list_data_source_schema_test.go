// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_rate_limit_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace_rate_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestWorkspaceRateLimitsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*workspace_rate_limit.WorkspaceRateLimitsDataSourceModel)(nil)
	schema := workspace_rate_limit.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
