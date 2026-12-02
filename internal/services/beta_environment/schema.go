// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaEnvironmentResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Unified Environment resource for both cloud and self-hosted environments.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Environment identifier (e.g., 'env_...')",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name for the environment",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "Optional description of the environment",
				Optional:    true,
			},
			"metadata": schema.MapAttribute{
				Description: "User-provided metadata key-value pairs",
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"scope": schema.StringAttribute{
				Description: "The visibility scope for this environment. 'organization' makes the environment visible to all accounts. 'account' restricts visibility to the owning account only. API organizations support only 'organization'; 'account' is rejected. If not specified, defaults based on organization type.\nAvailable values: \"organization\", \"account\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("organization", "account"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"config": schema.SingleNestedAttribute{
				Description: "Environment configuration",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigModel](ctx),
				Attributes: map[string]schema.Attribute{
					"cloud": schema.SingleNestedAttribute{
						Description: "Environment type",
						Optional:    true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("self_hosted")),
						},
						Attributes: map[string]schema.Attribute{
							"networking": schema.SingleNestedAttribute{
								Description: "Network configuration policy. Omit on update to preserve the existing value.",
								Computed:    true,
								Optional:    true,
								CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigCloudNetworkingModel](ctx),
								Attributes: map[string]schema.Attribute{
									"unrestricted": schema.SingleNestedAttribute{
										Description: "Network policy type",
										Optional:    true,
										Validators: []validator.Object{
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("limited")),
										},
										Attributes: map[string]schema.Attribute{},
									},
									"limited": schema.SingleNestedAttribute{
										Description: "Network policy type",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"allow_mcp_servers": schema.BoolAttribute{
												Description: "Permits outbound access to MCP server endpoints configured on the agent, beyond those listed in the `allowed_hosts` array. Defaults to `false`.",
												Computed:    true,
												Optional:    true,
											},
											"allow_package_managers": schema.BoolAttribute{
												Description: "Permits outbound access to public package registries (PyPI, npm, etc.) beyond those listed in the `allowed_hosts` array. Defaults to `false` on creation. Must be `true` when `packages` are specified.",
												Computed:    true,
												Optional:    true,
											},
											"allowed_hosts": schema.ListAttribute{
												Description: "Specifies domains the container can reach.",
												Computed:    true,
												Optional:    true,
												CustomType:  customfield.NewListType[customfield.CaseInsensitiveString](ctx),
												ElementType: customfield.CaseInsensitiveStringType{},
											},
										},
									},
								},
							},
							"packages": schema.SingleNestedAttribute{
								Description: "Package manager configuration. Under `limited` networking, requires `networking.allow_package_managers` to be `true`. Omit on update to preserve the existing value.",
								Computed:    true,
								Optional:    true,
								CustomType:  customfield.NewNestedObjectType[BetaEnvironmentConfigCloudPackagesModel](ctx),
								Attributes: map[string]schema.Attribute{
									"apt": schema.ListAttribute{
										Description: "Ubuntu/Debian packages to install",
										Computed:    true,
										Optional:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"cargo": schema.ListAttribute{
										Description: "Rust packages to install",
										Computed:    true,
										Optional:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"gem": schema.ListAttribute{
										Description: "Ruby packages to install",
										Computed:    true,
										Optional:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"go": schema.ListAttribute{
										Description: "Go packages to install",
										Computed:    true,
										Optional:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"npm": schema.ListAttribute{
										Description: "Node.js packages to install",
										Computed:    true,
										Optional:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"pip": schema.ListAttribute{
										Description: "Python packages to install",
										Computed:    true,
										Optional:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"type": schema.StringAttribute{
										Description: "Package configuration type\nAvailable values: \"packages\".",
										Computed:    true,
										Optional:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive("packages"),
										},
										Default: stringdefault.StaticString("packages"),
									},
								},
							},
						},
					},
					"self_hosted": schema.SingleNestedAttribute{
						Description: "Environment type",
						Optional:    true,
						Attributes:  map[string]schema.Attribute{},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"deletion_protection": protection.Attribute(),
			"archived_at": schema.StringAttribute{
				Description:   "RFC 3339 timestamp when environment was archived, or null if not archived",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "RFC 3339 timestamp when environment was created",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "RFC 3339 timestamp when environment was last updated",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaEnvironmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaEnvironmentResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
