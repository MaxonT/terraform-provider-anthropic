// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory_store

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaBedrockMemoryStoresDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaBedrockMemoryStoresItemsDataSourceModel] `json:"data,computed"`
}

type BetaBedrockMemoryStoresDataSourceModel struct {
	CreatedAtGte    timetypes.RFC3339                                                         `tfsdk:"created_at_gte" query:"created_at[gte],optional" format:"date-time"`
	CreatedAtLte    timetypes.RFC3339                                                         `tfsdk:"created_at_lte" query:"created_at[lte],optional" format:"date-time"`
	CreatedByMe     types.Bool                                                                `tfsdk:"created_by_me" query:"created_by_me,optional"`
	IncludeArchived types.Bool                                                                `tfsdk:"include_archived" query:"include_archived,optional"`
	Betas           customfield.List[types.String]                                            `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                               `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaBedrockMemoryStoresItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaBedrockMemoryStoresDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaBedrockMemoryStoreListParams, diags diag.Diagnostics) {
	params = anthropic.BetaBedrockMemoryStoreListParams{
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
	if !m.CreatedByMe.IsNull() {
		params.CreatedByMe = param.NewOpt(m.CreatedByMe.ValueBool())
	}
	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaBedrockMemoryStoresItemsDataSourceModel struct {
	ID          types.String      `tfsdk:"id" json:"id,computed"`
	ArchivedAt  timetypes.RFC3339 `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByMe types.Bool        `tfsdk:"created_by_me" json:"created_by_me,computed"`
	Name        types.String      `tfsdk:"name" json:"name,computed"`
	ResourceARN types.String      `tfsdk:"resource_arn" json:"resource_arn,computed"`
	UpdatedAt   timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}
