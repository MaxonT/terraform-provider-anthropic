// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_group

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaRBACGroupModel struct {
	ID         types.String                   `tfsdk:"id" json:"id,computed"`
	Name       types.String                   `tfsdk:"name" json:"name,required"`
	CreatedAt  timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	SourceType types.String                   `tfsdk:"source_type" json:"source_type,computed"`
	UpdatedAt  timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	RoleIDs    customfield.List[types.String] `tfsdk:"role_ids" json:"role_ids,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaRBACGroupModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaRBACGroupModel) MarshalJSONForUpdate(state BetaRBACGroupModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
