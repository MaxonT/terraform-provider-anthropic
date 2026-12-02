// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_telemetry_destination"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaTelemetryDestinationModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_telemetry_destination.BetaTelemetryDestinationModel)(nil)
	schema := beta_telemetry_destination.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
