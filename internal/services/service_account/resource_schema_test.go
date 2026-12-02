// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/service_account"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestServiceAccountModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*service_account.ServiceAccountModel)(nil)
	schema := service_account.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
