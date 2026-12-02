// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_group_member

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type RBACGroupMemberModel struct {
	ID          types.String      `tfsdk:"id" json:"-,computed,create_only"`
	UserID      types.String      `tfsdk:"user_id" json:"user_id,required,create_only"`
	RBACGroupID types.String      `tfsdk:"rbac_group_id" path:"rbac_group_id,required"`
	CreatedAt   timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Email       types.String      `tfsdk:"email" json:"email,computed"`
}

func (m RBACGroupMemberModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m RBACGroupMemberModel) MarshalJSONForUpdate(state RBACGroupMemberModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
