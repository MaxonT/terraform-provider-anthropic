// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaBedrockAgentModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_bedrock_agent.BetaBedrockAgentModel)(nil)
	schema := beta_bedrock_agent.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
