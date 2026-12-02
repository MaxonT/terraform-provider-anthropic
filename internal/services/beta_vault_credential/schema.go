// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaVaultCredentialResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A credential stored in a vault. Sensitive fields are never returned in responses.\n\nWrite-only arguments are never stored in Terraform state or shown in plan output, and setting one needs Terraform 1.11 or later. Terraform cannot see when a write-only value changes, so to send a new value, also change the argument's `_wo_version` companion.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The unique ID of the credential (`vcrd_...`).",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"vault_id": schema.StringAttribute{
				Description:   "Identifier of the vault to create the credential in.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"auth": schema.SingleNestedAttribute{
				Description: "Authentication configuration for the credential.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"mcp_oauth": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("access_token_wo"), path.MatchRelative().AtName("mcp_server_url")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("static_bearer"), path.MatchRelative().AtParent().AtName("environment_variable")),
						},
						Attributes: map[string]schema.Attribute{
							"access_token_wo": schema.StringAttribute{
								Description: "The OAuth access token to send to the MCP server.",
								Optional:    true,
								Sensitive:   true,
								WriteOnly:   true,
							},
							"mcp_server_url": schema.StringAttribute{
								Description:   "URL of the MCP server this credential authenticates against.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
								Optional:      true,
								Sensitive:     true,
								CustomType:    customfield.URLStringType{},
								PlanModifiers: []planmodifier.String{customfield.KeepNormalizedString[customfield.URLNormalizer](), stringplanmodifier.RequiresReplace()},
							},
							"expires_at": schema.StringAttribute{
								Description: "When `access_token_wo` expires, in RFC 3339.\n\nMust be in the future.",
								Computed:    true,
								Optional:    true,
								CustomType:  timetypes.RFC3339Type{},
							},
							"refresh": schema.SingleNestedAttribute{
								Description: "Refresh token configuration, if the credential supports token refresh.\nCannot be added or removed in place: configuring or removing it replaces (destroys and re-creates) the resource.",
								Optional:    true,
								Attributes: map[string]schema.Attribute{
									"client_id": schema.StringAttribute{
										Description:   "The OAuth client ID to use when refreshing the access token. It can't be changed after the credential is created.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
										Required:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
									"refresh_token_wo": schema.StringAttribute{
										Description: "The OAuth refresh token that the API uses to get a new access token when the current one expires.",
										Required:    true,
										Sensitive:   true,
										WriteOnly:   true,
									},
									"token_endpoint": schema.StringAttribute{
										Description:   "Token endpoint URL used to refresh the access token.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
										Required:      true,
										Sensitive:     true,
										CustomType:    customfield.URLStringType{},
										PlanModifiers: []planmodifier.String{customfield.KeepNormalizedString[customfield.URLNormalizer](), stringplanmodifier.RequiresReplace()},
									},
									"token_endpoint_auth": schema.SingleNestedAttribute{
										Required: true,
										Attributes: map[string]schema.Attribute{
											"none": schema.SingleNestedAttribute{
												Description: "Cannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
												Optional:    true,
												Validators: []validator.Object{
													objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("client_secret_basic"), path.MatchRelative().AtParent().AtName("client_secret_post")),
												},
												Attributes:    map[string]schema.Attribute{},
												PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplace()},
											},
											"client_secret_basic": schema.SingleNestedAttribute{
												Description: "Cannot be added or removed in place: configuring or removing it replaces (destroys and re-creates) the resource.",
												Optional:    true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("client_secret_wo")),
												},
												Attributes: map[string]schema.Attribute{
													"client_secret_wo": schema.StringAttribute{
														Description: "The OAuth client secret, sent to `token_endpoint` with HTTP Basic authentication.",
														Optional:    true,
														Sensitive:   true,
														WriteOnly:   true,
													},
													"client_secret_wo_version": schema.Int64Attribute{
														Description: "Terraform never stores `client_secret_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `client_secret_wo` changes: a change sends the configured `client_secret_wo` to the API in place. It is not sent to the API itself.",
														Optional:    true,
													},
												},
												PlanModifiers: []planmodifier.Object{customfield.RequiresReplaceIfPresenceChanged()},
											},
											"client_secret_post": schema.SingleNestedAttribute{
												Description: "Cannot be added or removed in place: configuring or removing it replaces (destroys and re-creates) the resource.",
												Optional:    true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("client_secret_wo")),
												},
												Attributes: map[string]schema.Attribute{
													"client_secret_wo": schema.StringAttribute{
														Description: "The OAuth client secret, sent to `token_endpoint` in the POST body.",
														Optional:    true,
														Sensitive:   true,
														WriteOnly:   true,
													},
													"client_secret_wo_version": schema.Int64Attribute{
														Description: "Terraform never stores `client_secret_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `client_secret_wo` changes: a change sends the configured `client_secret_wo` to the API in place. It is not sent to the API itself.",
														Optional:    true,
													},
												},
												PlanModifiers: []planmodifier.Object{customfield.RequiresReplaceIfPresenceChanged()},
											},
										},
									},
									"resource": schema.StringAttribute{
										Description:   "OAuth resource indicator.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
										Optional:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
									"scope": schema.StringAttribute{
										Description: "OAuth scope for the refresh request.",
										Computed:    true,
										Optional:    true,
									},
									"refresh_token_wo_version": schema.Int64Attribute{
										Description: "Terraform never stores `refresh_token_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `refresh_token_wo` changes: a change sends the configured `refresh_token_wo` to the API in place. It is not sent to the API itself.",
										Optional:    true,
									},
								},
								PlanModifiers: []planmodifier.Object{customfield.RequiresReplaceIfPresenceChanged()},
							},
							"access_token_wo_version": schema.Int64Attribute{
								Description: "Terraform never stores `access_token_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `access_token_wo` changes: a change sends the configured `access_token_wo` to the API in place. It is not sent to the API itself.",
								Optional:    true,
							},
						},
					},
					"static_bearer": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("token_wo"), path.MatchRelative().AtName("mcp_server_url")),
						},
						Attributes: map[string]schema.Attribute{
							"token_wo": schema.StringAttribute{
								Description: "The static bearer token to send to the MCP server, such as an API key or personal access token.",
								Optional:    true,
								Sensitive:   true,
								WriteOnly:   true,
							},
							"mcp_server_url": schema.StringAttribute{
								Description:   "URL of the MCP server this credential authenticates against.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
								Optional:      true,
								Sensitive:     true,
								CustomType:    customfield.URLStringType{},
								PlanModifiers: []planmodifier.String{customfield.KeepNormalizedString[customfield.URLNormalizer](), stringplanmodifier.RequiresReplace()},
							},
							"token_wo_version": schema.Int64Attribute{
								Description: "Terraform never stores `token_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `token_wo` changes: a change sends the configured `token_wo` to the API in place. It is not sent to the API itself.",
								Optional:    true,
							},
						},
					},
					"environment_variable": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(
								path.MatchRelative().AtName("networking"),
								path.MatchRelative().AtName("secret_name"),
								path.MatchRelative().AtName("secret_value_wo"),
							),
						},
						Attributes: map[string]schema.Attribute{
							"networking": schema.SingleNestedAttribute{
								Description: "Outbound hosts the secret value is substituted on.",
								Optional:    true,
								Attributes: map[string]schema.Attribute{
									"unrestricted": schema.SingleNestedAttribute{
										Optional: true,
										Validators: []validator.Object{
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("limited")),
										},
										Attributes: map[string]schema.Attribute{},
									},
									"limited": schema.SingleNestedAttribute{
										Optional: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("allowed_hosts")),
										},
										Attributes: map[string]schema.Attribute{
											"allowed_hosts": schema.ListAttribute{
												Description: "The destination hosts of the outbound requests that the credential's secret is substituted into.\n\nEach entry is a bare hostname (`api.example.com`), an IPv4 address (`192.0.2.1`), or a `*.` wildcard (`*.example.com`). URLs, ports, paths, and IPv6 addresses aren't accepted. The list can have up to 16 entries.",
												Optional:    true,
												CustomType:  customfield.NewListType[types.String](ctx),
												ElementType: types.StringType,
											},
										},
									},
								},
							},
							"secret_name": schema.StringAttribute{
								Description:   "Name of the environment variable. Immutable after create.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
								Optional:      true,
								PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
							},
							"secret_value_wo": schema.StringAttribute{
								Description: "The secret to substitute into the agent's outbound requests. It's write-only and never returned in responses.",
								Optional:    true,
								Sensitive:   true,
								WriteOnly:   true,
							},
							"injection_location": schema.SingleNestedAttribute{
								Description: "Where in the outbound request the secret value may be substituted.",
								Computed:    true,
								Optional:    true,
								CustomType:  customfield.NewNestedObjectType[BetaVaultCredentialAuthEnvironmentVariableInjectionLocationModel](ctx),
								Attributes: map[string]schema.Attribute{
									"body": schema.BoolAttribute{
										Description: "Substitute when the placeholder appears in the request body. Defaults to `false` when `header` is `true`.",
										Computed:    true,
										Optional:    true,
									},
									"header": schema.BoolAttribute{
										Description: "Substitute when the placeholder appears in a request header value. Defaults to `false` when `body` is `true`.",
										Computed:    true,
										Optional:    true,
									},
								},
							},
							"secret_value_wo_version": schema.Int64Attribute{
								Description: "Terraform never stores `secret_value_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `secret_value_wo` changes: a change sends the configured `secret_value_wo` to the API in place. It is not sent to the API itself.",
								Optional:    true,
							},
						},
					},
				},
			},
			"metadata": schema.MapAttribute{
				Description: "Arbitrary key-value metadata to attach to the credential. Maximum 16 pairs, keys up to 64 chars, values up to 512 chars.",
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"display_name": schema.StringAttribute{
				Description:   "Human-readable name for the credential. Up to 255 characters.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description:   "When the credential was archived. Null if not archived.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "A timestamp in RFC 3339 format",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "A timestamp in RFC 3339 format",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaVaultCredentialResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaVaultCredentialResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
