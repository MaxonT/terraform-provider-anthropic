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

type BetaBedrockMemoryDataSourceModel struct {
	ID               types.String                               `tfsdk:"id" path:"memory_id,computed" json:"id,computed"`
	MemoryID         types.String                               `tfsdk:"memory_id" path:"memory_id,optional"`
	MemoryStoreID    types.String                               `tfsdk:"memory_store_id" path:"memory_store_id,required" json:"memory_store_id,computed"`
	View             types.String                               `tfsdk:"view" query:"view,optional"`
	Betas            customfield.List[types.String]             `tfsdk:"betas" header:"anthropic-beta,optional"`
	Content          types.String                               `tfsdk:"content" json:"content,computed"`
	ContentSha256    types.String                               `tfsdk:"content_sha256" json:"content_sha256,computed"`
	ContentSizeBytes types.Int64                                `tfsdk:"content_size_bytes" json:"content_size_bytes,computed"`
	CreatedAt        timetypes.RFC3339                          `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	MemoryVersionID  types.String                               `tfsdk:"memory_version_id" json:"memory_version_id,computed"`
	Path             types.String                               `tfsdk:"path" json:"path,computed"`
	UpdatedAt        timetypes.RFC3339                          `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	FindOneBy        *BetaBedrockMemoryFindOneByDataSourceModel `tfsdk:"find_one_by"`
}

func (m *BetaBedrockMemoryDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaBedrockMemoryStoreMemoryGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaBedrockMemoryStoreMemoryGetParams{
		MemoryStoreID: m.MemoryStoreID.ValueString(),
		Betas:         customfield.Strings(m.Betas),
	}

	if !m.View.IsNull() {
		params.View = anthropic.BetaManagedAgentsMemoryView(m.View.ValueString())
	}

	return
}

func (m *BetaBedrockMemoryDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaBedrockMemoryStoreMemoryListParams, diags diag.Diagnostics) {
	params = anthropic.BetaBedrockMemoryStoreMemoryListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.FindOneBy.Depth.IsNull() {
		params.Depth = param.NewOpt(m.FindOneBy.Depth.ValueInt64())
	}
	if !m.FindOneBy.PathPrefix.IsNull() {
		params.PathPrefix = param.NewOpt(m.FindOneBy.PathPrefix.ValueString())
	}
	if !m.FindOneBy.View.IsNull() {
		params.View = anthropic.BetaManagedAgentsMemoryView(m.FindOneBy.View.ValueString())
	}

	return
}

type BetaBedrockMemoryFindOneByDataSourceModel struct {
	Depth      types.Int64  `tfsdk:"depth" query:"depth,optional"`
	PathPrefix types.String `tfsdk:"path_prefix" query:"path_prefix,optional"`
	View       types.String `tfsdk:"view" query:"view,optional"`
}
