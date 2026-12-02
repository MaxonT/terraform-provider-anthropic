// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaSkillModel struct {
	ID            types.String                   `tfsdk:"id" json:"id,computed"`
	Files         []BetaSkillFileModel           `tfsdk:"file" json:"-"`
	DisplayName   types.String                   `tfsdk:"display_name" json:"display_name,computed_optional"`
	Betas         customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt     types.String                   `tfsdk:"created_at" json:"created_at,computed"`
	LatestVersion types.String                   `tfsdk:"latest_version_id" json:"latest_version_id,computed"`
	Source        types.String                   `tfsdk:"source" json:"source,computed"`
	Type          types.String                   `tfsdk:"type" json:"type,computed"`
	UpdatedAt     types.String                   `tfsdk:"updated_at" json:"updated_at,computed"`
	SourceSHA256  customfield.Map[types.String]  `tfsdk:"source_sha256" json:"source_sha256,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

// BetaSkillFileModel is one uploaded file: its path relative to the skill's root
// directory (a SKILL.md must live at the root) and its content, given as text
// (Content) or read from a file on disk (Source). Exactly one of the two is set.
type BetaSkillFileModel struct {
	Path    types.String `tfsdk:"path"`
	Content types.String `tfsdk:"content"`
	Source  types.String `tfsdk:"source"`
}
