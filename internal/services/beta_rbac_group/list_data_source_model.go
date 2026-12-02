// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_group

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaRBACGroupsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaRBACGroupsItemsDataSourceModel] `json:"data,computed"`
}

type BetaRBACGroupsDataSourceModel struct {
	MaxItems types.Int64                                                      `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[BetaRBACGroupsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaRBACGroupsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationRBACGroupListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationRBACGroupListParams{
		Limit: anthropic.Int(1000),
	}

	return
}

type BetaRBACGroupsItemsDataSourceModel struct {
	ID         types.String                   `tfsdk:"id" json:"id,computed"`
	CreatedAt  timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Name       types.String                   `tfsdk:"name" json:"name,computed"`
	RoleIDs    customfield.List[types.String] `tfsdk:"role_ids" json:"role_ids,computed"`
	SourceType types.String                   `tfsdk:"source_type" json:"source_type,computed"`
	UpdatedAt  timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}
