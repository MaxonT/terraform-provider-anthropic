// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_environment"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaEnvironmentsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_environment.BetaEnvironmentsDataSourceModel)(nil)
	schema := beta_environment.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
