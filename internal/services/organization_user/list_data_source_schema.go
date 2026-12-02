// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package organization_user

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*OrganizationUsersDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"email": schema.StringAttribute{
				Description: "Filter by user email.",
				Optional:    true,
			},
			"roles": schema.ListAttribute{
				Description: "Filter to items whose `role` equals one of the supplied values. Repeatable; values are OR'ed together.\n\nAccepted values depend on the organization type: Console and API organizations accept `user`, `developer`, `billing`, `admin`, and `claude_code_user`; Claude Enterprise organizations accept `user`, `owner`, `primary_owner`, `membership_admin`, and `managed`.\nAn empty list matches nothing.",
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
				CustomType:  customfield.NewNestedObjectListType[OrganizationUsersItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "ID of the User.",
							Computed:    true,
						},
						"added_at": schema.StringAttribute{
							Description: "RFC 3339 datetime string indicating when the User joined the Organization.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"email": schema.StringAttribute{
							Description: "Email of the User.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Name of the User.",
							Computed:    true,
						},
						"role": schema.StringAttribute{
							Description: "Organization role of the User.\nAvailable values: \"admin\", \"billing\", \"claude_code_user\", \"developer\", \"managed\", \"membership_admin\", \"owner\", \"primary_owner\", \"user\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"admin",
									"billing",
									"claude_code_user",
									"developer",
									"managed",
									"membership_admin",
									"owner",
									"primary_owner",
									"user",
								),
							},
						},
					},
				},
			},
		},
	}
}

func (d *OrganizationUsersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *OrganizationUsersDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
