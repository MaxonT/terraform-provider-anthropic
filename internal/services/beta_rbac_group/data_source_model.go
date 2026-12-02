// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_group

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaRBACGroupDataSourceModel struct {
	ID          types.String                   `tfsdk:"id" path:"rbac_group_id,computed" json:"id,computed"`
	RBACGroupID types.String                   `tfsdk:"rbac_group_id" path:"rbac_group_id,required"`
	CreatedAt   timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Name        types.String                   `tfsdk:"name" json:"name,computed"`
	SourceType  types.String                   `tfsdk:"source_type" json:"source_type,computed"`
	UpdatedAt   timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	RoleIDs     customfield.List[types.String] `tfsdk:"role_ids" json:"role_ids,computed"`
}
