// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_member

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkspaceMemberModel struct {
	ID            types.String `tfsdk:"id" json:"-,computed,create_only"`
	UserID        types.String `tfsdk:"user_id" json:"user_id,required,create_only"`
	WorkspaceID   types.String `tfsdk:"workspace_id" path:"workspace_id,required"`
	WorkspaceRole types.String `tfsdk:"workspace_role" json:"workspace_role,required"`
}

func (m WorkspaceMemberModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m WorkspaceMemberModel) MarshalJSONForUpdate(state WorkspaceMemberModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
