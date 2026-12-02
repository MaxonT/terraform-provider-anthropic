// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_channel

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaClaudeTagSlackChannelDataSourceModel struct {
	ID               types.String                                                               `tfsdk:"id" path:"id,computed_optional" json:"id,computed"`
	IncludeInherited types.Bool                                                                 `tfsdk:"include_inherited" query:"include_inherited,optional"`
	Betas            customfield.List[types.String]                                             `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt        timetypes.RFC3339                                                          `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt        timetypes.RFC3339                                                          `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Settings         customfield.NestedObject[BetaClaudeTagSlackChannelSettingsDataSourceModel] `tfsdk:"settings" json:"settings,computed"`
	Slack            customfield.NestedObject[BetaClaudeTagSlackChannelSlackDataSourceModel]    `tfsdk:"slack" json:"slack,computed"`
	Sources          customfield.NestedObject[BetaClaudeTagSlackChannelSourcesDataSourceModel]  `tfsdk:"sources" json:"sources,computed"`
	FindOneBy        *BetaClaudeTagSlackChannelFindOneByDataSourceModel                         `tfsdk:"find_one_by"`
}

func (m *BetaClaudeTagSlackChannelDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationClaudeTagSlackChannelGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeTagSlackChannelGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.IncludeInherited.IsNull() {
		params.IncludeInherited = param.NewOpt(m.IncludeInherited.ValueBool())
	}

	return
}

func (m *BetaClaudeTagSlackChannelDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationClaudeTagSlackChannelListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeTagSlackChannelListParams{
		SlackWorkspaceID: m.FindOneBy.SlackWorkspaceID.ValueString(),
		Betas:            customfield.Strings(m.Betas),
	}

	if !m.IncludeInherited.IsNull() {
		params.IncludeInherited = param.NewOpt(m.IncludeInherited.ValueBool())
	}
	if !m.FindOneBy.SlackChannelID.IsNull() {
		params.SlackChannelID = param.NewOpt(m.FindOneBy.SlackChannelID.ValueString())
	}

	return
}

type BetaClaudeTagSlackChannelSettingsDataSourceModel struct {
	Enabled       types.Bool                `tfsdk:"enabled" json:"enabled,computed"`
	EnvironmentID types.String              `tfsdk:"environment_id" json:"environment_id,computed"`
	GuestPolicy   types.String              `tfsdk:"guest_policy" json:"guest_policy,computed,discriminator_only"`
	Instructions  customfield.TrimmedString `tfsdk:"instructions" json:"instructions,computed"`
	Model         types.String              `tfsdk:"model" json:"model,computed"`
	ReplyMode     types.String              `tfsdk:"reply_mode" json:"reply_mode,computed,discriminator_only"`
}

type BetaClaudeTagSlackChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesDataSourceModel struct {
	Enabled       customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModel]          `tfsdk:"enabled" json:"enabled,computed"`
	EnvironmentID customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModel]    `tfsdk:"environment_id" json:"environment_id,computed"`
	GuestPolicy   customfield.NestedObject[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModel]      `tfsdk:"guest_policy" json:"guest_policy,computed"`
	Instructions  customfield.NestedObjectList[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModel] `tfsdk:"instructions" json:"instructions,computed"`
	Model         customfield.NestedObject[BetaClaudeTagSlackChannelSourcesModelDataSourceModel]            `tfsdk:"model" json:"model,computed"`
	ReplyMode     customfield.NestedObject[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModel]        `tfsdk:"reply_mode" json:"reply_mode,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnabledSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnvironmentIDSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesGuestPolicySlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicySlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesInstructionsSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesModelDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesModelDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesModelSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesReplyModeSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelFindOneByDataSourceModel struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" query:"slack_workspace_id,required"`
	SlackChannelID   types.String `tfsdk:"slack_channel_id" query:"slack_channel_id,optional"`
}

func (u *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "slack_channel":
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackChannel == nil {
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackGridChannel)
		}
		return apijson.Unmarshal(raw, u.SlackGridChannel)
	default:
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
	}
	return nil
}

func (u *BetaClaudeTagSlackChannelSourcesEnabledDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SlackChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackChannel)
	case u.SlackWorkspace != nil:
		return apijson.UnmarshalComputed(raw, u.SlackWorkspace)
	case u.SlackParentChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackParentChannel)
	case u.SlackDefault != nil:
		return apijson.UnmarshalComputed(raw, u.SlackDefault)
	case u.Default != nil:
		return apijson.UnmarshalComputed(raw, u.Default)
	case u.SlackGridChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackGridChannel)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaClaudeTagSlackChannelSourcesEnabledDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModel](state)
	switch {
	case u.SlackChannel != nil:
		return apijson.MarshalVariant(u.SlackChannel, prior, "SlackChannel", update, "type", "slack_channel")
	case u.SlackWorkspace != nil:
		return apijson.MarshalVariant(u.SlackWorkspace, prior, "SlackWorkspace", update, "type", "slack_workspace")
	case u.SlackParentChannel != nil:
		return apijson.MarshalVariant(u.SlackParentChannel, prior, "SlackParentChannel", update, "type", "slack_parent_channel")
	case u.SlackDefault != nil:
		return apijson.MarshalVariant(u.SlackDefault, prior, "SlackDefault", update, "type", "slack_default")
	case u.Default != nil:
		return apijson.MarshalVariant(u.Default, prior, "Default", update, "type", "default")
	case u.SlackGridChannel != nil:
		return apijson.MarshalVariant(u.SlackGridChannel, prior, "SlackGridChannel", update, "type", "slack_grid_channel")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "slack_channel":
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackChannel == nil {
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackGridChannel)
		}
		return apijson.Unmarshal(raw, u.SlackGridChannel)
	default:
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
	}
	return nil
}

func (u *BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SlackChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackChannel)
	case u.SlackWorkspace != nil:
		return apijson.UnmarshalComputed(raw, u.SlackWorkspace)
	case u.SlackParentChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackParentChannel)
	case u.SlackDefault != nil:
		return apijson.UnmarshalComputed(raw, u.SlackDefault)
	case u.Default != nil:
		return apijson.UnmarshalComputed(raw, u.Default)
	case u.SlackGridChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackGridChannel)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModel](state)
	switch {
	case u.SlackChannel != nil:
		return apijson.MarshalVariant(u.SlackChannel, prior, "SlackChannel", update, "type", "slack_channel")
	case u.SlackWorkspace != nil:
		return apijson.MarshalVariant(u.SlackWorkspace, prior, "SlackWorkspace", update, "type", "slack_workspace")
	case u.SlackParentChannel != nil:
		return apijson.MarshalVariant(u.SlackParentChannel, prior, "SlackParentChannel", update, "type", "slack_parent_channel")
	case u.SlackDefault != nil:
		return apijson.MarshalVariant(u.SlackDefault, prior, "SlackDefault", update, "type", "slack_default")
	case u.Default != nil:
		return apijson.MarshalVariant(u.Default, prior, "Default", update, "type", "default")
	case u.SlackGridChannel != nil:
		return apijson.MarshalVariant(u.SlackGridChannel, prior, "SlackGridChannel", update, "type", "slack_grid_channel")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "slack_channel":
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackChannel == nil {
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackGridChannel)
		}
		return apijson.Unmarshal(raw, u.SlackGridChannel)
	default:
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
	}
	return nil
}

func (u *BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SlackChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackChannel)
	case u.SlackWorkspace != nil:
		return apijson.UnmarshalComputed(raw, u.SlackWorkspace)
	case u.SlackParentChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackParentChannel)
	case u.SlackDefault != nil:
		return apijson.UnmarshalComputed(raw, u.SlackDefault)
	case u.Default != nil:
		return apijson.UnmarshalComputed(raw, u.Default)
	case u.SlackGridChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackGridChannel)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModel](state)
	switch {
	case u.SlackChannel != nil:
		return apijson.MarshalVariant(u.SlackChannel, prior, "SlackChannel", update, "type", "slack_channel")
	case u.SlackWorkspace != nil:
		return apijson.MarshalVariant(u.SlackWorkspace, prior, "SlackWorkspace", update, "type", "slack_workspace")
	case u.SlackParentChannel != nil:
		return apijson.MarshalVariant(u.SlackParentChannel, prior, "SlackParentChannel", update, "type", "slack_parent_channel")
	case u.SlackDefault != nil:
		return apijson.MarshalVariant(u.SlackDefault, prior, "SlackDefault", update, "type", "slack_default")
	case u.Default != nil:
		return apijson.MarshalVariant(u.Default, prior, "Default", update, "type", "default")
	case u.SlackGridChannel != nil:
		return apijson.MarshalVariant(u.SlackGridChannel, prior, "SlackGridChannel", update, "type", "slack_grid_channel")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "slack_channel":
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackChannel == nil {
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackGridChannel)
		}
		return apijson.Unmarshal(raw, u.SlackGridChannel)
	default:
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
	}
	return nil
}

func (u *BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SlackChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackChannel)
	case u.SlackWorkspace != nil:
		return apijson.UnmarshalComputed(raw, u.SlackWorkspace)
	case u.SlackParentChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackParentChannel)
	case u.SlackDefault != nil:
		return apijson.UnmarshalComputed(raw, u.SlackDefault)
	case u.Default != nil:
		return apijson.UnmarshalComputed(raw, u.Default)
	case u.SlackGridChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackGridChannel)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModel](state)
	switch {
	case u.SlackChannel != nil:
		return apijson.MarshalVariant(u.SlackChannel, prior, "SlackChannel", update, "type", "slack_channel")
	case u.SlackWorkspace != nil:
		return apijson.MarshalVariant(u.SlackWorkspace, prior, "SlackWorkspace", update, "type", "slack_workspace")
	case u.SlackParentChannel != nil:
		return apijson.MarshalVariant(u.SlackParentChannel, prior, "SlackParentChannel", update, "type", "slack_parent_channel")
	case u.SlackDefault != nil:
		return apijson.MarshalVariant(u.SlackDefault, prior, "SlackDefault", update, "type", "slack_default")
	case u.Default != nil:
		return apijson.MarshalVariant(u.Default, prior, "Default", update, "type", "default")
	case u.SlackGridChannel != nil:
		return apijson.MarshalVariant(u.SlackGridChannel, prior, "SlackGridChannel", update, "type", "slack_grid_channel")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaClaudeTagSlackChannelSourcesModelDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "slack_channel":
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackChannel == nil {
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesModelDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackGridChannel)
		}
		return apijson.Unmarshal(raw, u.SlackGridChannel)
	default:
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
	}
	return nil
}

func (u *BetaClaudeTagSlackChannelSourcesModelDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SlackChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackChannel)
	case u.SlackWorkspace != nil:
		return apijson.UnmarshalComputed(raw, u.SlackWorkspace)
	case u.SlackParentChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackParentChannel)
	case u.SlackDefault != nil:
		return apijson.UnmarshalComputed(raw, u.SlackDefault)
	case u.Default != nil:
		return apijson.UnmarshalComputed(raw, u.Default)
	case u.SlackGridChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackGridChannel)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaClaudeTagSlackChannelSourcesModelDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesModelDataSourceModel](state)
	switch {
	case u.SlackChannel != nil:
		return apijson.MarshalVariant(u.SlackChannel, prior, "SlackChannel", update, "type", "slack_channel")
	case u.SlackWorkspace != nil:
		return apijson.MarshalVariant(u.SlackWorkspace, prior, "SlackWorkspace", update, "type", "slack_workspace")
	case u.SlackParentChannel != nil:
		return apijson.MarshalVariant(u.SlackParentChannel, prior, "SlackParentChannel", update, "type", "slack_parent_channel")
	case u.SlackDefault != nil:
		return apijson.MarshalVariant(u.SlackDefault, prior, "SlackDefault", update, "type", "slack_default")
	case u.Default != nil:
		return apijson.MarshalVariant(u.Default, prior, "Default", update, "type", "default")
	case u.SlackGridChannel != nil:
		return apijson.MarshalVariant(u.SlackGridChannel, prior, "SlackGridChannel", update, "type", "slack_grid_channel")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "slack_channel":
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackChannel == nil {
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackGridChannel)
		}
		return apijson.Unmarshal(raw, u.SlackGridChannel)
	default:
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
	}
	return nil
}

func (u *BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SlackChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackChannel)
	case u.SlackWorkspace != nil:
		return apijson.UnmarshalComputed(raw, u.SlackWorkspace)
	case u.SlackParentChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackParentChannel)
	case u.SlackDefault != nil:
		return apijson.UnmarshalComputed(raw, u.SlackDefault)
	case u.Default != nil:
		return apijson.UnmarshalComputed(raw, u.Default)
	case u.SlackGridChannel != nil:
		return apijson.UnmarshalComputed(raw, u.SlackGridChannel)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModel](state)
	switch {
	case u.SlackChannel != nil:
		return apijson.MarshalVariant(u.SlackChannel, prior, "SlackChannel", update, "type", "slack_channel")
	case u.SlackWorkspace != nil:
		return apijson.MarshalVariant(u.SlackWorkspace, prior, "SlackWorkspace", update, "type", "slack_workspace")
	case u.SlackParentChannel != nil:
		return apijson.MarshalVariant(u.SlackParentChannel, prior, "SlackParentChannel", update, "type", "slack_parent_channel")
	case u.SlackDefault != nil:
		return apijson.MarshalVariant(u.SlackDefault, prior, "SlackDefault", update, "type", "slack_default")
	case u.Default != nil:
		return apijson.MarshalVariant(u.Default, prior, "Default", update, "type", "default")
	case u.SlackGridChannel != nil:
		return apijson.MarshalVariant(u.SlackGridChannel, prior, "SlackGridChannel", update, "type", "slack_grid_channel")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
