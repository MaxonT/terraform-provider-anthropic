// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkspaceDataSourceModel struct {
	ID            types.String                                                    `tfsdk:"id" path:"workspace_id,computed" json:"id,computed"`
	WorkspaceID   types.String                                                    `tfsdk:"workspace_id" path:"workspace_id,required"`
	ArchivedAt    timetypes.RFC3339                                               `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CompartmentID types.String                                                    `tfsdk:"compartment_id" json:"compartment_id,computed"`
	CreatedAt     timetypes.RFC3339                                               `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayColor  types.String                                                    `tfsdk:"display_color" json:"display_color,computed"`
	ExternalKeyID types.String                                                    `tfsdk:"external_key_id" json:"external_key_id,computed"`
	Name          types.String                                                    `tfsdk:"name" json:"name,computed"`
	UserProfileID types.String                                                    `tfsdk:"user_profile_id" json:"user_profile_id,computed"`
	Tags          customfield.Map[types.String]                                   `tfsdk:"tags" json:"tags,computed"`
	DataResidency customfield.NestedObject[WorkspaceDataResidencyDataSourceModel] `tfsdk:"data_residency" json:"data_residency,computed"`
}

type WorkspaceDataResidencyDataSourceModel struct {
	AllowedInferenceGeos customfield.List[types.String] `tfsdk:"allowed_inference_geos" json:"allowed_inference_geos,computed,bare_constant=unrestricted"`
	DefaultInferenceGeo  types.String                   `tfsdk:"default_inference_geo" json:"default_inference_geo,computed"`
	WorkspaceGeo         types.String                   `tfsdk:"workspace_geo" json:"workspace_geo,computed"`
}
