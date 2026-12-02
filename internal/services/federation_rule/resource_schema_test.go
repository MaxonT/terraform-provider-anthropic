// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_rule"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestFederationRuleModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*federation_rule.FederationRuleModel)(nil)
	schema := federation_rule.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
