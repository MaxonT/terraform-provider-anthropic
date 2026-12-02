// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithUpgradeState = (*ServiceAccountResource)(nil)

func (r *ServiceAccountResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{}
}
