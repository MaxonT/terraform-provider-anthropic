// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaBedrockMemoryDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A text document at a path inside a memory store.\n\n`content` is `null` when the response uses `view=basic`. `content_size_bytes` and `content_sha256` are always set, so you can detect changes without fetching the content. To retrieve, update, or delete a memory, pass its ID, which stays the same when its path changes.\n\nSee the [memory guide](https://platform.claude.com/docs/en/managed-agents/memory#view-and-edit-memories) to learn more about working with memories.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the memory to retrieve (`mem_...`).",
				Computed:    true,
			},
			"memory_id": schema.StringAttribute{
				Description: "The ID of the memory to retrieve (`mem_...`).",
				Optional:    true,
			},
			"memory_store_id": schema.StringAttribute{
				Description: "The ID of the memory store that holds the memory (`memstore_...`).",
				Required:    true,
			},
			"view": schema.StringAttribute{
				Description: "Whether a `memory` or `memory_version` in the response includes its `content`. Defaults to `full` on retrieve operations and to `basic` on list, create, and update operations.\n\nWith `full`, list operations return at most 20 items per page.\nAvailable values: \"basic\", \"full\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("basic", "full"),
				},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"content": schema.StringAttribute{
				Description: "The memory's UTF-8 text content, or `null` when the response uses `view=basic`.\n\nThe maximum size is 100 kB (102,400 bytes).",
				Computed:    true,
			},
			"content_sha256": schema.StringAttribute{
				Description: "Lowercase hex SHA-256 digest of the UTF-8 `content` bytes (64 characters). The server applies no normalization, so clients can compute the same hash locally for staleness checks and as the value for a `content_sha256` precondition on update. Always populated, regardless of `view`.",
				Computed:    true,
			},
			"content_size_bytes": schema.Int64Attribute{
				Description: "The size of the memory's `content` in UTF-8 bytes. It is set regardless of `view`.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "When this memory was created, in RFC 3339 format.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"memory_version_id": schema.StringAttribute{
				Description: "The ID of the memory version that holds the memory's current content (`memver_...`).\n\nMemory versions don't have a flag that marks the latest one. Compare their IDs with this field instead.\n\nSee the [memory guide](https://platform.claude.com/docs/en/managed-agents/memory#audit-memory-changes) to learn more about memory versions.",
				Computed:    true,
			},
			"path": schema.StringAttribute{
				Description: "Hierarchical path of the memory within the store, e.g. `/projects/foo/notes.md`. Always starts with `/`. Paths are case-sensitive and unique within a store. Maximum 1,024 bytes.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "When the memory was last changed, in RFC 3339.\n\nTo find out who made the change, look at `created_by` on the memory version that `memory_version_id` references.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"find_one_by": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"depth": schema.Int64Attribute{
						Description: "How far below `path_prefix` to list. Defaults to `0`, which lists every memory below the prefix.\n\nPass `1` to list only the direct children. Deeper memories are then grouped into `memory_prefix` items.",
						Optional:    true,
					},
					"path_prefix": schema.StringAttribute{
						Description: "Return only memories whose path starts with this prefix, such as `/notes/`. This value appears in request URLs. Do not include secrets or personally identifiable information.\n\nOmit it to list the whole store. The prefix must end with `/` and matches whole segments, so `/notes/` matches `/notes/todo.md` but not `/notes-archive/todo.md`.",
						Optional:    true,
					},
					"view": schema.StringAttribute{
						Description: "Whether each memory in the response includes `content`. Defaults to `basic`, which sets it to `null`.\n\nWith `full`, a page holds at most 20 items.\nAvailable values: \"basic\", \"full\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("basic", "full"),
						},
					},
				},
			},
		},
	}
}

func (d *BetaBedrockMemoryDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaBedrockMemoryDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("memory_id"), path.MatchRoot("find_one_by")),
	}
}
