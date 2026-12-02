// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

type BetaBedrockAgentDataSource struct {
	client *anthropic.Client
}

var _ datasource.DataSourceWithConfigure = (*BetaBedrockAgentDataSource)(nil)

func NewBetaBedrockAgentDataSource() datasource.DataSource {
	return &BetaBedrockAgentDataSource{}
}

func (d *BetaBedrockAgentDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_bedrock_agent"
}

func (d *BetaBedrockAgentDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	d.client = client
}

func (d *BetaBedrockAgentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *BetaBedrockAgentDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := data.toReadParams(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	asked := data.Version
	var bytes []byte
	_, err := d.client.Beta.Bedrock.Agents.Get(
		ctx,
		data.AgentID.ValueString(),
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
	// Another version's system, tools and model must never pass for the one asked for.
	if !asked.IsNull() && !asked.IsUnknown() && !asked.Equal(data.Version) {
		resp.Diagnostics.AddAttributeError(path.Root("version"), "Agent version not returned", fmt.Sprintf("Amazon Bedrock returned version %s of this agent instead of version %s. Remove version to read the latest one.", data.Version, asked))
		return
	}
	data.ID = data.AgentID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
