// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_group_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestRBACGroupDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*rbac_group.RBACGroupDataSourceModel)(nil)
	schema := rbac_group.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
