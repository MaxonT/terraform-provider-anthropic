// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaVaultModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_vault.BetaVaultModel)(nil)
	schema := beta_vault.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
