// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ServiceAccountsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[ServiceAccountsItemsDataSourceModel] `json:"data,computed"`
}

type ServiceAccountsDataSourceModel struct {
	IncludeArchived types.Bool                                                        `tfsdk:"include_archived" query:"include_archived,computed_optional"`
	MaxItems        types.Int64                                                       `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[ServiceAccountsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *ServiceAccountsDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationServiceAccountListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationServiceAccountListParams{
		Limit: anthropic.Int(100),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type ServiceAccountsItemsDataSourceModel struct {
	ID                types.String      `tfsdk:"id" json:"id,computed"`
	ArchivedAt        timetypes.RFC3339 `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	ArchivedByActorID types.String      `tfsdk:"archived_by_actor_id" json:"archived_by_actor_id,computed"`
	CreatedAt         timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID  types.String      `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	Description       types.String      `tfsdk:"description" json:"description,computed"`
	Name              types.String      `tfsdk:"name" json:"name,computed"`
	OrganizationRole  types.String      `tfsdk:"organization_role" json:"organization_role,computed"`
	UpdatedAt         timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UpdatedByActorID  types.String      `tfsdk:"updated_by_actor_id" json:"updated_by_actor_id,computed"`
}
