// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rate_limit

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

var _ datasource.DataSourceWithConfigValidators = (*RateLimitsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"group_type": schema.StringAttribute{
				Description: "Filter by group type.\nAvailable values: \"batch\", \"files\", \"model_group\", \"skills\", \"token_count\", \"web_search\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"batch",
						"files",
						"model_group",
						"skills",
						"token_count",
						"web_search",
					),
				},
			},
			"model": schema.StringAttribute{
				Description: "Filter to the single entry containing this model. Accepts full model names and aliases. Returns 404 if the model is not found or has no rate limits for this organization.",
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
				CustomType:  customfield.NewNestedObjectListType[RateLimitsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Identifier of this rate-limit entry. It is stable within the organization and differs between organizations; the group's own identifier is `group.id`. Pass it as `rate_limit_id` to set a workspace's overrides for this group.",
							Computed:    true,
						},
						"group": schema.SingleNestedAttribute{
							Description: "The rate-limit group this entry's limits apply to.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[RateLimitsGroupDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"model_group": schema.SingleNestedAttribute{
									Description: "Always `model_group`: a family of models.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("id"), path.MatchRelative().AtName("display_name")),
										objectvalidator.ExactlyOneOf(
											path.MatchRelative().AtParent().AtName("batch"),
											path.MatchRelative().AtParent().AtName("token_count"),
											path.MatchRelative().AtParent().AtName("files"),
											path.MatchRelative().AtParent().AtName("skills"),
											path.MatchRelative().AtParent().AtName("web_search"),
										),
									},
									CustomType: customfield.NewNestedObjectType[RateLimitsGroupDataSourceModelModelGroup](ctx),
									Attributes: map[string]schema.Attribute{
										"id": schema.StringAttribute{
											Description: "Opaque identifier of the rate-limit group (for example, `rlg_01VPTCmyiu5ZLsWkcxYG2pY8`). It is the same in every organization and never changes, unlike the entry's own identifier, which differs per organization.",
											Computed:    true,
										},
										"display_name": schema.StringAttribute{
											Description: "Human-readable name of the model group (for example, `Claude Sonnet 4.x`). For display only; it may change.",
											Computed:    true,
										},
									},
								},
								"batch": schema.SingleNestedAttribute{
									Description: "Always `batch`: the Message Batches API.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
									},
									CustomType: customfield.NewNestedObjectType[RateLimitsGroupDataSourceModelBatch](ctx),
									Attributes: map[string]schema.Attribute{
										"id": schema.StringAttribute{
											Description: "Opaque identifier of the rate-limit group (for example, `rlg_01VPTCmyiu5ZLsWkcxYG2pY8`). It is the same in every organization and never changes, unlike the entry's own identifier, which differs per organization.",
											Computed:    true,
										},
									},
								},
								"token_count": schema.SingleNestedAttribute{
									Description: "Always `token_count`: the Token Count API.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
									},
									CustomType: customfield.NewNestedObjectType[RateLimitsGroupDataSourceModelTokenCount](ctx),
									Attributes: map[string]schema.Attribute{
										"id": schema.StringAttribute{
											Description: "Opaque identifier of the rate-limit group (for example, `rlg_01VPTCmyiu5ZLsWkcxYG2pY8`). It is the same in every organization and never changes, unlike the entry's own identifier, which differs per organization.",
											Computed:    true,
										},
									},
								},
								"files": schema.SingleNestedAttribute{
									Description: "Always `files`: the Files API.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
									},
									CustomType: customfield.NewNestedObjectType[RateLimitsGroupDataSourceModelFiles](ctx),
									Attributes: map[string]schema.Attribute{
										"id": schema.StringAttribute{
											Description: "Opaque identifier of the rate-limit group (for example, `rlg_01VPTCmyiu5ZLsWkcxYG2pY8`). It is the same in every organization and never changes, unlike the entry's own identifier, which differs per organization.",
											Computed:    true,
										},
									},
								},
								"skills": schema.SingleNestedAttribute{
									Description: "Always `skills`: the Skills API.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
									},
									CustomType: customfield.NewNestedObjectType[RateLimitsGroupDataSourceModelSkills](ctx),
									Attributes: map[string]schema.Attribute{
										"id": schema.StringAttribute{
											Description: "Opaque identifier of the rate-limit group (for example, `rlg_01VPTCmyiu5ZLsWkcxYG2pY8`). It is the same in every organization and never changes, unlike the entry's own identifier, which differs per organization.",
											Computed:    true,
										},
									},
								},
								"web_search": schema.SingleNestedAttribute{
									Description: "Always `web_search`: the Messages API web search tool.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
									},
									CustomType: customfield.NewNestedObjectType[RateLimitsGroupDataSourceModelWebSearch](ctx),
									Attributes: map[string]schema.Attribute{
										"id": schema.StringAttribute{
											Description: "Opaque identifier of the rate-limit group (for example, `rlg_01VPTCmyiu5ZLsWkcxYG2pY8`). It is the same in every organization and never changes, unlike the entry's own identifier, which differs per organization.",
											Computed:    true,
										},
									},
								},
							},
						},
						"limits": schema.ListNestedAttribute{
							Description: "The limiter values that apply to this group.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[RateLimitsLimitsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"type": schema.StringAttribute{
										Description: "The limiter type (for example, `requests_per_minute` or `input_tokens_per_minute_cache_aware`).",
										Computed:    true,
									},
									"value": schema.Int64Attribute{
										Description: "The configured limit value for this limiter type.",
										Computed:    true,
									},
								},
							},
						},
						"models": schema.ListAttribute{
							Description: "Model names this entry's limits apply to, including aliases. `null` when `group.type` is not `\"model_group\"`. The list covers the models your organization has access to, so it can differ between organizations.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
					},
				},
			},
		},
	}
}

func (d *RateLimitsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *RateLimitsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
