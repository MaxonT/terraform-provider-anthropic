// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_organization_webhook

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaOrganizationWebhookResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A webhook endpoint that belongs to the organization rather than to one of its workspaces: an HTTPS URL that receives a signed request for each event it subscribes to.\n\nIt needs an organization-level credential. The API returns a 404 if Anthropic has not enabled the feature for your organization, or if the `org:admin` token is tied to a workspace other than the default one.\n\nThe signing secret is not an attribute, so Terraform does not store it. After the endpoint is created, regenerate the secret with the API (`POST /v1/organizations/webhooks/{webhook_endpoint_id}/regenerate_signing_secret`, with the resource's `id`) and store the value it returns. Deliveries can start as soon as the endpoint is created, so the receiver cannot verify them until the secret is regenerated and stored. A replacement creates a new endpoint with a new secret, so regenerate the secret again after one.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "ID of the webhook endpoint.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"url": schema.StringAttribute{
				Description: "The HTTPS URL that deliveries are sent to.",
				Required:    true,
			},
			"enabled_events": schema.SetAttribute{
				Description: "The event types to deliver to the endpoint. Must list at least one.",
				Required:    true,
				ElementType: types.StringType,
			},
			"description": schema.StringAttribute{
				Description:   "Notes about the endpoint. Removing `description` from the configuration keeps the current value; to clear it, set it to `\"\"`.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description:   "A short label for the endpoint. Removing `name` from the configuration keeps the current value; to clear it, set it to `\"\"`.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `webhooks-2026-10-07` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description:   "When the endpoint was created, in RFC 3339 format.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"disabled_reason": schema.StringAttribute{
				Description:   "Why Anthropic disabled the endpoint automatically. An empty string when the endpoint is enabled, or when you disabled it.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"state": schema.StringAttribute{
				Description: "Whether deliveries are sent to the endpoint.\n\nTerraform does not change `state`. To disable an endpoint, or to enable it again after the API disables it (`disabled_reason` says why), use the API.\nAvailable values: \"disabled\", \"enabled\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("disabled", "enabled"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "When the endpoint was last changed, in RFC 3339 format.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaOrganizationWebhookResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaOrganizationWebhookResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
