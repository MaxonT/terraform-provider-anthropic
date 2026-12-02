// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkspaceModel struct {
	ID            types.String                                          `tfsdk:"id" json:"id,computed"`
	Name          types.String                                          `tfsdk:"name" json:"name,required"`
	Tags          customfield.Map[types.String]                         `tfsdk:"tags" json:"tags,optional"`
	DisplayColor  customfield.CaseInsensitiveString                     `tfsdk:"display_color" json:"display_color,computed_optional"`
	ExternalKeyID types.String                                          `tfsdk:"external_key_id" json:"external_key_id,computed_optional"`
	UserProfileID types.String                                          `tfsdk:"user_profile_id" json:"user_profile_id,computed_optional"`
	DataResidency customfield.NestedObject[WorkspaceDataResidencyModel] `tfsdk:"data_residency" json:"data_residency,computed_optional"`
	ArchivedAt    timetypes.RFC3339                                     `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CompartmentID types.String                                          `tfsdk:"compartment_id" json:"compartment_id,computed"`
	CreatedAt     timetypes.RFC3339                                     `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m WorkspaceModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m WorkspaceModel) MarshalJSONForUpdate(state WorkspaceModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type WorkspaceDataResidencyModel struct {
	AllowedInferenceGeos customfield.List[types.String] `tfsdk:"allowed_inference_geos" json:"allowed_inference_geos,computed_optional,bare_constant=unrestricted"`
	DefaultInferenceGeo  types.String                   `tfsdk:"default_inference_geo" json:"default_inference_geo,computed_optional"`
	WorkspaceGeo         types.String                   `tfsdk:"workspace_geo" json:"workspace_geo,computed_optional,create_only"`
}
