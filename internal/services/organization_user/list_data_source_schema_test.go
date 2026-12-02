// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package organization_user_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/organization_user"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestOrganizationUsersDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*organization_user.OrganizationUsersDataSourceModel)(nil)
	schema := organization_user.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
