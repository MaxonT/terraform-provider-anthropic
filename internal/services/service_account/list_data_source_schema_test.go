// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/service_account"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestServiceAccountsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*service_account.ServiceAccountsDataSourceModel)(nil)
	schema := service_account.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
