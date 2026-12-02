// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault_credential"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaVaultCredentialsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_vault_credential.BetaVaultCredentialsDataSourceModel)(nil)
	schema := beta_vault_credential.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
