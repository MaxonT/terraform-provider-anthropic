// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_telemetry_destination"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaTelemetryDestinationsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_telemetry_destination.BetaTelemetryDestinationsDataSourceModel)(nil)
	schema := beta_telemetry_destination.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
