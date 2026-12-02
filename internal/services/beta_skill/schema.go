// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Hand-written schema for anthropic_beta_skill: files are `file { path, content }`
// or `file { path, source }` blocks (a set — order is not significant). See
// model.go.
package beta_skill

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Description: "A Claude skill: a directory of files with a `SKILL.md` at its root. This is the beta version of `anthropic_skill`. " +
			"Changing a file publishes a new version. " +
			"Changing the `name` in `SKILL.md`, together with its directory, replaces the skill. " +
			"Destroying or replacing the skill deletes every published version. " +
			"If someone publishes a version outside Terraform, the next apply publishes your files again.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique identifier for the skill.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"display_name": schema.StringAttribute{
				Description: "Single-line label for the skill, at most 255 characters. Defaults to the `name` in `SKILL.md`. " +
					"Changing it replaces the skill, which deletes every published version.",
				Optional: true,
				// The server derives a name when none is given, so the value is
				// computed too; it is fixed at creation (not editable through the
				// versions API), so only a change to the CONFIGURED value replaces.
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"deletion_protection": protection.Attribute(),
			"created_at": schema.StringAttribute{
				Description:   "When the skill was created.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"latest_version_id": schema.StringAttribute{
				Description:   "ID of the skill's newest version.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"source": schema.StringAttribute{
				Description:   "Where the skill comes from: `custom` for a skill that Terraform manages.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"type": schema.StringAttribute{
				Description:   "Object type.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "When the skill (its latest version) was last updated.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"source_sha256": schema.MapAttribute{
				Description: "The SHA-256 of each file whose content comes from `source`, as lowercase hex, keyed by the file's `path`.",
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
				Computed:    true,
			},
		},
		Blocks: map[string]schema.Block{
			"file": schema.SetNestedBlock{
				Description: "A file in the skill. Put all files in one top-level directory, with `SKILL.md` at its root. " +
					"Declare every file, because a new version contains only the files declared here.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"path": schema.StringAttribute{
							Description: "Path of the file in the skill, such as `\"my-skill/SKILL.md\"`.",
							Required:    true,
						},
						"content": schema.StringAttribute{
							Description: "The file's content as UTF-8 text. Set exactly one of `content` and `source`.",
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("source")),
							},
						},
						"source": schema.StringAttribute{
							Description: "Path of a file on disk to upload, such as `\"${path.module}/files/template.xlsx\"`. " +
								"Use it for binary or large files. State stores only the file's SHA-256. " +
								"Set exactly one of `content` and `source`.",
							Optional: true,
						},
					},
				},
			},
		},
	}
}

func (r *BetaSkillResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}
