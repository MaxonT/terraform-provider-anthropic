// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_spend_limit

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaSpendLimitResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A configured spend limit: a cap on metered spend for one scope and period.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique tagged ID of the spend limit (`spl_...`).",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"amount": schema.StringAttribute{
				Description: `Limit amount as a non-negative integer decimal string in the minor unit of the organization's billing currency (cents for USD): "50000" is $500.00.`,
				Required:    true,
			},
			"scope": schema.SingleNestedAttribute{
				Description: "What the limit applies to. Claude Enterprise organizations set `user` limits. Claude Console organizations set `organization` and `workspace` limits. Any other combination returns 400. Setting `organization` and `workspace` limits through the API is in an early access preview. To request access, contact your Anthropic account team.\n\nAn organization has one limit per scope and period. If a limit already exists for this `scope` and `period`, applying the resource takes that limit over and sets its `amount`, and destroying the resource deletes it.\n\nWhen `scope` or `period` changes, Terraform deletes the old limit before it creates the new one. If the create fails, neither limit is in place until the next successful apply.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"user": schema.SingleNestedAttribute{
						Description: "Scope type. Always `user` for this scope.",
						Optional:    true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("user_id")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("organization"), path.MatchRelative().AtParent().AtName("workspace")),
						},
						Attributes: map[string]schema.Attribute{
							"user_id": schema.StringAttribute{
								Description: "Tagged ID of the member the spend limit applies to.",
								Optional:    true,
							},
						},
					},
					"organization": schema.SingleNestedAttribute{
						Optional:   true,
						Attributes: map[string]schema.Attribute{},
					},
					"workspace": schema.SingleNestedAttribute{
						Description: "Scope type. Always `workspace` for this scope.",
						Optional:    true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("workspace_id")),
						},
						Attributes: map[string]schema.Attribute{
							"workspace_id": schema.StringAttribute{
								Description: "Tagged ID of the workspace the spend limit applies to.",
								Optional:    true,
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplace()},
			},
			"period": schema.StringAttribute{
				Description: "Length of the window the limit resets over. `amount` caps spend within each period.\n\nNot every organization can use every period. When `period` changes, Terraform deletes the old limit before it creates the new one, so if the API refuses the new value, no limit is in place until the next successful apply.\nAvailable values: \"daily\", \"monthly\", \"weekly\".\nCannot be updated in place: configuring a different value replaces (destroys and re-creates) the resource.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"daily",
						"monthly",
						"weekly",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplaceIfConfigured()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime at which the spend limit was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"currency": schema.StringAttribute{
				Description:   "ISO 4217 code of the organization's billing currency; the unit for `amount`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"is_enabled": schema.BoolAttribute{
				Description:   "Read-only. `false` when extra usage is switched off for this organization (`organization` limit); `amount` is kept and applies again when it's switched back on. Always `true` for other limits.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime at which the spend limit was last modified.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaSpendLimitResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaSpendLimitResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
