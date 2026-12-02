// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_role_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_role"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaRBACRoleDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_rbac_role.BetaRBACRoleDataSourceModel)(nil)
	schema := beta_rbac_role.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
