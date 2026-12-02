// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaEnvironmentsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"include_archived": schema.BoolAttribute{
				Description: "Include archived environments in the response",
				Computed:    true,
				Optional:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaEnvironmentsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Environment identifier (e.g., 'env_...')",
							Computed:    true,
						},
						"archived_at": schema.StringAttribute{
							Description: "RFC 3339 timestamp when environment was archived, or null if not archived",
							Computed:    true,
						},
						"config": schema.SingleNestedAttribute{
							Description: "Environment configuration (either Anthropic Cloud or self-hosted)",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaEnvironmentsConfigDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"cloud": schema.SingleNestedAttribute{
									Description: "Environment type",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("self_hosted")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEnvironmentsConfigDataSourceModelCloud](ctx),
									Attributes: map[string]schema.Attribute{
										"networking": schema.SingleNestedAttribute{
											Description: "Network configuration policy.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaEnvironmentsConfigCloudNetworkingDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"unrestricted": schema.SingleNestedAttribute{
													Description: "Network policy type",
													Computed:    true,
													Validators: []validator.Object{
														objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("limited")),
													},
													CustomType: customfield.NewNestedObjectType[BetaEnvironmentsConfigCloudNetworkingDataSourceModelUnrestricted](ctx),
													Attributes: map[string]schema.Attribute{},
												},
												"limited": schema.SingleNestedAttribute{
													Description: "Network policy type",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaEnvironmentsConfigCloudNetworkingDataSourceModelLimited](ctx),
													Attributes: map[string]schema.Attribute{
														"allow_mcp_servers": schema.BoolAttribute{
															Description: "Permits outbound access to MCP server endpoints configured on the agent, beyond those listed in the `allowed_hosts` array.",
															Computed:    true,
														},
														"allow_package_managers": schema.BoolAttribute{
															Description: "Permits outbound access to public package registries (PyPI, npm, etc.) beyond those listed in the `allowed_hosts` array.",
															Computed:    true,
														},
														"allowed_hosts": schema.ListAttribute{
															Description: "Specifies domains the container can reach.",
															Computed:    true,
															CustomType:  customfield.NewListType[customfield.CaseInsensitiveString](ctx),
															ElementType: customfield.CaseInsensitiveStringType{},
														},
													},
												},
											},
										},
										"packages": schema.SingleNestedAttribute{
											Description: "Package manager configuration.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaEnvironmentsConfigCloudPackagesDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"apt": schema.ListAttribute{
													Description: "Ubuntu/Debian packages to install",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"cargo": schema.ListAttribute{
													Description: "Rust packages to install",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"gem": schema.ListAttribute{
													Description: "Ruby packages to install",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"go": schema.ListAttribute{
													Description: "Go packages to install",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"npm": schema.ListAttribute{
													Description: "Node.js packages to install",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"pip": schema.ListAttribute{
													Description: "Python packages to install",
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
												"type": schema.StringAttribute{
													Description: "Package configuration type\nAvailable values: \"packages\".",
													Computed:    true,
													Validators: []validator.String{
														stringvalidator.OneOfCaseInsensitive("packages"),
													},
												},
											},
										},
									},
								},
								"self_hosted": schema.SingleNestedAttribute{
									Description: "Environment type",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaEnvironmentsConfigDataSourceModelSelfHosted](ctx),
									Attributes:  map[string]schema.Attribute{},
								},
							},
						},
						"created_at": schema.StringAttribute{
							Description: "RFC 3339 timestamp when environment was created",
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: "User-provided description for the environment; null when unset",
							Computed:    true,
						},
						"metadata": schema.MapAttribute{
							Description: "User-provided metadata key-value pairs",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"name": schema.StringAttribute{
							Description: "Human-readable name for the environment",
							Computed:    true,
						},
						"updated_at": schema.StringAttribute{
							Description: "RFC 3339 timestamp when environment was last updated",
							Computed:    true,
						},
						"scope": schema.StringAttribute{
							Description: "The visibility scope for this environment. 'organization' means visible to all accounts. 'account' means visible only to the owning account.\nAvailable values: \"organization\", \"account\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("organization", "account"),
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaEnvironmentsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaEnvironmentsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
