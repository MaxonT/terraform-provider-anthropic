// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_bundle

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaClaudeTagBundlesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaClaudeTagBundlesItemsDataSourceModel] `json:"data,computed"`
}

type BetaClaudeTagBundlesDataSourceModel struct {
	Betas    customfield.List[types.String]                                         `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems types.Int64                                                            `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[BetaClaudeTagBundlesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaClaudeTagBundlesDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationClaudeTagBundleListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeTagBundleListParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaClaudeTagBundlesItemsDataSourceModel struct {
	ID           types.String      `tfsdk:"id" json:"id,computed"`
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description  types.String      `tfsdk:"description" json:"description,computed"`
	DisplayName  types.String      `tfsdk:"display_name" json:"display_name,computed"`
	Instructions types.String      `tfsdk:"instructions" json:"instructions,computed"`
	UpdatedAt    timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}
