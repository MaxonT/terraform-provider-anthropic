// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/compliance_settings"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestComplianceSettingsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*compliance_settings.ComplianceSettingsDataSourceModel)(nil)
	schema := compliance_settings.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
