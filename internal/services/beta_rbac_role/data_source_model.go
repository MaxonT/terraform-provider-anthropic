// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_role

import (
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaRBACRoleDataSourceModel struct {
	ID          types.String      `tfsdk:"id" path:"rbac_role_id,computed" json:"id,computed"`
	RBACRoleID  types.String      `tfsdk:"rbac_role_id" path:"rbac_role_id,required"`
	CreatedAt   timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName types.String      `tfsdk:"display_name" json:"display_name,computed"`
	Source      types.String      `tfsdk:"source" json:"source,computed,discriminator_only"`
	UpdatedAt   timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}
