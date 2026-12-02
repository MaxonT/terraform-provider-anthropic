// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_group_member_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_group_member"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaRBACGroupMemberModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_rbac_group_member.BetaRBACGroupMemberModel)(nil)
	schema := beta_rbac_group_member.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
