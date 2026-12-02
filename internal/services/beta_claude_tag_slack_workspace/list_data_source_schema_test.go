// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_workspace_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaClaudeTagSlackWorkspacesDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_claude_tag_slack_workspace.BetaClaudeTagSlackWorkspacesDataSourceModel)(nil)
	schema := beta_claude_tag_slack_workspace.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
