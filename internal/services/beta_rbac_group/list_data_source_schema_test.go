// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_group_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaRBACGroupsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_rbac_group.BetaRBACGroupsDataSourceModel)(nil)
	schema := beta_rbac_group.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
