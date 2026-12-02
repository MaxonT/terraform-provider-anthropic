// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_bundle_target

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaClaudeTagBundleTargetsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaClaudeTagBundleTargetsItemsDataSourceModel] `json:"data,computed"`
}

type BetaClaudeTagBundleTargetsDataSourceModel struct {
	BundleID types.String                                                                 `tfsdk:"bundle_id" path:"bundle_id,required"`
	Betas    customfield.List[types.String]                                               `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems types.Int64                                                                  `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[BetaClaudeTagBundleTargetsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaClaudeTagBundleTargetsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationClaudeTagBundleTargetListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeTagBundleTargetListParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaClaudeTagBundleTargetsItemsDataSourceModel struct {
	ID               types.String      `tfsdk:"id" json:"id,computed"`
	CreatedAt        timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	SlackChannelID   types.String      `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
	Type             types.String      `tfsdk:"type" json:"type,computed"`
	SlackWorkspaceID types.String      `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}
