// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_effective_spend_limit_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_effective_spend_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaEffectiveSpendLimitsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_effective_spend_limit.BetaEffectiveSpendLimitsDataSourceModel)(nil)
	schema := beta_effective_spend_limit.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
