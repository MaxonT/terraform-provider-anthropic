// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaEnvironmentDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Unified Environment resource for both cloud and self-hosted environments.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"environment_id": schema.StringAttribute{
				Required: true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description: "RFC 3339 timestamp when environment was archived, or null if not archived",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "RFC 3339 timestamp when environment was created",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "User-provided description for the environment; null when unset",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name for the environment",
				Computed:    true,
			},
			"scope": schema.StringAttribute{
				Description: "The visibility scope for this environment. 'organization' means visible to all accounts. 'account' means visible only to the owning account.\nAvailable values: \"organization\", \"account\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("organization", "account"),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: "RFC 3339 timestamp when environment was last updated",
				Computed:    true,
			},
			"metadata": schema.MapAttribute{
				Description: "User-provided metadata key-value pairs",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"config": schema.SingleNestedAttribute{
				Description: "Environment configuration (either Anthropic Cloud or self-hosted)",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"cloud": schema.SingleNestedAttribute{
						Description: "Environment type",
						Computed:    true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("self_hosted")),
						},
						CustomType: customfield.NewNestedObjectType[BetaEnvironmentConfigDataSourceModelCloud](ctx),
						Attributes: map[string]schema.Attribute{
							"networking": schema.SingleNestedAttribute{
								Description: "Network configuration policy.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigCloudNetworkingDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"unrestricted": schema.SingleNestedAttribute{
										Description: "Network policy type",
										Computed:    true,
										Validators: []validator.Object{
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("limited")),
										},
										CustomType: customfield.NewNestedObjectType[BetaEnvironmentConfigCloudNetworkingDataSourceModelUnrestricted](ctx),
										Attributes: map[string]schema.Attribute{},
									},
									"limited": schema.SingleNestedAttribute{
										Description: "Network policy type",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigCloudNetworkingDataSourceModelLimited](ctx),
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
								CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigCloudPackagesDataSourceModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigDataSourceModelSelfHosted](ctx),
						Attributes:  map[string]schema.Attribute{},
					},
				},
			},
		},
	}
}

func (d *BetaEnvironmentDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaEnvironmentDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
