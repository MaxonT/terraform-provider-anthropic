// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithUpgradeState = (*BetaSkillResource)(nil)

func (r *BetaSkillResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{}
}
