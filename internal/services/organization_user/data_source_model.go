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

type OrganizationUserDataSourceModel struct {
	ID        types.String                              `tfsdk:"id" path:"user_id,computed" json:"id,computed"`
	UserID    types.String                              `tfsdk:"user_id" path:"user_id,optional"`
	AddedAt   timetypes.RFC3339                         `tfsdk:"added_at" json:"added_at,computed" format:"date-time"`
	Email     types.String                              `tfsdk:"email" json:"email,computed"`
	Name      types.String                              `tfsdk:"name" json:"name,computed"`
	Role      types.String                              `tfsdk:"role" json:"role,computed"`
	FindOneBy *OrganizationUserFindOneByDataSourceModel `tfsdk:"find_one_by"`
}

func (m *OrganizationUserDataSourceModel) toListParams(ctx context.Context) (params anthropic.OrganizationUserListParams, diags diag.Diagnostics) {
	mFindOneByRoles := []string{}
	diags.Append(m.FindOneBy.Roles.ElementsAs(ctx, &mFindOneByRoles, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.OrganizationUserListParams{
		Roles: mFindOneByRoles,
		Limit: anthropic.Int(1000),
	}

	if !m.FindOneBy.Email.IsNull() {
		params.Email = param.NewOpt(m.FindOneBy.Email.ValueString())
	}

	return
}

type OrganizationUserFindOneByDataSourceModel struct {
	Email types.String                   `tfsdk:"email" query:"email,optional"`
	Roles customfield.List[types.String] `tfsdk:"roles" query:"roles,optional"`
}
