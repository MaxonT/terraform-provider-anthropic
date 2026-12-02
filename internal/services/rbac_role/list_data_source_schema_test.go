// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_role_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_role"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestRBACRolesDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*rbac_role.RBACRolesDataSourceModel)(nil)
	schema := rbac_role.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
