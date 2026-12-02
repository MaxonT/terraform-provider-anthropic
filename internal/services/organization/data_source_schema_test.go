// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package organization_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/organization"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestOrganizationDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*organization.OrganizationDataSourceModel)(nil)
	schema := organization.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
