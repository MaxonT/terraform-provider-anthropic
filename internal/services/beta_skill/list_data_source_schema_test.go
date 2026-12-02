// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_skill"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaSkillsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_skill.BetaSkillsDataSourceModel)(nil)
	schema := beta_skill.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
