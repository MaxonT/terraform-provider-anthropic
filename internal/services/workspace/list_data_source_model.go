// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkspacesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[WorkspacesItemsDataSourceModel] `json:"data,computed"`
}

type WorkspacesDataSourceModel struct {
	IDs             customfield.List[types.String]                               `tfsdk:"ids" query:"ids,optional"`
	IncludeArchived types.Bool                                                   `tfsdk:"include_archived" query:"include_archived,computed_optional"`
	IncludeDefault  types.Bool                                                   `tfsdk:"include_default" query:"include_default,computed_optional"`
	MaxItems        types.Int64                                                  `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[WorkspacesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *WorkspacesDataSourceModel) toListParams(ctx context.Context) (params anthropic.OrganizationWorkspaceListParams, diags diag.Diagnostics) {
	mIDs := []string{}
	diags.Append(m.IDs.ElementsAs(ctx, &mIDs, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.OrganizationWorkspaceListParams{
		IDs:   mIDs,
		Limit: anthropic.Int(1000),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}
	if !m.IncludeDefault.IsNull() {
		params.IncludeDefault = param.NewOpt(m.IncludeDefault.ValueBool())
	}

	return
}

type WorkspacesItemsDataSourceModel struct {
	ID            types.String                                                     `tfsdk:"id" json:"id,computed"`
	ArchivedAt    timetypes.RFC3339                                                `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CompartmentID types.String                                                     `tfsdk:"compartment_id" json:"compartment_id,computed"`
	CreatedAt     timetypes.RFC3339                                                `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DataResidency customfield.NestedObject[WorkspacesDataResidencyDataSourceModel] `tfsdk:"data_residency" json:"data_residency,computed"`
	DisplayColor  types.String                                                     `tfsdk:"display_color" json:"display_color,computed"`
	ExternalKeyID types.String                                                     `tfsdk:"external_key_id" json:"external_key_id,computed"`
	Name          types.String                                                     `tfsdk:"name" json:"name,computed"`
	Tags          customfield.Map[types.String]                                    `tfsdk:"tags" json:"tags,computed"`
	UserProfileID types.String                                                     `tfsdk:"user_profile_id" json:"user_profile_id,computed"`
}

type WorkspacesDataResidencyDataSourceModel struct {
	AllowedInferenceGeos customfield.List[types.String] `tfsdk:"allowed_inference_geos" json:"allowed_inference_geos,computed,bare_constant=unrestricted"`
	DefaultInferenceGeo  types.String                   `tfsdk:"default_inference_geo" json:"default_inference_geo,computed"`
	WorkspaceGeo         types.String                   `tfsdk:"workspace_geo" json:"workspace_geo,computed"`
}
