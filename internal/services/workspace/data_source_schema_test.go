// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestWorkspaceDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*workspace.WorkspaceDataSourceModel)(nil)
	schema := workspace.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
