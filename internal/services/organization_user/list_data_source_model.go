// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package organization_user

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type OrganizationUsersDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[OrganizationUsersItemsDataSourceModel] `json:"data,computed"`
}

type OrganizationUsersDataSourceModel struct {
	Email    types.String                                                        `tfsdk:"email" query:"email,optional"`
	Roles    customfield.List[types.String]                                      `tfsdk:"roles" query:"roles,optional"`
	MaxItems types.Int64                                                         `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[OrganizationUsersItemsDataSourceModel] `tfsdk:"items"`
}

func (m *OrganizationUsersDataSourceModel) toListParams(ctx context.Context) (params anthropic.OrganizationUserListParams, diags diag.Diagnostics) {
	mRoles := []string{}
	diags.Append(m.Roles.ElementsAs(ctx, &mRoles, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.OrganizationUserListParams{
		Roles: mRoles,
		Limit: anthropic.Int(1000),
	}

	if !m.Email.IsNull() {
		params.Email = param.NewOpt(m.Email.ValueString())
	}

	return
}

type OrganizationUsersItemsDataSourceModel struct {
	ID      types.String      `tfsdk:"id" json:"id,computed"`
	AddedAt timetypes.RFC3339 `tfsdk:"added_at" json:"added_at,computed" format:"date-time"`
	Email   types.String      `tfsdk:"email" json:"email,computed"`
	Name    types.String      `tfsdk:"name" json:"name,computed"`
	Role    types.String      `tfsdk:"role" json:"role,computed"`
}
