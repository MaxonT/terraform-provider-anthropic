// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rate_limit

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type RateLimitsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[RateLimitsItemsDataSourceModel] `json:"data,computed"`
}

type RateLimitsDataSourceModel struct {
	GroupType types.String                                                 `tfsdk:"group_type" query:"group_type,optional"`
	Model     types.String                                                 `tfsdk:"model" query:"model,optional"`
	MaxItems  types.Int64                                                  `tfsdk:"max_items"`
	Items     customfield.NestedObjectList[RateLimitsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *RateLimitsDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationRateLimitListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationRateLimitListParams{
		Limit: anthropic.Int(1000),
	}

	if !m.GroupType.IsNull() {
		params.GroupType = anthropic.OrganizationRateLimitListParamsGroupType(m.GroupType.ValueString())
	}
	if !m.Model.IsNull() {
		params.Model = param.NewOpt(m.Model.ValueString())
	}

	return
}

type RateLimitsItemsDataSourceModel struct {
	ID     types.String                                                  `tfsdk:"id" json:"id,computed"`
	Group  customfield.NestedObject[RateLimitsGroupDataSourceModel]      `tfsdk:"group" json:"group,computed"`
	Limits customfield.NestedObjectList[RateLimitsLimitsDataSourceModel] `tfsdk:"limits" json:"limits,computed"`
	Models customfield.List[types.String]                                `tfsdk:"models" json:"models,computed"`
}

type RateLimitsGroupDataSourceModel struct {
	ModelGroup *RateLimitsGroupDataSourceModelModelGroup `tfsdk:"model_group" json:"model_group,computed"`
	Batch      *RateLimitsGroupDataSourceModelBatch      `tfsdk:"batch" json:"batch,computed"`
	TokenCount *RateLimitsGroupDataSourceModelTokenCount `tfsdk:"token_count" json:"token_count,computed"`
	Files      *RateLimitsGroupDataSourceModelFiles      `tfsdk:"files" json:"files,computed"`
	Skills     *RateLimitsGroupDataSourceModelSkills     `tfsdk:"skills" json:"skills,computed"`
	WebSearch  *RateLimitsGroupDataSourceModelWebSearch  `tfsdk:"web_search" json:"web_search,computed"`
}

type RateLimitsGroupDataSourceModelModelGroup struct {
	ID          types.String `tfsdk:"id" json:"id,computed"`
	DisplayName types.String `tfsdk:"display_name" json:"display_name,computed"`
}

type RateLimitsGroupDataSourceModelBatch struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type RateLimitsGroupDataSourceModelTokenCount struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type RateLimitsGroupDataSourceModelFiles struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type RateLimitsGroupDataSourceModelSkills struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type RateLimitsGroupDataSourceModelWebSearch struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type RateLimitsLimitsDataSourceModel struct {
	Type  types.String `tfsdk:"type" json:"type,computed"`
	Value types.Int64  `tfsdk:"value" json:"value,computed"`
}

func (u *RateLimitsGroupDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "model_group":
		u.Batch = nil
		u.TokenCount = nil
		u.Files = nil
		u.Skills = nil
		u.WebSearch = nil
		if u.ModelGroup == nil {
			u.ModelGroup = new(RateLimitsGroupDataSourceModelModelGroup)
		}
		return apijson.Unmarshal(raw, u.ModelGroup)
	case "batch":
		u.ModelGroup = nil
		u.TokenCount = nil
		u.Files = nil
		u.Skills = nil
		u.WebSearch = nil
		if u.Batch == nil {
			u.Batch = new(RateLimitsGroupDataSourceModelBatch)
		}
		return apijson.Unmarshal(raw, u.Batch)
	case "token_count":
		u.ModelGroup = nil
		u.Batch = nil
		u.Files = nil
		u.Skills = nil
		u.WebSearch = nil
		if u.TokenCount == nil {
			u.TokenCount = new(RateLimitsGroupDataSourceModelTokenCount)
		}
		return apijson.Unmarshal(raw, u.TokenCount)
	case "files":
		u.ModelGroup = nil
		u.Batch = nil
		u.TokenCount = nil
		u.Skills = nil
		u.WebSearch = nil
		if u.Files == nil {
			u.Files = new(RateLimitsGroupDataSourceModelFiles)
		}
		return apijson.Unmarshal(raw, u.Files)
	case "skills":
		u.ModelGroup = nil
		u.Batch = nil
		u.TokenCount = nil
		u.Files = nil
		u.WebSearch = nil
		if u.Skills == nil {
			u.Skills = new(RateLimitsGroupDataSourceModelSkills)
		}
		return apijson.Unmarshal(raw, u.Skills)
	case "web_search":
		u.ModelGroup = nil
		u.Batch = nil
		u.TokenCount = nil
		u.Files = nil
		u.Skills = nil
		if u.WebSearch == nil {
			u.WebSearch = new(RateLimitsGroupDataSourceModelWebSearch)
		}
		return apijson.Unmarshal(raw, u.WebSearch)
	default:
		u.ModelGroup = nil
		u.Batch = nil
		u.TokenCount = nil
		u.Files = nil
		u.Skills = nil
		u.WebSearch = nil
	}
	return nil
}

func (u *RateLimitsGroupDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.ModelGroup != nil:
		return apijson.UnmarshalComputed(raw, u.ModelGroup)
	case u.Batch != nil:
		return apijson.UnmarshalComputed(raw, u.Batch)
	case u.TokenCount != nil:
		return apijson.UnmarshalComputed(raw, u.TokenCount)
	case u.Files != nil:
		return apijson.UnmarshalComputed(raw, u.Files)
	case u.Skills != nil:
		return apijson.UnmarshalComputed(raw, u.Skills)
	case u.WebSearch != nil:
		return apijson.UnmarshalComputed(raw, u.WebSearch)
	}
	return u.UnmarshalJSON(raw)
}

func (u RateLimitsGroupDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[RateLimitsGroupDataSourceModel](state)
	switch {
	case u.ModelGroup != nil:
		return apijson.MarshalVariant(u.ModelGroup, prior, "ModelGroup", update, "type", "model_group")
	case u.Batch != nil:
		return apijson.MarshalVariant(u.Batch, prior, "Batch", update, "type", "batch")
	case u.TokenCount != nil:
		return apijson.MarshalVariant(u.TokenCount, prior, "TokenCount", update, "type", "token_count")
	case u.Files != nil:
		return apijson.MarshalVariant(u.Files, prior, "Files", update, "type", "files")
	case u.Skills != nil:
		return apijson.MarshalVariant(u.Skills, prior, "Skills", update, "type", "skills")
	case u.WebSearch != nil:
		return apijson.MarshalVariant(u.WebSearch, prior, "WebSearch", update, "type", "web_search")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
