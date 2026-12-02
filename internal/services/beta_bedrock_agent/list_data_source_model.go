// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaBedrockAgentsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaBedrockAgentsItemsDataSourceModel] `json:"data,computed"`
}

type BetaBedrockAgentsDataSourceModel struct {
	CreatedAtGte    timetypes.RFC3339                                                   `tfsdk:"created_at_gte" query:"created_at[gte],optional" format:"date-time"`
	CreatedAtLte    timetypes.RFC3339                                                   `tfsdk:"created_at_lte" query:"created_at[lte],optional" format:"date-time"`
	IncludeArchived types.Bool                                                          `tfsdk:"include_archived" query:"include_archived,optional"`
	Betas           customfield.List[types.String]                                      `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                         `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaBedrockAgentsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaBedrockAgentsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaBedrockAgentListParams, diags diag.Diagnostics) {
	params = anthropic.BetaBedrockAgentListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.CreatedAtGte.IsNull() {
		mCreatedAtGte, errs := m.CreatedAtGte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtGte = param.NewOpt(mCreatedAtGte)
	}
	if !m.CreatedAtLte.IsNull() {
		mCreatedAtLte, errs := m.CreatedAtLte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtLte = param.NewOpt(mCreatedAtLte)
	}
	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaBedrockAgentsItemsDataSourceModel struct {
	ID          types.String                                                    `tfsdk:"id" json:"id,computed"`
	ArchivedAt  timetypes.RFC3339                                               `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339                                               `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Model       customfield.NestedObject[BetaBedrockAgentsModelDataSourceModel] `tfsdk:"model" json:"model,computed"`
	Name        types.String                                                    `tfsdk:"name" json:"name,computed"`
	ResourceARN types.String                                                    `tfsdk:"resource_arn" json:"resource_arn,computed"`
	UpdatedAt   timetypes.RFC3339                                               `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Version     types.Int64                                                     `tfsdk:"version" json:"version,computed,force_encode,encode_state_for_unknown"`
}

type BetaBedrockAgentsModelDataSourceModel struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}
