// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault_credential"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaVaultCredentialDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_vault_credential.BetaVaultCredentialDataSourceModel)(nil)
	schema := beta_vault_credential.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
