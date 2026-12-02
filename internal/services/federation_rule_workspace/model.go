// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule_workspace

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type FederationRuleWorkspaceModel struct {
	ID               types.String      `tfsdk:"id" json:"-,computed,create_only"`
	WorkspaceID      types.String      `tfsdk:"workspace_id" json:"workspace_id,required,create_only"`
	FederationRuleID types.String      `tfsdk:"federation_rule_id" path:"federation_rule_id,required"`
	CreatedAt        timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID types.String      `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	WorkspaceName    types.String      `tfsdk:"workspace_name" json:"workspace_name,computed"`
}

func (m FederationRuleWorkspaceModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m FederationRuleWorkspaceModel) MarshalJSONForUpdate(state FederationRuleWorkspaceModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
