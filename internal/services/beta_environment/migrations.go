// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithUpgradeState = (*BetaEnvironmentResource)(nil)

func (r *BetaEnvironmentResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{}
}
