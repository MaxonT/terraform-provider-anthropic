// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/compliance_settings"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestComplianceSettingsModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*compliance_settings.ComplianceSettingsModel)(nil)
	schema := compliance_settings.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
