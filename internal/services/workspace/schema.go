// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/customvalidator"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*WorkspaceResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "ID of the Workspace.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "Name of the Workspace.",
				Required:    true,
			},
			"tags": schema.MapAttribute{
				Description: "User-defined tags as string key-value pairs. Keys may not begin with `anthropic`.",
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"display_color": schema.StringAttribute{
				Description:   "Hex color code representing the Workspace in the Anthropic Console.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.CaseInsensitiveStringType{},
				PlanModifiers: []planmodifier.String{customfield.KeepNormalizedString[customfield.LowercaseNormalizer](), stringplanmodifier.UseStateForUnknown()},
			},
			"external_key_id": schema.StringAttribute{
				Description:   "ID of the customer-managed encryption key (CMEK) configuration to use for this\nWorkspace. Setting this field requires CMEK to be enabled for your\norganization. When set, data stored for this Workspace is encrypted with the\nreferenced key. Create key configurations with the External Keys API. On\nClaude Platform on AWS the value for an AWS KMS key is the key's ARN, and your\norganization's own key must be a single-Region key in the same Region as the\nWorkspace. If that key is outside the Workspace's AWS account, it can be attached\nonly by updating an active Workspace. On that platform the key is validated\nagainst this Workspace when it is attached, so a key-policy problem is reported\nas an error on this request. This field is write-once: once a key is attached to\na Workspace it cannot be detached or replaced. To rotate key material, rotate\nthe underlying key on your cloud KMS; the `external_key_id` stays the same.\n\nTo use a different value, create a new workspace, as another `anthropic_workspace` resource, and move over to it. A value that is not known until apply, such as the `id` of a resource that the same plan creates, passes the plan. If it turns out to be different, the apply fails and the workspace stays as it is.\n\nA workspace and its key must have the same user profile, or both have none.\nThis value cannot be changed once it is set: a plan that changes it fails.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), customfield.FixedOnceSet()},
			},
			"user_profile_id": schema.StringAttribute{
				Description:   "ID of a user profile to attach to the Workspace. Every inference request through the Workspace must then name this user profile; the API rejects a request that names none or a different one. The user profile can't be replaced or removed later; only deleting the user profile clears it.\n\nTo use a different value, create a new workspace, as another `anthropic_workspace` resource, and move over to it. A value that is not known until apply, such as the `id` of a resource that the same plan creates, passes the plan. If it turns out to be different, the apply fails and the workspace stays as it is.\n\nA workspace and its key must have the same user profile, or both have none.\nThis value cannot be changed once it is set: a plan that changes it fails.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), customfield.FixedOnceSet()},
			},
			"data_residency": schema.SingleNestedAttribute{
				Description: "Data residency configuration for the workspace. If omitted, defaults to `workspace_geo: \"us\"`, `allowed_inference_geos: \"unrestricted\"`, and `default_inference_geo: \"global\"`.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[WorkspaceDataResidencyModel](ctx),
				Attributes: map[string]schema.Attribute{
					"allowed_inference_geos": schema.ListAttribute{
						Description: "Permitted inference geo values. Defaults to 'unrestricted' if omitted, which allows all geos. Use the string 'unrestricted' to allow all geos, or a list of specific geos.\nHere the API value \"unrestricted\" is the one-element list `[\"unrestricted\"]`.",
						Computed:    true,
						Optional:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive(
									"global",
									"us",
									"unrestricted",
								),
							),
							customvalidator.SoleElement("unrestricted"),
						},
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"default_inference_geo": schema.StringAttribute{
						Description: "Default inference geo applied when requests omit the parameter. Defaults to 'global' if omitted. Must be a member of `allowed_inference_geos` unless `allowed_inference_geos` is `\"unrestricted\"`.\nAvailable values: \"global\", \"us\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("global", "us"),
						},
					},
					"workspace_geo": schema.StringAttribute{
						Description: "Geographic region for workspace data storage. Immutable after creation. Defaults to 'us' if omitted.\nAvailable values: \"us\".\nThis value can only be set when the resource is created: a plan that changes it fails.",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("us"),
						},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), customfield.FixedOnceSet()},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"deletion_protection": protection.Attribute(),
			"archived_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime string indicating when the Workspace was archived, or `null` if the Workspace is not archived.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"compartment_id": schema.StringAttribute{
				Description:   "Identifier for this Workspace's encryption compartment. When you configure an\nAWS KMS customer-managed encryption key (CMEK) that isn't bound to a user\nprofile, reference this value in your KMS key-policy condition so the key is\nscoped to this compartment. On GCP and Azure, Anthropic enforces the compartment\nbinding automatically; you do not need to reference this value in your key\nconfiguration. See the CMEK integration guide for the required key\nconfiguration; unless your organization is on Claude Platform on AWS, it\nincludes a separate value used during key validation. On Claude Platform on AWS\nthere is no separate validation value: your organization's own key is validated\nagainst this Workspace's own value when it is attached, so if its key policy\nuses the compartment condition, add this value to it before attaching the key.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime string indicating when the Workspace was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *WorkspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *WorkspaceResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
