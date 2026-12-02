// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_bundle_target

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaClaudeTagBundleTargetModel struct {
	ID               types.String                   `tfsdk:"id" json:"id,computed,create_only"`
	BundleID         types.String                   `tfsdk:"bundle_id" path:"bundle_id,required"`
	Type             types.String                   `tfsdk:"type" json:"type,required,create_only"`
	SlackChannelID   types.String                   `tfsdk:"slack_channel_id" json:"slack_channel_id,optional,create_only"`
	SlackWorkspaceID types.String                   `tfsdk:"slack_workspace_id" json:"slack_workspace_id,optional,create_only"`
	Betas            customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt        timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
}

func (m BetaClaudeTagBundleTargetModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaClaudeTagBundleTargetModel) MarshalJSONForUpdate(state BetaClaudeTagBundleTargetModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
