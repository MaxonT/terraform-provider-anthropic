// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*ComplianceSettingsResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Whether the Compliance API is turned on for the organization.\n\nDestroying this resource removes it from the Terraform state but does not change it in the API. To turn the Compliance API off, apply `state = \"disabled\"` before you remove the resource.",
		Attributes: map[string]schema.Attribute{
			"state": schema.StringAttribute{
				Description: "Desired state. Accepts the string shorthand \"enabled\" or \"disabled\" in place of the object form; the response always returns the canonical object form.\nAvailable values: \"enabled\", \"disabled\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("enabled", "disabled"),
				},
			},
		},
	}
}

func (r *ComplianceSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ComplianceSettingsResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
