// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_memory_store

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaMemoryStoreDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A `memory_store`: a named container for agent memories, scoped to a workspace. Attach a store to a session via `resources[]` to mount it as a directory the agent can read and write.",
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
				Description: "Values to send in the `anthropic-beta` header, in addition to `agent-memory-2026-07-22` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description: "When the memory store was archived, in RFC 3339, or `null` if it hasn't been.\n\nArchiving can't be undone. An archived store can't be attached to new sessions. You can't create or update its memories or update the store. You can still read and delete its memories, redact their versions, and delete the store.\n\nSee the [memory guide](https://platform.claude.com/docs/en/managed-agents/memory#archive-a-store) to learn more about archiving.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at": schema.StringAttribute{
				Description: "When the memory store was created, in RFC 3339.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"description": schema.StringAttribute{
				Description: "Free-text description of what the store contains, up to 1,024 characters. Included in the agent's system prompt when the store is attached, so word it to be useful to the agent. Empty string when unset.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name for the store. 1–255 characters. The store's mount-path slug under `/mnt/memory/` is derived from this name.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "When the memory store was last changed, in RFC 3339.\n\nChanging its `name`, `description`, or `metadata` updates it. Archiving the store does too. Changes to the store's memories don't.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"metadata": schema.MapAttribute{
				Description: "Key-value pairs for your own use, such as the end user that the store belongs to.\n\nA store has at most 16 pairs. Keys are 1 to 64 characters long and values at most 512 characters. You can't filter lists by metadata.",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
		},
	}
}

func (d *BetaMemoryStoreDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaMemoryStoreDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
