// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package organization_user

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/findone"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type OrganizationUserDataSource struct {
	client *anthropic.Client
}

var _ datasource.DataSourceWithConfigure = (*OrganizationUserDataSource)(nil)

func NewOrganizationUserDataSource() datasource.DataSource {
	return &OrganizationUserDataSource{}
}

func (d *OrganizationUserDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_user"
}

func (d *OrganizationUserDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	d.client = client
}

func (d *OrganizationUserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *OrganizationUserDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if data.FindOneBy != nil {
		if customfield.AnyEmpty(data.FindOneBy.Roles) {
			resp.Diagnostics.Append(findone.Check(
				ctx,
				req.Config,
				"find_one_by",
				0,
				"anthropic_organization_user",
				"user_id",
			)...)
			return
		}

		params, diags := data.toListParams(ctx)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		matches := 0
		page, err := d.client.Organization.Users.List(ctx, params)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}

		for page != nil {
			env := OrganizationUsersDataListDataSourceEnvelope{}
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
				data.UserID = ts[0].ID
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
			"anthropic_organization_user",
			"user_id",
		)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	var bytes []byte
	_, err := d.client.Organization.Users.Get(
		ctx,
		data.UserID.ValueString(),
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
	data.ID = data.UserID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
