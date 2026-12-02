// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_rate_limit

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

type WorkspaceRateLimitsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[WorkspaceRateLimitsItemsDataSourceModel] `json:"data,computed"`
}

type WorkspaceRateLimitsDataSourceModel struct {
	WorkspaceID      types.String                                                          `tfsdk:"workspace_id" path:"workspace_id,required"`
	GroupType        types.String                                                          `tfsdk:"group_type" query:"group_type,optional"`
	IncludeInherited types.Bool                                                            `tfsdk:"include_inherited" query:"include_inherited,computed_optional"`
	MaxItems         types.Int64                                                           `tfsdk:"max_items"`
	Items            customfield.NestedObjectList[WorkspaceRateLimitsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *WorkspaceRateLimitsDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationWorkspaceRateLimitListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationWorkspaceRateLimitListParams{
		Limit: anthropic.Int(1000),
	}

	if !m.GroupType.IsNull() {
		params.GroupType = anthropic.OrganizationWorkspaceRateLimitListParamsGroupType(m.GroupType.ValueString())
	}
	if !m.IncludeInherited.IsNull() {
		params.IncludeInherited = param.NewOpt(m.IncludeInherited.ValueBool())
	}

	return
}

type WorkspaceRateLimitsItemsDataSourceModel struct {
	Group       customfield.NestedObject[WorkspaceRateLimitsGroupDataSourceModel]      `tfsdk:"group" json:"group,computed"`
	Limits      customfield.NestedObjectList[WorkspaceRateLimitsLimitsDataSourceModel] `tfsdk:"limits" json:"limits,computed"`
	Models      customfield.List[types.String]                                         `tfsdk:"models" json:"models,computed"`
	RateLimitID types.String                                                           `tfsdk:"rate_limit_id" json:"rate_limit_id,computed"`
	WorkspaceID types.String                                                           `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type WorkspaceRateLimitsGroupDataSourceModel struct {
	ModelGroup *WorkspaceRateLimitsGroupDataSourceModelModelGroup `tfsdk:"model_group" json:"model_group,computed"`
	Batch      *WorkspaceRateLimitsGroupDataSourceModelBatch      `tfsdk:"batch" json:"batch,computed"`
	TokenCount *WorkspaceRateLimitsGroupDataSourceModelTokenCount `tfsdk:"token_count" json:"token_count,computed"`
	Files      *WorkspaceRateLimitsGroupDataSourceModelFiles      `tfsdk:"files" json:"files,computed"`
	Skills     *WorkspaceRateLimitsGroupDataSourceModelSkills     `tfsdk:"skills" json:"skills,computed"`
	WebSearch  *WorkspaceRateLimitsGroupDataSourceModelWebSearch  `tfsdk:"web_search" json:"web_search,computed"`
}

type WorkspaceRateLimitsGroupDataSourceModelModelGroup struct {
	ID          types.String `tfsdk:"id" json:"id,computed"`
	DisplayName types.String `tfsdk:"display_name" json:"display_name,computed"`
}

type WorkspaceRateLimitsGroupDataSourceModelBatch struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type WorkspaceRateLimitsGroupDataSourceModelTokenCount struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type WorkspaceRateLimitsGroupDataSourceModelFiles struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type WorkspaceRateLimitsGroupDataSourceModelSkills struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type WorkspaceRateLimitsGroupDataSourceModelWebSearch struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}

type WorkspaceRateLimitsLimitsDataSourceModel struct {
	OrgLimit types.Int64  `tfsdk:"org_limit" json:"org_limit,computed"`
	Source   types.String `tfsdk:"source" json:"source,computed,discriminator_only"`
	Type     types.String `tfsdk:"type" json:"type,computed"`
	Value    types.Int64  `tfsdk:"value" json:"value,computed"`
}

func (u *WorkspaceRateLimitsGroupDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.ModelGroup = new(WorkspaceRateLimitsGroupDataSourceModelModelGroup)
		}
		return apijson.Unmarshal(raw, u.ModelGroup)
	case "batch":
		u.ModelGroup = nil
		u.TokenCount = nil
		u.Files = nil
		u.Skills = nil
		u.WebSearch = nil
		if u.Batch == nil {
			u.Batch = new(WorkspaceRateLimitsGroupDataSourceModelBatch)
		}
		return apijson.Unmarshal(raw, u.Batch)
	case "token_count":
		u.ModelGroup = nil
		u.Batch = nil
		u.Files = nil
		u.Skills = nil
		u.WebSearch = nil
		if u.TokenCount == nil {
			u.TokenCount = new(WorkspaceRateLimitsGroupDataSourceModelTokenCount)
		}
		return apijson.Unmarshal(raw, u.TokenCount)
	case "files":
		u.ModelGroup = nil
		u.Batch = nil
		u.TokenCount = nil
		u.Skills = nil
		u.WebSearch = nil
		if u.Files == nil {
			u.Files = new(WorkspaceRateLimitsGroupDataSourceModelFiles)
		}
		return apijson.Unmarshal(raw, u.Files)
	case "skills":
		u.ModelGroup = nil
		u.Batch = nil
		u.TokenCount = nil
		u.Files = nil
		u.WebSearch = nil
		if u.Skills == nil {
			u.Skills = new(WorkspaceRateLimitsGroupDataSourceModelSkills)
		}
		return apijson.Unmarshal(raw, u.Skills)
	case "web_search":
		u.ModelGroup = nil
		u.Batch = nil
		u.TokenCount = nil
		u.Files = nil
		u.Skills = nil
		if u.WebSearch == nil {
			u.WebSearch = new(WorkspaceRateLimitsGroupDataSourceModelWebSearch)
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

func (u *WorkspaceRateLimitsGroupDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u WorkspaceRateLimitsGroupDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[WorkspaceRateLimitsGroupDataSourceModel](state)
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
