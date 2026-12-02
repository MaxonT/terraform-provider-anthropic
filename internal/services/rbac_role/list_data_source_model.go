// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_role

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type RBACRolesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[RBACRolesItemsDataSourceModel] `json:"data,computed"`
}

type RBACRolesDataSourceModel struct {
	MaxItems types.Int64                                                 `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[RBACRolesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *RBACRolesDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationRBACRoleListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationRBACRoleListParams{
		Limit: anthropic.Int(1000),
	}

	return
}

type RBACRolesItemsDataSourceModel struct {
	ID          types.String      `tfsdk:"id" json:"id,computed"`
	CreatedAt   timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName types.String      `tfsdk:"display_name" json:"display_name,computed"`
	Source      types.String      `tfsdk:"source" json:"source,computed,discriminator_only"`
	UpdatedAt   timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}
