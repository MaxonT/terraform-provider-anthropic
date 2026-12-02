// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package skill_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/skill"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestSkillDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*skill.SkillDataSourceModel)(nil)
	schema := skill.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
