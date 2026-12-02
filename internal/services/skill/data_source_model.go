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

type SkillDataSourceModel struct {
	ID              types.String                                         `tfsdk:"id" path:"skill_id,computed" json:"id,computed"`
	SkillID         types.String                                         `tfsdk:"skill_id" path:"skill_id,optional"`
	CreatedAt       timetypes.RFC3339                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName     types.String                                         `tfsdk:"display_name" json:"display_name,computed"`
	LatestVersionID types.String                                         `tfsdk:"latest_version_id" json:"latest_version_id,computed"`
	UpdatedAt       timetypes.RFC3339                                    `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Source          customfield.NestedObject[SkillSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	FindOneBy       *SkillFindOneByDataSourceModel                       `tfsdk:"find_one_by"`
}

func (m *SkillDataSourceModel) toReadParams(_ context.Context) (params anthropic.SkillGetParams, diags diag.Diagnostics) {
	params = anthropic.SkillGetParams{}

	return
}

func (m *SkillDataSourceModel) toListParams(_ context.Context) (params anthropic.SkillListParams, diags diag.Diagnostics) {
	params = anthropic.SkillListParams{
		Limit: anthropic.Int(1000),
	}

	if !m.FindOneBy.Source.IsNull() {
		params.Source = param.NewOpt(m.FindOneBy.Source.ValueString())
	}

	return
}

type SkillSourceDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}

type SkillFindOneByDataSourceModel struct {
	Source types.String `tfsdk:"source" query:"source,optional"`
}
