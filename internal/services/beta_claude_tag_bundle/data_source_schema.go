// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_bundle

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeTagBundleDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A named set of access that Claude can use in a Slack channel or a Slack workspace: connectors, repositories and credentials. Created and edited in claude.ai; Update Bundle also changes its instructions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The Bundle's identifier, starting with `capp_`.",
				Computed:    true,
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
				Description: "Time the Bundle was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"description": schema.StringAttribute{
				Description: "What the Bundle is for. Null when it has none. Read-only.",
				Computed:    true,
			},
			"display_name": schema.StringAttribute{
				Description: "The Bundle's name. Always set. Read-only.",
				Computed:    true,
			},
			"instructions": schema.StringAttribute{
				Description: "Instructions for Claude, added to the instructions of every session that can use the Bundle. Null when it has none.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Time of the last change to the Bundle.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
		},
	}
}

func (d *BetaClaudeTagBundleDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaClaudeTagBundleDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
