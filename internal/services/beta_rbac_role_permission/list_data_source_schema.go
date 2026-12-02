// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_role_permission

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaRBACRolePermissionsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"rbac_role_id": schema.StringAttribute{
				Description: "ID of the RBAC Role.",
				Required:    true,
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
				CustomType:  customfield.NewNestedObjectListType[BetaRBACRolePermissionsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"action": schema.StringAttribute{
							Description: "Action the permission grants on the resource.\n\nThe vocabulary follows the resource: an `organization` grant carries a\nproduct-feature entitlement (for example `chat`), an admin-panel\npermission entitlement (`permission_*`), or a blanket capability-access\nmode — `capability_access_all` grants every product-feature entitlement\nexcept `inference_hooks_inspection`, which a role holds only through its\nown row, and `capability_access_all_ga` grants the subset of those for\nstable features as it stands at permission-check time; neither mode grants\nmodel-access entitlements. A consumer enumerating a role's per-feature grants should\ntreat a blanket row as granting every product-feature entitlement it\ncovers, or it will under-report the role's effective access. A `connector_tool` grant carries\na tool-access action (`use` or `always_allow`); a `connector_scope` grant\ncarries the scope action `grant` (the role may receive the named OAuth\nscope when tokens are minted for the connector); `connector` and\n`all_connectors` grants carry a tool-access action, the scope action, or\nan authentication-method action (`interactive` or `managed`).",
							Computed:    true,
						},
						"resource": schema.SingleNestedAttribute{
							Description: "What the permission applies to.\n\nA tagged union: `type` names the kind of resource and determines which\nidentifier fields are present.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaRBACRolePermissionsResourceDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"organization": schema.SingleNestedAttribute{
									Description: "Kind of resource the permission applies to.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("organization_id")),
										objectvalidator.ExactlyOneOf(
											path.MatchRelative().AtParent().AtName("connector_tool"),
											path.MatchRelative().AtParent().AtName("connector_scope"),
											path.MatchRelative().AtParent().AtName("connector"),
											path.MatchRelative().AtParent().AtName("all_connectors"),
										),
									},
									CustomType: customfield.NewNestedObjectType[BetaRBACRolePermissionsResourceDataSourceModelOrganization](ctx),
									Attributes: map[string]schema.Attribute{
										"organization_id": schema.StringAttribute{
											Description: "UUID of the organization the permission applies to.",
											Computed:    true,
										},
									},
								},
								"connector_tool": schema.SingleNestedAttribute{
									Description: "Kind of resource the permission applies to.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("connector_id"), path.MatchRelative().AtName("tool_name")),
									},
									CustomType: customfield.NewNestedObjectType[BetaRBACRolePermissionsResourceDataSourceModelConnectorTool](ctx),
									Attributes: map[string]schema.Attribute{
										"connector_id": schema.StringAttribute{
											Description: "ID of the connector the permission applies to.",
											Computed:    true,
										},
										"tool_name": schema.StringAttribute{
											Description: "Published name of the connector tool the permission applies to.\n\nWhen the published name contains characters outside `[a-zA-Z0-9_-]` (or\ncollides with a reserved form), it is server-encoded into a stable\n`{prefix}_{32-hex}` form — a shortened readable prefix of the name plus\na hash — from which the published name is not recoverable.",
											Computed:    true,
										},
									},
								},
								"connector_scope": schema.SingleNestedAttribute{
									Description: "Kind of resource the permission applies to.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("connector_id"), path.MatchRelative().AtName("scope")),
									},
									CustomType: customfield.NewNestedObjectType[BetaRBACRolePermissionsResourceDataSourceModelConnectorScope](ctx),
									Attributes: map[string]schema.Attribute{
										"connector_id": schema.StringAttribute{
											Description: "ID of the connector the permission applies to.",
											Computed:    true,
										},
										"scope": schema.StringAttribute{
											Description: "OAuth scope the permission names — the role may receive this scope when\ntokens are minted for the connector.\n\nSubject to the same encoding rule as `tool_name`: a scope containing\ncharacters outside `[a-zA-Z0-9_-]` (or colliding with a reserved form)\nappears server-encoded in a stable `{prefix}_{32-hex}` form. OAuth\nscopes routinely contain `:` and `/`, so most appear encoded.",
											Computed:    true,
										},
									},
								},
								"connector": schema.SingleNestedAttribute{
									Description: "Kind of resource the permission applies to.",
									Computed:    true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("connector_id")),
									},
									CustomType: customfield.NewNestedObjectType[BetaRBACRolePermissionsResourceDataSourceModelConnector](ctx),
									Attributes: map[string]schema.Attribute{
										"connector_id": schema.StringAttribute{
											Description: "ID of the connector the permission applies to.",
											Computed:    true,
										},
									},
								},
								"all_connectors": schema.SingleNestedAttribute{
									Description: "Kind of resource the permission applies to.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaRBACRolePermissionsResourceDataSourceModelAllConnectors](ctx),
									Attributes:  map[string]schema.Attribute{},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaRBACRolePermissionsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaRBACRolePermissionsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
