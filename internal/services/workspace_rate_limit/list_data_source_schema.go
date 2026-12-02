// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_rate_limit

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

var _ datasource.DataSourceWithConfigValidators = (*WorkspaceRateLimitsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				Description: "The ID of the workspace.",
				Required:    true,
			},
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
			"include_inherited": schema.BoolAttribute{
				Description: "Also list the limiter values the workspace inherits from the organization, including groups with no workspace-level override.",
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
				CustomType:  customfield.NewNestedObjectListType[WorkspaceRateLimitsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"group": schema.SingleNestedAttribute{
							Description: "The rate-limit group this entry's limits apply to.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WorkspaceRateLimitsGroupDataSourceModel](ctx),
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
									CustomType: customfield.NewNestedObjectType[WorkspaceRateLimitsGroupDataSourceModelModelGroup](ctx),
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
									CustomType: customfield.NewNestedObjectType[WorkspaceRateLimitsGroupDataSourceModelBatch](ctx),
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
									CustomType: customfield.NewNestedObjectType[WorkspaceRateLimitsGroupDataSourceModelTokenCount](ctx),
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
									CustomType: customfield.NewNestedObjectType[WorkspaceRateLimitsGroupDataSourceModelFiles](ctx),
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
									CustomType: customfield.NewNestedObjectType[WorkspaceRateLimitsGroupDataSourceModelSkills](ctx),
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
									CustomType: customfield.NewNestedObjectType[WorkspaceRateLimitsGroupDataSourceModelWebSearch](ctx),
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
							Description: "The workspace's limiter values for this group. By default only the limiter types with a workspace-level override are listed. With `include_inherited` set to `true`, the limiter types the workspace inherits from the organization are listed too, each marked by `source`.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[WorkspaceRateLimitsLimitsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"org_limit": schema.Int64Attribute{
										Description: "The organization-level value for the same limiter type, for reference. `null` when the organization has no limit configured for this limiter type.",
										Computed:    true,
									},
									"source": schema.StringAttribute{
										Description: "Where `value` comes from. `organization` values are listed only when `include_inherited` is `true`, and then `value` equals `org_limit`.\nAvailable values: \"workspace\", \"organization\".",
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive("workspace", "organization"),
										},
									},
									"type": schema.StringAttribute{
										Description: "The limiter type (for example, `requests_per_minute` or `input_tokens_per_minute_cache_aware`).",
										Computed:    true,
									},
									"value": schema.Int64Attribute{
										Description: "The workspace's value for this limiter type: the workspace-level override when `source.type` is `workspace`, otherwise the organization's value.",
										Computed:    true,
									},
								},
							},
						},
						"models": schema.ListAttribute{
							Description: "Model names this entry's limits apply to, including aliases. `null` when `group.type` is not `\"model_group\"`. The list covers the models this workspace has access to, so it can differ between workspaces.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"rate_limit_id": schema.StringAttribute{
							Description: "The `id` of the organization's RateLimit entry this entry applies to.",
							Computed:    true,
						},
						"workspace_id": schema.StringAttribute{
							Description: "ID of the Workspace this entry applies to.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *WorkspaceRateLimitsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *WorkspaceRateLimitsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
