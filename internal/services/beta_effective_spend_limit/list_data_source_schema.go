// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_effective_spend_limit

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaEffectiveSpendLimitsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"period": schema.ListAttribute{
				Description: "Restrict the report to these limit periods. Omit to return one row per period each member resolves a spend limit for.\nAn empty list matches nothing.",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"daily",
							"monthly",
							"weekly",
						),
					),
				},
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"user_ids": schema.ListAttribute{
				Description: "Restrict the report to these members, by tagged user ID (`user_...`). At most 100 entries.\nAn empty list matches nothing.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaEffectiveSpendLimitsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"actor": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsActorDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"user_actor": schema.SingleNestedAttribute{
									Description: "Actor type. Always `user_actor`.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(
											path.MatchRelative().AtName("email_address"),
											path.MatchRelative().AtName("name"),
											path.MatchRelative().AtName("user_id"),
										),
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("scoped_api_key_actor")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsActorDataSourceModelUserActor](ctx),
									Attributes: map[string]schema.Attribute{
										"deleted": schema.BoolAttribute{
											Description: "True only when the underlying account has been deleted.",
											Computed:    true,
										},
										"email_address": schema.StringAttribute{
											Description: "The user's email address. Null when the account is unavailable or has been deleted.",
											Computed:    true,
										},
										"name": schema.StringAttribute{
											Description: "The user's current display name. Null when the account is unavailable, has been deleted, or has no name set.",
											Computed:    true,
										},
										"user_id": schema.StringAttribute{
											Description: "Tagged ID of the user.",
											Computed:    true,
										},
									},
								},
								"scoped_api_key_actor": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("scoped_api_key_id")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsActorDataSourceModelScopedAPIKeyActor](ctx),
									Attributes: map[string]schema.Attribute{
										"scoped_api_key_id": schema.StringAttribute{
											Computed: true,
										},
									},
								},
							},
						},
						"amount": schema.StringAttribute{
							Description: "Effective limit amount as a non-negative integer decimal string in the minor unit of `currency` (cents for USD). `null` means no limit applies for this row's `period` — each period resolves independently, so another period may still cap this member.",
							Computed:    true,
						},
						"currency": schema.StringAttribute{
							Description: "ISO 4217 code of the organization's billing currency; the unit for `amount` and `period_to_date_spend`.",
							Computed:    true,
						},
						"period": schema.StringAttribute{
							Description: "Period this row's effective limit and spend are reported for.\nAvailable values: \"daily\", \"monthly\", \"weekly\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"daily",
									"monthly",
									"weekly",
								),
							},
						},
						"period_to_date_spend": schema.StringAttribute{
							Description: "The member's spend so far in the current period, as a non-negative decimal string in the minor unit of `currency` (cents for USD). May carry fractional minor units up to three decimal places (e.g. `\"12050.5\"`) — metered usage is not rounded to whole cents. Reads as `\"0\"` when the spend reading is temporarily unavailable.",
							Computed:    true,
						},
						"scope": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"user": schema.SingleNestedAttribute{
									Description: "Scope type. Always `user` for this scope.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("user_id")),
										objectvalidator.ExactlyOneOf(
											path.MatchRelative().AtParent().AtName("seat_tier"),
											path.MatchRelative().AtParent().AtName("rbac_group"),
											path.MatchRelative().AtParent().AtName("organization_service"),
											path.MatchRelative().AtParent().AtName("organization"),
											path.MatchRelative().AtParent().AtName("workspace"),
											path.MatchRelative().AtParent().AtName("usage_tier"),
										),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModelUser](ctx),
									Attributes: map[string]schema.Attribute{
										"user_id": schema.StringAttribute{
											Description: "Tagged ID of the member the spend limit applies to.",
											Computed:    true,
										},
									},
								},
								"seat_tier": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("seat_tier")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModelSeatTier](ctx),
									Attributes: map[string]schema.Attribute{
										"seat_tier": schema.StringAttribute{
											Computed: true,
										},
									},
								},
								"rbac_group": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("rbac_group_id")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModelRBACGroup](ctx),
									Attributes: map[string]schema.Attribute{
										"rbac_group_id": schema.StringAttribute{
											Computed: true,
										},
									},
								},
								"organization_service": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("service")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModelOrganizationService](ctx),
									Attributes: map[string]schema.Attribute{
										"service": schema.StringAttribute{
											Computed: true,
										},
									},
								},
								"organization": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModelOrganization](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"workspace": schema.SingleNestedAttribute{
									Description: "Scope type. Always `workspace` for this scope.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("workspace_id")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModelWorkspace](ctx),
									Attributes: map[string]schema.Attribute{
										"workspace_id": schema.StringAttribute{
											Description: "Tagged ID of the workspace the spend limit applies to.",
											Computed:    true,
										},
									},
								},
								"usage_tier": schema.SingleNestedAttribute{
									Description: "Scope type. Always `usage_tier` for this scope.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaEffectiveSpendLimitsScopeDataSourceModelUsageTier](ctx),
									Attributes:  map[string]schema.Attribute{},
								},
							},
						},
						"source": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"user": schema.SingleNestedAttribute{
									Description: "Scope type. Always `user` for this scope.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("user_id")),
										objectvalidator.ExactlyOneOf(
											path.MatchRelative().AtParent().AtName("seat_tier"),
											path.MatchRelative().AtParent().AtName("rbac_group"),
											path.MatchRelative().AtParent().AtName("organization_service"),
											path.MatchRelative().AtParent().AtName("organization"),
											path.MatchRelative().AtParent().AtName("workspace"),
											path.MatchRelative().AtParent().AtName("usage_tier"),
										),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModelUser](ctx),
									Attributes: map[string]schema.Attribute{
										"user_id": schema.StringAttribute{
											Description: "Tagged ID of the member the spend limit applies to.",
											Computed:    true,
										},
									},
								},
								"seat_tier": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("seat_tier")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModelSeatTier](ctx),
									Attributes: map[string]schema.Attribute{
										"seat_tier": schema.StringAttribute{
											Computed: true,
										},
									},
								},
								"rbac_group": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("rbac_group_id")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModelRBACGroup](ctx),
									Attributes: map[string]schema.Attribute{
										"rbac_group_id": schema.StringAttribute{
											Computed: true,
										},
									},
								},
								"organization_service": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("service")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModelOrganizationService](ctx),
									Attributes: map[string]schema.Attribute{
										"service": schema.StringAttribute{
											Computed: true,
										},
									},
								},
								"organization": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModelOrganization](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"workspace": schema.SingleNestedAttribute{
									Description: "Scope type. Always `workspace` for this scope.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("workspace_id")),
									},
									CustomType: customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModelWorkspace](ctx),
									Attributes: map[string]schema.Attribute{
										"workspace_id": schema.StringAttribute{
											Description: "Tagged ID of the workspace the spend limit applies to.",
											Computed:    true,
										},
									},
								},
								"usage_tier": schema.SingleNestedAttribute{
									Description: "Scope type. Always `usage_tier` for this scope.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaEffectiveSpendLimitsSourceDataSourceModelUsageTier](ctx),
									Attributes:  map[string]schema.Attribute{},
								},
							},
						},
						"spend_limit_id": schema.StringAttribute{
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func (d *BetaEffectiveSpendLimitsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaEffectiveSpendLimitsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
