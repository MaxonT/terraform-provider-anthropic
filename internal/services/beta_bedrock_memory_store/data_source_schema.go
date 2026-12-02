// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory_store

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaBedrockMemoryStoreDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A `memory_store` on Amazon Bedrock: a named container for agent memories. Attach a store to a session via `resources[]`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the memory store to retrieve (`memstore_...`).",
				Computed:    true,
			},
			"memory_store_id": schema.StringAttribute{
				Description: "The ID of the memory store to retrieve (`memstore_...`).",
				Required:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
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
			"description": schema.StringAttribute{
				Description: "Free-text description of what the store contains. Empty string when unset.",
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
			"metadata": schema.MapAttribute{
				Description: "Key-value pairs for your own use.",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"backend": schema.SingleNestedAttribute{
				Description: "Where the store's memories are kept. It never changes.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockMemoryStoreBackendDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"managed": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[BetaBedrockMemoryStoreBackendDataSourceModelManaged](ctx),
						Attributes: map[string]schema.Attribute{},
					},
				},
			},
			"created_by": schema.SingleNestedAttribute{
				Description: "The caller that created the memory store. Null when no creator was recorded.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockMemoryStoreCreatedByDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"person_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("issuer"), path.MatchRelative().AtName("subject")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("role_actor")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockMemoryStoreCreatedByDataSourceModelPersonActor](ctx),
						Attributes: map[string]schema.Attribute{
							"issuer": schema.StringAttribute{
								Description: "The person's identity provider.",
								Computed:    true,
							},
							"subject": schema.StringAttribute{
								Description: "The person's subject at that identity provider.",
								Computed:    true,
							},
						},
					},
					"role_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("arn"), path.MatchRelative().AtName("role_id")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockMemoryStoreCreatedByDataSourceModelRoleActor](ctx),
						Attributes: map[string]schema.Attribute{
							"arn": schema.StringAttribute{
								Description: "The IAM role's ARN.",
								Computed:    true,
							},
							"role_id": schema.StringAttribute{
								Description: "The IAM role's unique ID.",
								Computed:    true,
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaBedrockMemoryStoreDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaBedrockMemoryStoreDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
