// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package skill_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/skill"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestSkillModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*skill.SkillModel)(nil)
	schema := skill.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
