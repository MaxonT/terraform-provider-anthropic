// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_deployment_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_deployment"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaDeploymentModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_deployment.BetaDeploymentModel)(nil)
	schema := beta_deployment.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
