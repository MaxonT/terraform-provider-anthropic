// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaTunnelDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An MCP tunnel, which lets Anthropic reach MCP servers inside a private network. MCP server URLs whose host is a subdomain of the tunnel's `domain` go through it. A tunnel refuses MCP traffic until it has a certificate (`anthropic_beta_tunnel_certificate`).\n\nUse a workload identity federation token with the scope `workspace:manage_tunnels` or `org:admin`. The API refuses API keys and `ant auth login` logins. A tunnel belongs to the token's workspace. Tunnels work only for organizations that Anthropic has enabled.\n\nThe tunnel's token is not an attribute, so Terraform does not store it. Get it from the Console or the API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID of the tunnel (`tnl_...`).",
				Computed:    true,
			},
			"tunnel_id": schema.StringAttribute{
				Description: "ID of the tunnel (`tnl_...`).",
				Required:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `mcp-tunnels-2026-06-22` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the tunnel was archived. Null if it is not archived.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the tunnel was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"display_name": schema.StringAttribute{
				Description: "Human-readable name for the tunnel (1-255 characters). Null if unset.",
				Computed:    true,
			},
			"domain": schema.StringAttribute{
				Description: "Anthropic-assigned hostname for the tunnel. MCP server URLs whose host is a subdomain of this value are routed through the tunnel. Globally unique and never reused, even after the tunnel is archived.",
				Computed:    true,
			},
		},
	}
}

func (d *BetaTunnelDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaTunnelDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
