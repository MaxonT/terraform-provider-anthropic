// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_bundle_target

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeTagBundleTargetDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "One Bundle attached to one Slack channel or one Slack workspace. More types of target can be added.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The Bundle Target's identifier, starting with `btgt_`. Attach Bundle and List Bundle Targets return it. It is never the identifier of the channel or workspace.",
				Computed:    true,
			},
			"target_id": schema.StringAttribute{
				Description: "The Bundle Target's identifier, starting with `btgt_`. Attach Bundle and List Bundle Targets return it. It is never the identifier of the channel or workspace.",
				Required:    true,
			},
			"bundle_id": schema.StringAttribute{
				Description: "The Bundle's identifier, starting with `capp_`.",
				Required:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `experimental-claude-tag-2026-10-21` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description: "Time the Bundle was attached.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"slack_channel_id": schema.StringAttribute{
				Description: "The identifier of the Slack channel the Bundle is attached to, starting with `slch_`. It is the channel object's `id`, not Slack's `channel_id`.",
				Computed:    true,
			},
			"slack_workspace_id": schema.StringAttribute{
				Description: "The identifier of the Slack workspace the Bundle is attached to, starting with `slws_`.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: `Available values: "slack_channel", "slack_workspace".`,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("slack_channel", "slack_workspace"),
				},
			},
		},
	}
}

func (d *BetaClaudeTagBundleTargetDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaClaudeTagBundleTargetDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
