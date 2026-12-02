// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package model_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/model"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestModelsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*model.ModelsDataSourceModel)(nil)
	schema := model.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
