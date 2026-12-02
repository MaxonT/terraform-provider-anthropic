// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_channel_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_channel"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaClaudeTagSlackChannelModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_claude_tag_slack_channel.BetaClaudeTagSlackChannelModel)(nil)
	schema := beta_claude_tag_slack_channel.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
