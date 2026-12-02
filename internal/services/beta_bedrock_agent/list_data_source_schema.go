// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaBedrockAgentsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"created_at_gte": schema.StringAttribute{
				Description: "Return agents created at or after this time (inclusive).",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at_lte": schema.StringAttribute{
				Description: "Return agents created at or before this time (inclusive).",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"include_archived": schema.BoolAttribute{
				Description: "Include archived agents in results. Defaults to false.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Unique identifier of the agent.",
							Computed:    true,
						},
						"archived_at": schema.StringAttribute{
							Description: "When the agent was archived. Null if not archived.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"created_at": schema.StringAttribute{
							Description: "When version 1 was created. The same on every version.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"model": schema.SingleNestedAttribute{
							Description: "Model the agent uses. A list returns only the model's `id`.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentsModelDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "The model that will power your agent.\n\nSee [models](https://docs.anthropic.com/en/docs/models-overview) for additional details and options.",
									Computed:    true,
								},
							},
						},
						"name": schema.StringAttribute{
							Description: "Human-readable name of the agent.",
							Computed:    true,
						},
						"resource_arn": schema.StringAttribute{
							Description: "ARN of the agent itself, not of an IAM role. It never changes. Null for an agent that was created without one.",
							Computed:    true,
						},
						"updated_at": schema.StringAttribute{
							Description: "When this version was written.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"version": schema.Int64Attribute{
							Description: "The version of the agent that this item shows. In the list of agents, it is the agent's current version. In the list of an agent's versions, each item shows a different version. Starts at 1 and increments when an update changes the agent.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *BetaBedrockAgentsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaBedrockAgentsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
