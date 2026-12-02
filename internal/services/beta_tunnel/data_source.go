// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type BetaTunnelDataSource struct {
	client *anthropic.Client
}

var _ datasource.DataSourceWithConfigure = (*BetaTunnelDataSource)(nil)

func NewBetaTunnelDataSource() datasource.DataSource {
	return &BetaTunnelDataSource{}
}

func (d *BetaTunnelDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_tunnel"
}

func (d *BetaTunnelDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	d.client = client
}

func (d *BetaTunnelDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *BetaTunnelDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := data.toReadParams(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var bytes []byte
	_, err := d.client.Beta.Tunnels.Get(
		ctx,
		data.TunnelID.ValueString(),
		params,
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	data.ID = data.TunnelID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
