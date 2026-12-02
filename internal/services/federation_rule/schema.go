// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*FederationRuleResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Authorization rule binding an external OIDC identity to Anthropic.\n\nEvaluates the match conditions and mints an OAuth access token for the\nresolved target, scoped to a single workspace where the rule is enabled\n(chosen by the caller at exchange time when the rule is enabled for more\nthan one). For rules enabled via `workspace_ids` or\n`applies_to_all_workspaces`, the target service account must be a member\nof that workspace (it is implicitly a member of the default workspace);\nrules carrying only the legacy `workspace_id` binding do not enforce\nthis.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Tagged ID of the federation rule.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"issuer_id": schema.StringAttribute{
				Description:   "Tagged ID of the federation issuer.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description: "Slug identifier (lowercase, digits, hyphens). Unique within the organization; a duplicate name returns 409.",
				Required:    true,
			},
			"oauth_scope": schema.StringAttribute{
				Description: "Space-separated OAuth scopes. OAuth callers may only set `workspace:developer` or `workspace:inference`; other scopes (such as `org:admin`) require a Console session.",
				Required:    true,
			},
			"match": schema.SingleNestedAttribute{
				Description: "Conditions the verified JWT must satisfy for this rule to apply. At least one of `subject_prefix` (other than a wildcard-only value like `*`), `claims`, or `condition` is required; `audience` alone is not sufficient, and neither is an `iss` entry in `claims` that equals the issuer's own `issuer_url`.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"audience": schema.StringAttribute{
						Description: "Exact match against the `aud` claim (any element if array). When omitted, the JWT's `aud` must still equal Anthropic's expected audience for the issuer; setting this field overrides that default.",
						Optional:    true,
					},
					"claims": schema.MapAttribute{
						Description: "Exact-match `{claim: value}` pairs against top-level claims. Only string-valued claims can be matched; use `condition` for non-string claims.",
						Optional:    true,
						CustomType:  customfield.NewMapType[types.String](ctx),
						ElementType: types.StringType,
					},
					"condition": schema.StringAttribute{
						Description: "CEL expression over claims for logic the structural fields can't express. Must evaluate to a boolean and may reference only the `claims` variable; a constant-true expression (such as `true`) is rejected with 400.",
						Optional:    true,
					},
					"subject_prefix": schema.StringAttribute{
						Description: "Match the verified JWT `sub` claim. Exact match unless the value ends with `*`, in which case it is a prefix match. Example: `repo:my-org/my-repo:ref:refs/heads/main`.",
						Optional:    true,
					},
				},
			},
			"target": schema.SingleNestedAttribute{
				Description: "Identity that tokens minted via this rule act as. Currently always a `service_account` target.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"service_account": schema.SingleNestedAttribute{
						Required: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("service_account_id")),
						},
						Attributes: map[string]schema.Attribute{
							"service_account_id": schema.StringAttribute{
								Description: "Tagged ID of the service account to mint tokens for.",
								Optional:    true,
							},
							"service_account_name": schema.StringAttribute{
								Description: "Service account's display name at read time. Ignored on writes.",
								Computed:    true,
							},
						},
					},
				},
			},
			"description": schema.StringAttribute{
				Description: "Optional free-text description.",
				Optional:    true,
			},
			"workspace_id": schema.StringAttribute{
				Description: "ID of the workspace to enable this rule in. Required unless `applies_to_all_workspaces` is `true`. Changing it disables the rule in the old workspace. Removing it leaves the rule's workspaces as they are. To add workspaces, use `anthropic_federation_rule_workspace`.",
				Optional:    true,
			},
			"applies_to_all_workspaces": schema.BoolAttribute{
				Description:   "When true, enable this rule for every workspace in the org (including workspaces created later).",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"token_lifetime_seconds": schema.Int64Attribute{
				Description: "Lifetime in seconds for access tokens minted via this rule (60-86400). Defaults to 3600 (1h). Minted tokens are capped at `max(60, min(this value, 2 × remaining assertion validity))` seconds.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(60, 86400),
				},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"deletion_protection": protection.Attribute(),
			"archived_at": schema.StringAttribute{
				Description:   "If set, this rule is archived and rejects token exchange.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"archived_by_actor_id": schema.StringAttribute{
				Description:   "Tagged ID (`user_`/`svac_`) of the actor that archived this rule.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "When this rule was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_by_actor_id": schema.StringAttribute{
				Description:   "Tagged ID (`user_`/`svac_`) of the actor that created this rule.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"issuer_name": schema.StringAttribute{
				Description:   "Issuer's display name at read time.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "When this rule was last updated.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_by_actor_id": schema.StringAttribute{
				Description:   "Tagged ID (`user_`/`svac_`) of the actor that last updated this rule.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"workspace_ids": schema.ListAttribute{
				Description:   "Tagged IDs of the workspaces this rule is enabled for. May be empty for older rules that only carry the legacy `workspace_id` binding. Ignored at exchange time when `applies_to_all_workspaces` is true (the list may still be non-empty).",
				Computed:      true,
				CustomType:    customfield.NewListType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *FederationRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *FederationRuleResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
