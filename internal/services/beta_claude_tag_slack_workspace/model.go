// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_workspace

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaClaudeTagSlackWorkspaceModel struct {
	ID        types.String                                                      `tfsdk:"id" path:"id,required"`
	Settings  *BetaClaudeTagSlackWorkspaceSettingsModel                         `tfsdk:"settings" json:"settings,required"`
	Betas     customfield.List[types.String]                                    `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt timetypes.RFC3339                                                 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt timetypes.RFC3339                                                 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Slack     customfield.NestedObject[BetaClaudeTagSlackWorkspaceSlackModel]   `tfsdk:"slack" json:"slack,computed"`
	Sources   customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesModel] `tfsdk:"sources" json:"sources,computed"`
}

func (m BetaClaudeTagSlackWorkspaceModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalForTakeover(m)
}

func (m BetaClaudeTagSlackWorkspaceModel) MarshalJSONForUpdate(state BetaClaudeTagSlackWorkspaceModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type BetaClaudeTagSlackWorkspaceSettingsModel struct {
	Enabled       types.Bool                `tfsdk:"enabled" json:"enabled,optional"`
	EnvironmentID types.String              `tfsdk:"environment_id" json:"environment_id,optional"`
	GuestPolicy   types.String              `tfsdk:"guest_policy" json:"guest_policy,optional,discriminator_only"`
	Instructions  customfield.TrimmedString `tfsdk:"instructions" json:"instructions,optional"`
	Model         types.String              `tfsdk:"model" json:"model,optional"`
	ReplyMode     types.String              `tfsdk:"reply_mode" json:"reply_mode,computed_optional,discriminator_only"`
}

type BetaClaudeTagSlackWorkspaceSlackModel struct {
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesModel struct {
	Enabled       customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesEnabledModel]          `tfsdk:"enabled" json:"enabled,computed"`
	EnvironmentID customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModel]    `tfsdk:"environment_id" json:"environment_id,computed"`
	GuestPolicy   customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModel]      `tfsdk:"guest_policy" json:"guest_policy,computed"`
	Instructions  customfield.NestedObjectList[BetaClaudeTagSlackWorkspaceSourcesInstructionsModel] `tfsdk:"instructions" json:"instructions,computed"`
	Model         customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesModelModel]            `tfsdk:"model" json:"model,computed"`
	ReplyMode     customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesReplyModeModel]        `tfsdk:"reply_mode" json:"reply_mode,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledModel struct {
	SlackChannel       *BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackWorkspaceSourcesEnabledModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledModelDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesEnabledSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnabledSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModel struct {
	SlackChannel       *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModel struct {
	SlackChannel       *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesGuestPolicySlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesGuestPolicySlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsModel struct {
	SlackChannel       *BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackWorkspaceSourcesInstructionsModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsModelDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesInstructionsSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesInstructionsSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesModelModel struct {
	SlackChannel       *BetaClaudeTagSlackWorkspaceSourcesModelModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackWorkspaceSourcesModelModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackWorkspaceSourcesModelModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackWorkspaceSourcesModelModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackWorkspaceSourcesModelModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackWorkspaceSourcesModelModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesModelModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesModelModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesModelModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesModelModelSlackDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesModelModelDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesModelModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesModelSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesModelSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeModel struct {
	SlackChannel       *BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackWorkspaceSourcesReplyModeModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeModelDefault struct {
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackWorkspaceSourcesReplyModeSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackWorkspaceSourcesReplyModeSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

func (u *BetaClaudeTagSlackWorkspaceSourcesEnabledModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackWorkspaceSourcesEnabledModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesEnabledModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackWorkspaceSourcesEnabledModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackWorkspaceSourcesEnabledModel](state)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModel](state)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModel](state)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesInstructionsModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackWorkspaceSourcesInstructionsModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesInstructionsModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackWorkspaceSourcesInstructionsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackWorkspaceSourcesInstructionsModel](state)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesModelModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackWorkspaceSourcesModelModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackWorkspaceSourcesModelModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackWorkspaceSourcesModelModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackWorkspaceSourcesModelModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackWorkspaceSourcesModelModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackWorkspaceSourcesModelModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesModelModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackWorkspaceSourcesModelModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackWorkspaceSourcesModelModel](state)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesReplyModeModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackWorkspaceSourcesReplyModeModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackWorkspaceSourcesReplyModeModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackWorkspaceSourcesReplyModeModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackWorkspaceSourcesReplyModeModel](state)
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
