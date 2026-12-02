// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_tunnel_certificate"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaTunnelCertificatesDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_tunnel_certificate.BetaTunnelCertificatesDataSourceModel)(nil)
	schema := beta_tunnel_certificate.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
