// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaBedrockMemoriesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaBedrockMemoriesItemsDataSourceModel] `json:"data,computed"`
}

type BetaBedrockMemoriesDataSourceModel struct {
	MemoryStoreID types.String                                                          `tfsdk:"memory_store_id" path:"memory_store_id,required"`
	Depth         types.Int64                                                           `tfsdk:"depth" query:"depth,optional"`
	PathPrefix    types.String                                                          `tfsdk:"path_prefix" query:"path_prefix,optional"`
	View          types.String                                                          `tfsdk:"view" query:"view,optional"`
	Betas         customfield.List[types.String]                                        `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems      types.Int64                                                           `tfsdk:"max_items"`
	Items         customfield.NestedObjectList[BetaBedrockMemoriesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaBedrockMemoriesDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaBedrockMemoryStoreMemoryListParams, diags diag.Diagnostics) {
	params = anthropic.BetaBedrockMemoryStoreMemoryListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.Depth.IsNull() {
		params.Depth = param.NewOpt(m.Depth.ValueInt64())
	}
	if !m.PathPrefix.IsNull() {
		params.PathPrefix = param.NewOpt(m.PathPrefix.ValueString())
	}
	if !m.View.IsNull() {
		params.View = anthropic.BetaManagedAgentsMemoryView(m.View.ValueString())
	}

	return
}

type BetaBedrockMemoriesItemsDataSourceModel struct {
	ID               types.String      `tfsdk:"id" json:"id,computed"`
	ContentSha256    types.String      `tfsdk:"content_sha256" json:"content_sha256,computed"`
	ContentSizeBytes types.Int64       `tfsdk:"content_size_bytes" json:"content_size_bytes,computed"`
	CreatedAt        timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	MemoryStoreID    types.String      `tfsdk:"memory_store_id" json:"memory_store_id,computed"`
	MemoryVersionID  types.String      `tfsdk:"memory_version_id" json:"memory_version_id,computed"`
	Path             types.String      `tfsdk:"path" json:"path,computed"`
	Type             types.String      `tfsdk:"type" json:"type,computed"`
	UpdatedAt        timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Content          types.String      `tfsdk:"content" json:"content,computed"`
}
