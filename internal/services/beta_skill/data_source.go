// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/findone"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type BetaSkillDataSource struct {
	client *anthropic.Client
}

var _ datasource.DataSourceWithConfigure = (*BetaSkillDataSource)(nil)

func NewBetaSkillDataSource() datasource.DataSource {
	return &BetaSkillDataSource{}
}

func (d *BetaSkillDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_skill"
}

func (d *BetaSkillDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	d.client = client
}

func (d *BetaSkillDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *BetaSkillDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if data.FindOneBy != nil {
		params, diags := data.toListParams(ctx)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		matches := 0
		page, err := d.client.Beta.Skills.List(ctx, params)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}

		for page != nil {
			env := BetaSkillsDataListDataSourceEnvelope{}
			bytes := []byte(page.RawJSON())
			err = apijson.UnmarshalComputed(bytes, &env)
			if err != nil {
				resp.Diagnostics.AddError("failed to unmarshal http request", logging.ErrorDetail(err, nil))
				return
			}
			ts, diags := env.Data.AsStructSliceT(ctx)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			if len(ts) > 0 {
				data.SkillID = ts[0].ID
			}
			matches += len(ts)
			if matches > 1 {
				break
			}
			page, err = page.GetNextPage()
			if err != nil {
				resp.Diagnostics.Append(apierror.Explain(err, nil)...)
				return
			}
		}

		resp.Diagnostics.Append(findone.Check(
			ctx,
			req.Config,
			"find_one_by",
			matches,
			"anthropic_beta_skill",
			"skill_id",
		)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	params, diags := data.toReadParams(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var bytes []byte
	_, err := d.client.Beta.Skills.Get(
		ctx,
		data.SkillID.ValueString(),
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
	data.ID = data.SkillID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
