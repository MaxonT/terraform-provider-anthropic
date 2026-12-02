// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory_store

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

var _ datasource.DataSourceWithConfigValidators = (*BetaBedrockMemoryStoresDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"created_at_gte": schema.StringAttribute{
				Description: "Return only memory stores created at or after this time (inclusive).",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at_lte": schema.StringAttribute{
				Description: "Return only memory stores created at or before this time.",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_by_me": schema.BoolAttribute{
				Description: "When true, returns only memory stores that the caller created. Default: false.",
				Optional:    true,
			},
			"include_archived": schema.BoolAttribute{
				Description: "Include archived stores in results. Defaults to false.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockMemoryStoresItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The unique ID of the memory store (`memstore_...`). Use it to attach the store to a session.",
							Computed:    true,
						},
						"archived_at": schema.StringAttribute{
							Description: "When the memory store was archived. Null if it hasn't been.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"created_at": schema.StringAttribute{
							Description: "When the memory store was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"created_by_me": schema.BoolAttribute{
							Description: "True when the caller that made this list request created the memory store. Otherwise false.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Human-readable name for the store.",
							Computed:    true,
						},
						"resource_arn": schema.StringAttribute{
							Description: "ARN of the memory store itself, not of an IAM role. It never changes. Null for a store that was created without one.",
							Computed:    true,
						},
						"updated_at": schema.StringAttribute{
							Description: "When the memory store was last changed. Archiving the store sets it too, the first time only.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *BetaBedrockMemoryStoresDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaBedrockMemoryStoresDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
