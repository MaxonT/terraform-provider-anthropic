// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package external_key_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/external_key"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestExternalKeyModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*external_key.ExternalKeyModel)(nil)
	schema := external_key.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
