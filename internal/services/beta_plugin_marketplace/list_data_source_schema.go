// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_plugin_marketplace

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaPluginMarketplacesDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{
				Description: "For a `read:org_audit` or `read:compliance_org_data` key created for all of a parent organization's linked organizations: a child organization of that parent to read instead of the organization the key was created in, given as the organization's UUID or its `org_`-prefixed ID. A value that is neither returns a 400; an organization that is not a child of the key's parent, or where the Plugins API is not available, returns a 404. Any other key may pass only its own organization's ID here; another organization returns a 404. A key with no organization of its own must always pass `organization_id`.",
				Optional:    true,
			},
			"owner_type": schema.StringAttribute{
				Description: "`organization` for the organization's plugin marketplaces, `user` for members' personal plugin marketplaces.\nAvailable values: \"organization\", \"user\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("organization", "user"),
				},
			},
			"source": schema.StringAttribute{
				Description: "Only plugin marketplaces with this `source`: `manual` for those whose Plugins are uploaded; `github`, `gitlab` or `public_git` for those synchronized from a Git repository. `directory` (Anthropic's catalog) is never listed here.\nAvailable values: \"directory\", \"github\", \"gitlab\", \"manual\", \"public_git\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"directory",
						"github",
						"gitlab",
						"manual",
						"public_git",
					),
				},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `ce-plugins-2026-09-01` (always sent) and the provider's `betas`.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaPluginMarketplacesItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The plugin marketplace's ID, prefixed `marketplace_`.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "RFC 3339.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"default_installation_preference": schema.StringAttribute{
							Description: "Organization plugin marketplace: the organization-wide setting every Plugin in it with no setting of its own gets. Null for a member's personal plugin marketplace. One of `required`, `auto_install`, `available`, `not_available`; a value this API does not yet name is returned as stored.\nAvailable values: \"auto_install\", \"available\", \"not_available\", \"required\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"auto_install",
									"available",
									"not_available",
									"required",
								),
							},
						},
						"last_sync_ended_at": schema.StringAttribute{
							Description: "RFC 3339. When the most recent synchronization attempt to finish did so, whatever its outcome; for a repository plugin marketplace no synchronization has run on yet, when it was created. Null for a plugin marketplace that is not synchronized from a repository.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"last_sync_read_sha": schema.StringAttribute{
							Description: "The commit the last synchronization attempt that reached the repository read, whether or not its content was then accepted (see `sync_status`); an attempt that ends `failed_auth` or `failed_transient` leaves it unchanged. Null until an attempt has first read the repository, and for a plugin marketplace that is not synchronized from a repository.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Fixed for the plugin marketplace's lifetime.",
							Computed:    true,
						},
						"owner": schema.SingleNestedAttribute{
							Description: "The organization, or the member whose personal plugin marketplace it is.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaPluginMarketplacesOwnerDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"organization": schema.SingleNestedAttribute{
									Description: "The Plugin lives in a plugin marketplace the organization owns.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("user")),
									},
									CustomType: customfield.NewNestedObjectType[BetaPluginMarketplacesOwnerDataSourceModelOrganization](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"user": schema.SingleNestedAttribute{
									Description: "The Plugin lives in one member's personal plugin marketplace.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("user_id")),
									},
									CustomType: customfield.NewNestedObjectType[BetaPluginMarketplacesOwnerDataSourceModelUser](ctx),
									Attributes: map[string]schema.Attribute{
										"user_id": schema.StringAttribute{
											Description: "The member's User ID.",
											Computed:    true,
										},
									},
								},
							},
						},
						"source": schema.StringAttribute{
							Description: "Where the plugin marketplace's Plugins come from: `manual` when they are uploaded; `github`, `gitlab` or `public_git` when they are synchronized from the Git repository the owner connected, into which nothing can be uploaded; `directory` is Anthropic's own catalog, which this API does not list. A value this API does not yet name is returned as stored.\nAvailable values: \"directory\", \"github\", \"gitlab\", \"manual\", \"public_git\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"directory",
									"github",
									"gitlab",
									"manual",
									"public_git",
								),
							},
						},
						"sync_status": schema.StringAttribute{
							Description: "Outcome of the plugin marketplace's most recent synchronization: one of `success`, `in_progress`, `failed_content`, `failed_transient`, `failed_auth`, `failed_limits`; a value this API does not yet name is returned as stored. Null until a synchronization is first attempted — so always for a `manual` plugin marketplace.\nAvailable values: \"failed_auth\", \"failed_content\", \"failed_limits\", \"failed_transient\", \"in_progress\", \"success\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"failed_auth",
									"failed_content",
									"failed_limits",
									"failed_transient",
									"in_progress",
									"success",
								),
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaPluginMarketplacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaPluginMarketplacesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
