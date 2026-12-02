// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_service_account

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkspaceServiceAccountModel struct {
	ID               types.String `tfsdk:"id" json:"-,computed,create_only"`
	ServiceAccountID types.String `tfsdk:"service_account_id" json:"service_account_id,required,create_only"`
	WorkspaceID      types.String `tfsdk:"workspace_id" path:"workspace_id,required"`
	WorkspaceRole    types.String `tfsdk:"workspace_role" json:"workspace_role,required"`
	CreatedByActorID types.String `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	Implicit         types.Bool   `tfsdk:"implicit" json:"implicit,computed"`
}

func (m WorkspaceServiceAccountModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m WorkspaceServiceAccountModel) MarshalJSONForUpdate(state WorkspaceServiceAccountModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
