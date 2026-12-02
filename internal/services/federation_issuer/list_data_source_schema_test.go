// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_issuer_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_issuer"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestFederationIssuersDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*federation_issuer.FederationIssuersDataSourceModel)(nil)
	schema := federation_issuer.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
