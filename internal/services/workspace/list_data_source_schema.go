// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/customvalidator"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*WorkspacesDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Description: "Only the Workspaces with these IDs, at most 100. `include_archived` and `include_default` still apply, and IDs of Workspaces the caller can't list are left out.\nAn empty list matches nothing.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"include_archived": schema.BoolAttribute{
				Description: "Whether to include Workspaces that have been archived in the response",
				Computed:    true,
				Optional:    true,
			},
			"include_default": schema.BoolAttribute{
				Description: "Whether to include the organization's default Workspace in the response",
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
				CustomType:  customfield.NewNestedObjectListType[WorkspacesItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "ID of the Workspace.",
							Computed:    true,
						},
						"archived_at": schema.StringAttribute{
							Description: "RFC 3339 datetime string indicating when the Workspace was archived, or `null` if the Workspace is not archived.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"compartment_id": schema.StringAttribute{
							Description: "Identifier for this Workspace's encryption compartment. When you configure an\nAWS KMS customer-managed encryption key (CMEK) that isn't bound to a user\nprofile, reference this value in your KMS key-policy condition so the key is\nscoped to this compartment. On GCP and Azure, Anthropic enforces the compartment\nbinding automatically; you do not need to reference this value in your key\nconfiguration. See the CMEK integration guide for the required key\nconfiguration; unless your organization is on Claude Platform on AWS, it\nincludes a separate value used during key validation. On Claude Platform on AWS\nthere is no separate validation value: your organization's own key is validated\nagainst this Workspace's own value when it is attached, so if its key policy\nuses the compartment condition, add this value to it before attaching the key.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "RFC 3339 datetime string indicating when the Workspace was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"data_residency": schema.SingleNestedAttribute{
							Description: "Data residency configuration.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WorkspacesDataResidencyDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"allowed_inference_geos": schema.ListAttribute{
									Description: "Permitted inference geo values. 'unrestricted' means all geos are allowed.\nHere the API value \"unrestricted\" is the one-element list `[\"unrestricted\"]`.",
									Computed:    true,
									Validators: []validator.List{
										listvalidator.ValueStringsAre(
											stringvalidator.OneOfCaseInsensitive(
												"global",
												"us",
												"unrestricted",
											),
										),
										customvalidator.SoleElement("unrestricted"),
									},
									CustomType:  customfield.NewListType[types.String](ctx),
									ElementType: types.StringType,
								},
								"default_inference_geo": schema.StringAttribute{
									Description: "Default inference geo applied when requests omit the parameter.\nAvailable values: \"global\", \"us\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("global", "us"),
									},
								},
								"workspace_geo": schema.StringAttribute{
									Description: "Geographic region for workspace data storage. Immutable after creation.\nAvailable values: \"us\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("us"),
									},
								},
							},
						},
						"display_color": schema.StringAttribute{
							Description: "Hex color code representing the Workspace in the Anthropic Console.",
							Computed:    true,
						},
						"external_key_id": schema.StringAttribute{
							Description: "ID of the customer-managed encryption key (CMEK) configuration to use for this\nWorkspace. Setting this field requires CMEK to be enabled for your\norganization. When set, data stored for this Workspace is encrypted with the\nreferenced key. Create key configurations with the External Keys API. On\nClaude Platform on AWS the value for an AWS KMS key is the key's ARN, and your\norganization's own key must be a single-Region key in the same Region as the\nWorkspace. If that key is outside the Workspace's AWS account, it can be attached\nonly by updating an active Workspace. On that platform the key is validated\nagainst this Workspace when it is attached, so a key-policy problem is reported\nas an error on this request. This field is write-once: once a key is attached to\na Workspace it cannot be detached or replaced. To rotate key material, rotate\nthe underlying key on your cloud KMS; the `external_key_id` stays the same.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Name of the Workspace.",
							Computed:    true,
						},
						"tags": schema.MapAttribute{
							Description: "User-defined tags as string key-value pairs. Keys may not begin with `anthropic`.",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"user_profile_id": schema.StringAttribute{
							Description: "ID of the user profile attached to the Workspace, or null if it has none. Every inference request through a Workspace that has a user profile must name that profile.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *WorkspacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *WorkspacesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
