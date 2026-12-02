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
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*FederationIssuersDataSource)(nil)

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
				CustomType:  customfield.NewNestedObjectListType[FederationIssuersItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Tagged ID of the federation issuer.",
							Computed:    true,
						},
						"archived_at": schema.StringAttribute{
							Description: "If set, all rules referencing this issuer reject token exchange.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"archived_by_actor_id": schema.StringAttribute{
							Description: "Tagged ID (`user_`/`svac_`) of the actor that archived this issuer.",
							Computed:    true,
						},
						"check_jti": schema.BoolAttribute{
							Description: "Whether the jwt-bearer exchange enforces JTI single-use (replay protection) for tokens from this issuer. Applies only to assertions carrying a `jti` claim; tokens without one are accepted without single-use enforcement.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "When this issuer was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"created_by_actor_id": schema.StringAttribute{
							Description: "Tagged ID (`user_`/`svac_`) of the actor that created this issuer.",
							Computed:    true,
						},
						"issuer_url": schema.StringAttribute{
							Description: "The `iss` claim value. Incoming JWTs must match exactly.",
							Computed:    true,
						},
						"jwks": schema.SingleNestedAttribute{
							Description: "How signing keys are obtained for signature verification.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[FederationIssuersJWKSDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"discovery": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("explicit_url"), path.MatchRelative().AtParent().AtName("inline")),
									},
									CustomType: customfield.NewNestedObjectType[FederationIssuersJWKSDataSourceModelDiscovery](ctx),
									Attributes: map[string]schema.Attribute{
										"ca_cert_pem": schema.StringAttribute{
											Description: "Optional custom CA (PEM) for TLS verification of the JWKS fetch.",
											Computed:    true,
										},
										"discovery_base": schema.StringAttribute{
											Description: "Set when the discovery URL differs from `issuer_url`.",
											Computed:    true,
										},
									},
								},
								"explicit_url": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
									},
									CustomType: customfield.NewNestedObjectType[FederationIssuersJWKSDataSourceModelExplicitURL](ctx),
									Attributes: map[string]schema.Attribute{
										"url": schema.StringAttribute{
											Description: "JWKS endpoint.",
											Computed:    true,
										},
										"ca_cert_pem": schema.StringAttribute{
											Description: "Optional custom CA (PEM) for TLS verification of the JWKS fetch.",
											Computed:    true,
										},
									},
								},
								"inline": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("keys")),
									},
									CustomType: customfield.NewNestedObjectType[FederationIssuersJWKSDataSourceModelInline](ctx),
									Attributes: map[string]schema.Attribute{
										"keys": schema.StringAttribute{
											Description: "Inline JWK objects.",
											Computed:    true,
											CustomType:  jsontypes.NormalizedType{},
										},
									},
								},
							},
						},
						"jwks_polling_disabled_at": schema.StringAttribute{
							Description: "If set, Anthropic's JWKS poller has paused polling for this issuer after repeated fetch failures. Re-enable by sending `jwks_polling_disabled: false` via the issuer update endpoint (POST) once the upstream JWKS endpoint is fixed. An OAuth caller cannot send this when the issuer backs a rule with any scope other than `workspace:developer` or `workspace:inference`; use a Console session.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"max_jwt_lifetime_seconds": schema.Int64Attribute{
							Description: "Maximum allowed iat→exp spread for assertions from this issuer (1-176400 seconds, i.e. up to 49h). Assertions must carry both `iat` and `exp`; a missing `iat` is rejected.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Admin-chosen slug identifier.",
							Computed:    true,
						},
						"poll_status": schema.SingleNestedAttribute{
							Description: "Live state of Anthropic's JWKS polling for this issuer. Populated on both single-issuer retrieval and list responses, including archived issuers. Typically null for inline-key issuers (no polling), or when poll status is temporarily unavailable or polling has not started yet.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[FederationIssuersPollStatusDataSourceModel](ctx),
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
						},
						"updated_at": schema.StringAttribute{
							Description: "When this issuer was last updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"updated_by_actor_id": schema.StringAttribute{
							Description: "Tagged ID (`user_`/`svac_`) of the actor that last updated this issuer.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *FederationIssuersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *FederationIssuersDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
