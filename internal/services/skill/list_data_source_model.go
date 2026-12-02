// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package skill

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SkillsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[SkillsItemsDataSourceModel] `json:"data,computed"`
}

type SkillsDataSourceModel struct {
	Source   types.String                                             `tfsdk:"source" query:"source,optional"`
	MaxItems types.Int64                                              `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[SkillsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *SkillsDataSourceModel) toListParams(_ context.Context) (params anthropic.SkillListParams, diags diag.Diagnostics) {
	params = anthropic.SkillListParams{
		Limit: anthropic.Int(1000),
	}

	if !m.Source.IsNull() {
		params.Source = param.NewOpt(m.Source.ValueString())
	}

	return
}

type SkillsItemsDataSourceModel struct {
	ID              types.String                                          `tfsdk:"id" json:"id,computed"`
	CreatedAt       timetypes.RFC3339                                     `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName     types.String                                          `tfsdk:"display_name" json:"display_name,computed"`
	LatestVersionID types.String                                          `tfsdk:"latest_version_id" json:"latest_version_id,computed"`
	Source          customfield.NestedObject[SkillsSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	UpdatedAt       timetypes.RFC3339                                     `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

type SkillsSourceDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}
