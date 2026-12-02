// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package external_key

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*ExternalKeyResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "CMEK external key config belonging to the caller's organization.\n\nConfigs are organization-scoped. Workspaces attach to a config; once any\nworkspace references it, the provider fields become effectively immutable\n(existing encrypted data needs the config for decrypt).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the external key config: a tagged ID prefixed `ekey_`, or, on Claude Platform on AWS, an AWS KMS key's ARN.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"user_profile_id": schema.StringAttribute{
				Description:   "ID of a user profile to bind the key to. A user profile represents one of your customers: bind a customer's key to that customer's user profile. A key bound to a user profile can only be attached to a Workspace that has the same user profile, and the binding cannot be changed later. Omit this field only for your organization's own key, never a customer's. A key created without a user profile ID can't be attached to a Workspace that has a user profile, and you can't add one to the key later.\n\nChanging it replaces the key, and the API refuses to delete a key that a workspace, active or archived, has as its `external_key_id`. For such a key the plan still shows a replacement, but the apply fails at the delete, and the key and the workspace stay as they are. For another user profile, declare another `anthropic_external_key` resource.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"provider_config": schema.SingleNestedAttribute{
				Description: "KMS provider identity and auth coordinates.\n\nIt can be changed only while no workspace, active or archived, has this key as its `external_key_id`. After that the plan still shows an update, but the API refuses it and the apply fails. A Google Cloud key's provider and `key_name` can never be changed.\n\nOn Claude Platform on AWS (`platform = \"aws\"`), a change replaces the key instead.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"aws": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("kms_arn")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("gcp"), path.MatchRelative().AtParent().AtName("azure")),
						},
						Attributes: map[string]schema.Attribute{
							"kms_arn": schema.StringAttribute{
								Description: "Full ARN of the AWS KMS key. On Claude Platform on AWS, alias ARNs are rejected, and your organization's own key must be a single-Region key.",
								Optional:    true,
							},
							"region": schema.StringAttribute{
								Description: "AWS region. Derived from `kms_arn` if omitted.",
								Computed:    true,
								Optional:    true,
							},
						},
					},
					"gcp": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("key_name")),
						},
						Attributes: map[string]schema.Attribute{
							"key_name": schema.StringAttribute{
								Description: "Full resource name of the Cloud KMS key.",
								Optional:    true,
							},
						},
					},
					"azure": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(
								path.MatchRelative().AtName("key_name"),
								path.MatchRelative().AtName("tenant_id"),
								path.MatchRelative().AtName("vault_uri"),
							),
						},
						Attributes: map[string]schema.Attribute{
							"key_name": schema.StringAttribute{
								Description: "Name of the key within the vault.",
								Optional:    true,
							},
							"tenant_id": schema.StringAttribute{
								Description: "Azure AD tenant ID.",
								Optional:    true,
							},
							"vault_uri": schema.StringAttribute{
								Description: "Key Vault data-plane URI — `https://{vault-name}.vault.azure.net` or `https://{hsm-name}.managedhsm.azure.net`.",
								Optional:    true,
							},
							"client_id": schema.StringAttribute{
								Description: "Azure AD application (client) ID. Omit to use Anthropic's multitenant app. Provide only if using a single-tenant app registration in the customer's directory.",
								Optional:    true,
							},
						},
					},
				},
			},
			"display_name": schema.StringAttribute{
				Description:   "Human-friendly display name.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"geo": schema.StringAttribute{
				Description: "Data residency geo. Only `us` is supported.\n\nIt can be changed only while no workspace, active or archived, has this key as its `external_key_id`. After that the plan still shows an update, but the API refuses it and the apply fails.\nAvailable values: \"us\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("us"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"attachment": schema.StringAttribute{
				Description: "Whether any workspace uses this config to encrypt its data — counting live and archived workspaces (an archived workspace's data remains encrypted under the config), excluding deleted ones. Only an attached config is used by the encryption path; an `unattached` config is inert and can be deleted.\nAvailable values: \"attached\", \"unattached\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("attached", "unattached"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *ExternalKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ExternalKeyResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
