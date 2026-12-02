// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_role_permission_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_role_permission"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestRBACRolePermissionsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*rbac_role_permission.RBACRolePermissionsDataSourceModel)(nil)
	schema := rbac_role_permission.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
