// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_issuer

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*FederationIssuerResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Registered external OIDC identity provider.\n\nRecords an external IdP the organization trusts for the RFC 7523\njwt-bearer grant. The `issuer_url` must match the JWT `iss` claim exactly.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Tagged ID of the federation issuer.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"issuer_url": schema.StringAttribute{
				Description: "The `iss` claim value to match against.",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "Slug identifier (lowercase, digits, hyphens). Unique within the organization; a duplicate name returns 409.",
				Required:    true,
			},
			"check_jti": schema.BoolAttribute{
				Description:   "Whether the jwt-bearer exchange enforces JTI single-use (replay protection) for tokens from this issuer. Defaults to true. Applies only to assertions carrying a `jti` claim; tokens without one are accepted without single-use enforcement.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"max_jwt_lifetime_seconds": schema.Int64Attribute{
				Description: "Maximum allowed iat→exp spread for assertions from this issuer (1-176400 seconds, i.e. up to 49h). Defaults to 3600 (1h). Assertions must carry both `iat` and `exp`; a missing `iat` is rejected.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(1, 176400),
				},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"jwks": schema.SingleNestedAttribute{
				Description: "How signing keys are obtained. Defaults to OIDC discovery.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[FederationIssuerJWKSModel](ctx),
				Attributes: map[string]schema.Attribute{
					"discovery": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("explicit_url"), path.MatchRelative().AtParent().AtName("inline")),
						},
						Attributes: map[string]schema.Attribute{
							"ca_cert_pem": schema.StringAttribute{
								Description: "Optional custom CA (PEM) for TLS verification of the JWKS fetch.",
								Optional:    true,
							},
							"discovery_base": schema.StringAttribute{
								Description: "Set when the discovery URL differs from `issuer_url`.",
								Optional:    true,
							},
						},
					},
					"explicit_url": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
						},
						Attributes: map[string]schema.Attribute{
							"url": schema.StringAttribute{
								Description: "JWKS endpoint.",
								Optional:    true,
							},
							"ca_cert_pem": schema.StringAttribute{
								Description: "Optional custom CA (PEM) for TLS verification of the JWKS fetch.",
								Optional:    true,
							},
						},
					},
					"inline": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("keys")),
						},
						Attributes: map[string]schema.Attribute{
							"keys": schema.StringAttribute{
								Description: "Inline JWK objects.",
								Optional:    true,
								CustomType:  jsontypes.NormalizedType{},
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"deletion_protection": protection.Attribute(),
			"archived_at": schema.StringAttribute{
				Description:   "If set, all rules referencing this issuer reject token exchange.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"archived_by_actor_id": schema.StringAttribute{
				Description:   "Tagged ID (`user_`/`svac_`) of the actor that archived this issuer.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "When this issuer was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_by_actor_id": schema.StringAttribute{
				Description:   "Tagged ID (`user_`/`svac_`) of the actor that created this issuer.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"jwks_polling_disabled_at": schema.StringAttribute{
				Description:   "If set, Anthropic's JWKS poller has paused polling for this issuer after repeated fetch failures. Re-enable by sending `jwks_polling_disabled: false` via the issuer update endpoint (POST) once the upstream JWKS endpoint is fixed. An OAuth caller cannot send this when the issuer backs a rule with any scope other than `workspace:developer` or `workspace:inference`; use a Console session.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "When this issuer was last updated.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_by_actor_id": schema.StringAttribute{
				Description:   "Tagged ID (`user_`/`svac_`) of the actor that last updated this issuer.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"poll_status": schema.SingleNestedAttribute{
				Description: "Live state of Anthropic's JWKS polling for this issuer. Populated on both single-issuer retrieval and list responses, including archived issuers. Typically null for inline-key issuers (no polling), or when poll status is temporarily unavailable or polling has not started yet.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[FederationIssuerPollStatusModel](ctx),
				Attributes: map[string]schema.Attribute{
					"consecutive_failures": schema.Int64Attribute{
						Description: "Consecutive fetch failures since the last success.",
						Computed:    true,
					},
					"last_fetched_at": schema.StringAttribute{
						Description: "When the last successful fetch completed.",
						Computed:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"next_poll_at": schema.StringAttribute{
						Description: "When the next fetch is scheduled. Null if paused.",
						Computed:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *FederationIssuerResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *FederationIssuerResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
