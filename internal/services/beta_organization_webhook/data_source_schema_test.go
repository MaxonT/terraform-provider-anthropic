// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_organization_webhook_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_organization_webhook"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaOrganizationWebhookDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_organization_webhook.BetaOrganizationWebhookDataSourceModel)(nil)
	schema := beta_organization_webhook.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
