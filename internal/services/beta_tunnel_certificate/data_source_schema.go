// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaTunnelCertificateDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A CA certificate attached to a tunnel. The server certificate of the gateway in your network must chain to it. A tunnel holds at most two certificates that are not archived, so that one can replace the other without a gap.\n\nThe API accepts the same credentials and organizations as for `anthropic_beta_tunnel`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID of the certificate (`tcrt_...`).",
				Computed:    true,
			},
			"certificate_id": schema.StringAttribute{
				Description: "ID of the certificate (`tcrt_...`).",
				Required:    true,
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
				Description: "RFC 3339 datetime string indicating when the certificate was archived. Null if it is still in the trusted set.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the certificate was registered.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"expires_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the certificate expires, or `null` if it does not expire.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"fingerprint": schema.StringAttribute{
				Description: "Lowercase hex SHA-256 fingerprint of the certificate's DER encoding.",
				Computed:    true,
			},
		},
	}
}

func (d *BetaTunnelCertificateDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaTunnelCertificateDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
