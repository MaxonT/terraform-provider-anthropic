// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package effective_spend_limit_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/effective_spend_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestEffectiveSpendLimitsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*effective_spend_limit.EffectiveSpendLimitsDataSourceModel)(nil)
	schema := effective_spend_limit.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
