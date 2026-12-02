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

type BetaClaudeTagBundleTargetDataSourceModel struct {
	ID               types.String                   `tfsdk:"id" path:"target_id,computed" json:"id,computed"`
	TargetID         types.String                   `tfsdk:"target_id" path:"target_id,required"`
	BundleID         types.String                   `tfsdk:"bundle_id" path:"bundle_id,required"`
	Betas            customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt        timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	SlackChannelID   types.String                   `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
	SlackWorkspaceID types.String                   `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
	Type             types.String                   `tfsdk:"type" json:"type,computed"`
}

func (m *BetaClaudeTagBundleTargetDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationClaudeTagBundleTargetGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeTagBundleTargetGetParams{
		BundleID: m.BundleID.ValueString(),
		Betas:    customfield.Strings(m.Betas),
	}

	return
}
