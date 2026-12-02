// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_bundle_target_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_bundle_target"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaClaudeTagBundleTargetDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_claude_tag_bundle_target.BetaClaudeTagBundleTargetDataSourceModel)(nil)
	schema := beta_claude_tag_bundle_target.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
