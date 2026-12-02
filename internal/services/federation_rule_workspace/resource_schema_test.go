// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule_workspace_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_rule_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestFederationRuleWorkspaceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*federation_rule_workspace.FederationRuleWorkspaceModel)(nil)
	schema := federation_rule_workspace.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
