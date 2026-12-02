// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*ServiceAccountsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"include_archived": schema.BoolAttribute{
				Description: "Include archived resources. Defaults to false.",
				Computed:    true,
				Optional:    true,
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
				CustomType:  customfield.NewNestedObjectListType[ServiceAccountsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Tagged ID of the service account.",
							Computed:    true,
						},
						"archived_at": schema.StringAttribute{
							Description: "If set, this service account is archived.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"archived_by_actor_id": schema.StringAttribute{
							Description: "Tagged ID (`user_`/`svac_`) of the actor that archived this service account.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "When this service account was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"created_by_actor_id": schema.StringAttribute{
							Description: "Tagged ID (`user_`/`svac_`) of the actor that created this service account.",
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: "Optional free-text description.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Admin-chosen slug identifier.",
							Computed:    true,
						},
						"organization_role": schema.StringAttribute{
							Description: "Org-level role. A federation rule may only be created or retargeted to grant `org:admin` scope when this is `admin`. A rule granting `org:admin` whose target is later demoted to `developer` is rejected at token exchange. Rules granting `org:admin` are managed in the Console.\nAvailable values: \"admin\", \"developer\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("admin", "developer"),
							},
						},
						"updated_at": schema.StringAttribute{
							Description: "When this service account was last updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"updated_by_actor_id": schema.StringAttribute{
							Description: "Tagged ID (`user_`/`svac_`) of the actor that last updated this service account.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *ServiceAccountsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *ServiceAccountsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
