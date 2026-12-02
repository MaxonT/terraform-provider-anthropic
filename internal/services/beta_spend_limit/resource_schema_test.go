// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_spend_limit_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_spend_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaSpendLimitModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_spend_limit.BetaSpendLimitModel)(nil)
	schema := beta_spend_limit.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
