// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory_store

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaBedrockMemoryStoreResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A `memory_store` on Amazon Bedrock: a named container for agent memories. Attach a store to a session via `resources[]`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The unique ID of the memory store (`memstore_...`). Use it to attach the store to a session.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"backend": schema.SingleNestedAttribute{
				Description: "Where the store's memories are kept. Omitted and null mean `{\"type\": \"managed\"}`. Can't be changed after create.\nCannot be updated in place: configuring a different value replaces (destroys and re-creates) the resource.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockMemoryStoreBackendModel](ctx),
				Attributes: map[string]schema.Attribute{
					"managed": schema.SingleNestedAttribute{
						Required:   true,
						Attributes: map[string]schema.Attribute{},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown(), objectplanmodifier.RequiresReplaceIfConfigured()},
			},
			"name": schema.StringAttribute{
				Description: "The name of the memory store, 1 to 255 characters long, without control characters. Names don't have to be unique. Shown to the agent in sessions that attach the store.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "Free-text description of what the store contains, up to 1,024 characters. Shown to the agent in sessions that attach the store, so word it to be useful to the agent.",
				Optional:    true,
			},
			"metadata": schema.MapAttribute{
				Description: "Key-value pairs for your own use. At most 16 pairs, keys up to 64 characters, values up to 512 characters.",
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"deletion_protection": protection.Attribute(),
			"archived_at": schema.StringAttribute{
				Description:   "When the memory store was archived. Null if it hasn't been.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "When the memory store was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"resource_arn": schema.StringAttribute{
				Description:   "ARN of the memory store itself, not of an IAM role. It never changes. Null for a store that was created without one.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "When the memory store was last changed. Archiving the store sets it too, the first time only.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_by": schema.SingleNestedAttribute{
				Description: "The caller that created the memory store. Null when no creator was recorded.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockMemoryStoreCreatedByModel](ctx),
				Attributes: map[string]schema.Attribute{
					"person_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("issuer"), path.MatchRelative().AtName("subject")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("role_actor")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockMemoryStoreCreatedByModelPersonActor](ctx),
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
						CustomType: customfield.NewNestedObjectType[BetaBedrockMemoryStoreCreatedByModelRoleActor](ctx),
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
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaBedrockMemoryStoreResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaBedrockMemoryStoreResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
