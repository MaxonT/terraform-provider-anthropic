// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaSkillDataSourceModel struct {
	ID              types.String                                             `tfsdk:"id" path:"skill_id,computed" json:"id,computed"`
	SkillID         types.String                                             `tfsdk:"skill_id" path:"skill_id,optional"`
	Betas           customfield.List[types.String]                           `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt       timetypes.RFC3339                                        `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName     types.String                                             `tfsdk:"display_name" json:"display_name,computed"`
	LatestVersionID types.String                                             `tfsdk:"latest_version_id" json:"latest_version_id,computed"`
	UpdatedAt       timetypes.RFC3339                                        `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Source          customfield.NestedObject[BetaSkillSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	FindOneBy       *BetaSkillFindOneByDataSourceModel                       `tfsdk:"find_one_by"`
}

func (m *BetaSkillDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaSkillGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaSkillGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

func (m *BetaSkillDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaSkillListParams, diags diag.Diagnostics) {
	params = anthropic.BetaSkillListParams{
		Betas: customfield.Strings(m.Betas),
		Limit: anthropic.Int(1000),
	}

	if !m.FindOneBy.Source.IsNull() {
		params.Source = param.NewOpt(m.FindOneBy.Source.ValueString())
	}

	return
}

type BetaSkillSourceDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}

type BetaSkillFindOneByDataSourceModel struct {
	Source types.String `tfsdk:"source" query:"source,optional"`
}
