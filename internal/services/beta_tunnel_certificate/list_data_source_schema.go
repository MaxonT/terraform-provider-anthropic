// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaTunnelCertificatesDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"tunnel_id": schema.StringAttribute{
				Description: "ID of the tunnel (`tnl_...`).",
				Required:    true,
			},
			"include_archived": schema.BoolAttribute{
				Description: "Whether to include archived certificates in the results. Defaults to false.",
				Optional:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `mcp-tunnels-2026-06-22` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"items": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaTunnelCertificatesItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Unique identifier for the certificate, prefixed with `tcrt_`.",
							Computed:    true,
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
						"tunnel_id": schema.StringAttribute{
							Description: "ID of the tunnel the certificate is registered against.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *BetaTunnelCertificatesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaTunnelCertificatesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
