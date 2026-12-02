// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_organization_webhook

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

var _ datasource.DataSourceWithConfigValidators = (*BetaOrganizationWebhooksDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"order": schema.StringAttribute{
				Description: "Sort order by `created_at`. Defaults to `desc`, newest first.\nAvailable values: \"asc\", \"desc\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("asc", "desc"),
				},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `webhooks-2026-10-07` (always sent) and the provider's `betas`.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaOrganizationWebhooksItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "ID of the webhook endpoint.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "When the endpoint was created, in RFC 3339 format.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"description": schema.StringAttribute{
							Description: "Notes about the endpoint. An empty string when none were given.",
							Computed:    true,
						},
						"disabled_reason": schema.StringAttribute{
							Description: "Why Anthropic disabled the endpoint automatically. An empty string when the endpoint is enabled, or when you disabled it.",
							Computed:    true,
						},
						"enabled_events": schema.SetAttribute{
							Description: "The event types delivered to the endpoint.",
							Computed:    true,
							CustomType:  customfield.NewSetType[types.String](ctx),
							ElementType: types.StringType,
						},
						"name": schema.StringAttribute{
							Description: "A short label for the endpoint. An empty string when none was given.",
							Computed:    true,
						},
						"state": schema.StringAttribute{
							Description: "Whether deliveries are sent to the endpoint.\n\nTerraform does not change `state`. To disable an endpoint, or to enable it again after the API disables it (`disabled_reason` says why), use the API.\nAvailable values: \"disabled\", \"enabled\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("disabled", "enabled"),
							},
						},
						"updated_at": schema.StringAttribute{
							Description: "When the endpoint was last changed, in RFC 3339 format.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"url": schema.StringAttribute{
							Description: "The HTTPS URL that deliveries are sent to.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *BetaOrganizationWebhooksDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaOrganizationWebhooksDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
