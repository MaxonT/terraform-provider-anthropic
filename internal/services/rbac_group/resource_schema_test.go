// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_group_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestRBACGroupModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*rbac_group.RBACGroupModel)(nil)
	schema := rbac_group.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
