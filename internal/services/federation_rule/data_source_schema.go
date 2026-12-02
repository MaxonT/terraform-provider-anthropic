// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*FederationRuleDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Authorization rule binding an external OIDC identity to Anthropic.\n\nEvaluates the match conditions and mints an OAuth access token for the\nresolved target, scoped to a single workspace where the rule is enabled\n(chosen by the caller at exchange time when the rule is enabled for more\nthan one). For rules enabled via `workspace_ids` or\n`applies_to_all_workspaces`, the target service account must be a member\nof that workspace (it is implicitly a member of the default workspace);\nrules carrying only the legacy `workspace_id` binding do not enforce\nthis.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID of the federation rule.",
				Computed:    true,
			},
			"federation_rule_id": schema.StringAttribute{
				Description: "ID of the federation rule.",
				Optional:    true,
			},
			"applies_to_all_workspaces": schema.BoolAttribute{
				Description: "When true, this rule is enabled for every workspace in the org (including ones created after the rule). `workspace_ids` is ignored at exchange time.",
				Computed:    true,
			},
			"archived_at": schema.StringAttribute{
				Description: "If set, this rule is archived and rejects token exchange.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"archived_by_actor_id": schema.StringAttribute{
				Description: "Tagged ID (`user_`/`svac_`) of the actor that archived this rule.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "When this rule was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_by_actor_id": schema.StringAttribute{
				Description: "Tagged ID (`user_`/`svac_`) of the actor that created this rule.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Optional free-text description.",
				Computed:    true,
			},
			"issuer_id": schema.StringAttribute{
				Description: "Tagged ID of the issuer whose tokens this rule accepts.",
				Computed:    true,
			},
			"issuer_name": schema.StringAttribute{
				Description: "Issuer's display name at read time.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Admin-chosen slug identifier.",
				Computed:    true,
			},
			"oauth_scope": schema.StringAttribute{
				Description: "Space-separated OAuth scopes granted on the minted token.",
				Computed:    true,
			},
			"token_lifetime_seconds": schema.Int64Attribute{
				Description: "Lifetime in seconds of access tokens minted via this rule. Minted tokens are capped at `max(60, min(this value, 2 × remaining assertion validity))` seconds.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "When this rule was last updated.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"updated_by_actor_id": schema.StringAttribute{
				Description: "Tagged ID (`user_`/`svac_`) of the actor that last updated this rule.",
				Computed:    true,
			},
			"workspace_ids": schema.ListAttribute{
				Description: "Tagged IDs of the workspaces this rule is enabled for. May be empty for older rules that only carry the legacy `workspace_id` binding. Ignored at exchange time when `applies_to_all_workspaces` is true (the list may still be non-empty).",
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"match": schema.SingleNestedAttribute{
				Description: "Conditions the verified JWT must satisfy for this rule to apply. All populated matcher fields must pass.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[FederationRuleMatchDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"audience": schema.StringAttribute{
						Description: "Exact match against the `aud` claim (any element if array). When omitted, the JWT's `aud` must still equal Anthropic's expected audience for the issuer; setting this field overrides that default.",
						Computed:    true,
					},
					"claims": schema.MapAttribute{
						Description: "Exact-match `{claim: value}` pairs against top-level claims. Only string-valued claims can be matched; use `condition` for non-string claims.",
						Computed:    true,
						CustomType:  customfield.NewMapType[types.String](ctx),
						ElementType: types.StringType,
					},
					"condition": schema.StringAttribute{
						Description: "CEL expression over claims for logic the structural fields can't express. Must evaluate to a boolean and may reference only the `claims` variable; a constant-true expression (such as `true`) is rejected with 400.",
						Computed:    true,
					},
					"subject_prefix": schema.StringAttribute{
						Description: "Match the verified JWT `sub` claim. Exact match unless the value ends with `*`, in which case it is a prefix match. Example: `repo:my-org/my-repo:ref:refs/heads/main`.",
						Computed:    true,
					},
				},
			},
			"target": schema.SingleNestedAttribute{
				Description: "What this rule targets. Check `type` before reading the other fields. Tokens minted via a rule whose target `type` is `service_account` act as that service account.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[FederationRuleTargetDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"service_account": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("service_account_id")),
						},
						CustomType: customfield.NewNestedObjectType[FederationRuleTargetDataSourceModelServiceAccount](ctx),
						Attributes: map[string]schema.Attribute{
							"service_account_id": schema.StringAttribute{
								Description: "Tagged ID of the service account to mint tokens for.",
								Computed:    true,
							},
							"service_account_name": schema.StringAttribute{
								Description: "Service account's display name at read time. Ignored on writes.",
								Computed:    true,
							},
						},
					},
				},
			},
			"find_one_by": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"include_archived": schema.BoolAttribute{
						Description: "Include archived resources. Defaults to false.",
						Computed:    true,
						Optional:    true,
					},
					"issuer_id": schema.StringAttribute{
						Description: "Filter to rules referencing this federation issuer.",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (d *FederationRuleDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *FederationRuleDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("federation_rule_id"), path.MatchRoot("find_one_by")),
	}
}
