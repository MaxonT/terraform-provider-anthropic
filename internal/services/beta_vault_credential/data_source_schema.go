// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaVaultCredentialDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A credential stored in a vault. Sensitive fields are never returned in responses.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Unique identifier of the credential to retrieve.",
				Computed:    true,
			},
			"credential_id": schema.StringAttribute{
				Description: "Unique identifier of the credential to retrieve.",
				Required:    true,
			},
			"vault_id": schema.StringAttribute{
				Description: "Identifier of the vault containing the credential.",
				Required:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description: "When the credential was archived. Null if not archived.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at": schema.StringAttribute{
				Description: "A timestamp in RFC 3339 format",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"display_name": schema.StringAttribute{
				Description: "Human-readable name for the credential.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "A timestamp in RFC 3339 format",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"metadata": schema.MapAttribute{
				Description: "Arbitrary key-value metadata attached to the credential.",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"auth": schema.SingleNestedAttribute{
				Description: "Authentication configuration for this credential.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaVaultCredentialAuthDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"mcp_oauth": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("mcp_server_url")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("static_bearer"), path.MatchRelative().AtParent().AtName("environment_variable")),
						},
						CustomType: customfield.NewNestedObjectType[BetaVaultCredentialAuthDataSourceModelMCPOAuth](ctx),
						Attributes: map[string]schema.Attribute{
							"mcp_server_url": schema.StringAttribute{
								Description: "URL of the MCP server this credential authenticates against.",
								Computed:    true,
								Sensitive:   true,
								CustomType:  customfield.URLStringType{},
							},
							"expires_at": schema.StringAttribute{
								Description: "When the credential's access token expires, in RFC 3339. Absent if the expiry isn't known.",
								Computed:    true,
								CustomType:  timetypes.RFC3339Type{},
							},
							"refresh": schema.SingleNestedAttribute{
								Description: "Refresh token configuration, if the credential supports token refresh.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[BetaVaultCredentialAuthMCPOAuthRefreshDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"client_id": schema.StringAttribute{
										Description: "The OAuth client ID used when refreshing the access token.",
										Computed:    true,
									},
									"token_endpoint": schema.StringAttribute{
										Description: "Token endpoint URL used to refresh the access token.",
										Computed:    true,
										Sensitive:   true,
										CustomType:  customfield.URLStringType{},
									},
									"token_endpoint_auth": schema.StringAttribute{
										Description: `Available values: "none", "client_secret_basic", "client_secret_post".`,
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive(
												"none",
												"client_secret_basic",
												"client_secret_post",
											),
										},
									},
									"resource": schema.StringAttribute{
										Description: "OAuth resource indicator.",
										Computed:    true,
									},
									"scope": schema.StringAttribute{
										Description: "OAuth scope for the refresh request.",
										Computed:    true,
									},
								},
							},
						},
					},
					"static_bearer": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("mcp_server_url")),
						},
						CustomType: customfield.NewNestedObjectType[BetaVaultCredentialAuthDataSourceModelStaticBearer](ctx),
						Attributes: map[string]schema.Attribute{
							"mcp_server_url": schema.StringAttribute{
								Description: "URL of the MCP server this credential authenticates against.",
								Computed:    true,
								Sensitive:   true,
								CustomType:  customfield.URLStringType{},
							},
						},
					},
					"environment_variable": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(
								path.MatchRelative().AtName("injection_location"),
								path.MatchRelative().AtName("networking"),
								path.MatchRelative().AtName("secret_name"),
							),
						},
						CustomType: customfield.NewNestedObjectType[BetaVaultCredentialAuthDataSourceModelEnvironmentVariable](ctx),
						Attributes: map[string]schema.Attribute{
							"injection_location": schema.SingleNestedAttribute{
								Description: "Where in the outbound request the secret value is substituted.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[BetaVaultCredentialAuthEnvironmentVariableInjectionLocationDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"body": schema.BoolAttribute{
										Description: "Whether the placeholder is substituted in the request body.",
										Computed:    true,
									},
									"header": schema.BoolAttribute{
										Description: "Whether the placeholder is substituted in request header values.",
										Computed:    true,
									},
								},
							},
							"networking": schema.SingleNestedAttribute{
								Description: "Outbound hosts the secret value is substituted on.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[BetaVaultCredentialAuthEnvironmentVariableNetworkingDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"unrestricted": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("limited")),
										},
										CustomType: customfield.NewNestedObjectType[BetaVaultCredentialAuthEnvironmentVariableNetworkingDataSourceModelUnrestricted](ctx),
										Attributes: map[string]schema.Attribute{},
									},
									"limited": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("allowed_hosts")),
										},
										CustomType: customfield.NewNestedObjectType[BetaVaultCredentialAuthEnvironmentVariableNetworkingDataSourceModelLimited](ctx),
										Attributes: map[string]schema.Attribute{
											"allowed_hosts": schema.ListAttribute{
												Description: "The destination hosts of the outbound requests that the credential's secret is substituted into.\n\nAn entry matches the request host exactly. An entry such as `*.example.com` matches any subdomain of `example.com` but not `example.com` itself.",
												Computed:    true,
												CustomType:  customfield.NewListType[types.String](ctx),
												ElementType: types.StringType,
											},
										},
									},
								},
							},
							"secret_name": schema.StringAttribute{
								Description: "Name of the environment variable.",
								Computed:    true,
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaVaultCredentialDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaVaultCredentialDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
