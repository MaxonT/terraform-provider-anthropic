// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rate_limit_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/rate_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestRateLimitsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*rate_limit.RateLimitsDataSourceModel)(nil)
	schema := rate_limit.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
