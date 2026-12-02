// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_channel

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaClaudeTagSlackChannelModel struct {
	ID        types.String                                                    `tfsdk:"id" json:"id,computed"`
	Slack     *BetaClaudeTagSlackChannelSlackModel                            `tfsdk:"slack" json:"slack,required,create_only"`
	Settings  *BetaClaudeTagSlackChannelSettingsModel                         `tfsdk:"settings" json:"settings,required"`
	Betas     customfield.List[types.String]                                  `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt timetypes.RFC3339                                               `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt timetypes.RFC3339                                               `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Sources   customfield.NestedObject[BetaClaudeTagSlackChannelSourcesModel] `tfsdk:"sources" json:"sources,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaClaudeTagSlackChannelModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalForTakeover(m)
}

func (m BetaClaudeTagSlackChannelModel) MarshalJSONForUpdate(state BetaClaudeTagSlackChannelModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type BetaClaudeTagSlackChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,required"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,required"`
}

type BetaClaudeTagSlackChannelSettingsModel struct {
	Enabled       types.Bool                `tfsdk:"enabled" json:"enabled,optional"`
	EnvironmentID types.String              `tfsdk:"environment_id" json:"environment_id,optional"`
	GuestPolicy   types.String              `tfsdk:"guest_policy" json:"guest_policy,optional,discriminator_only"`
	Instructions  customfield.TrimmedString `tfsdk:"instructions" json:"instructions,optional"`
	Model         types.String              `tfsdk:"model" json:"model,optional"`
	ReplyMode     types.String              `tfsdk:"reply_mode" json:"reply_mode,computed_optional,discriminator_only"`
}

type BetaClaudeTagSlackChannelSourcesModel struct {
	Enabled       customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnabledModel]          `tfsdk:"enabled" json:"enabled,computed"`
	EnvironmentID customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnvironmentIDModel]    `tfsdk:"environment_id" json:"environment_id,computed"`
	GuestPolicy   customfield.NestedObject[BetaClaudeTagSlackChannelSourcesGuestPolicyModel]      `tfsdk:"guest_policy" json:"guest_policy,computed"`
	Instructions  customfield.NestedObjectList[BetaClaudeTagSlackChannelSourcesInstructionsModel] `tfsdk:"instructions" json:"instructions,computed"`
	Model         customfield.NestedObject[BetaClaudeTagSlackChannelSourcesModelModel]            `tfsdk:"model" json:"model,computed"`
	ReplyMode     customfield.NestedObject[BetaClaudeTagSlackChannelSourcesReplyModeModel]        `tfsdk:"reply_mode" json:"reply_mode,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesEnabledModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesEnabledModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesEnabledModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesEnabledModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesEnabledModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesEnabledModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnabledModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnabledModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnabledSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnabledSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesEnvironmentIDModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesEnvironmentIDSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesEnvironmentIDSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesGuestPolicyModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesGuestPolicySlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesGuestPolicySlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesInstructionsModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesInstructionsModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesInstructionsModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesInstructionsModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesInstructionsModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesInstructionsModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesInstructionsModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesInstructionsModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesInstructionsSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesInstructionsSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesModelModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesModelModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesModelModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesModelModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesModelModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesModelModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesModelModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesModelModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesModelSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesModelSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelSourcesReplyModeModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelSourcesReplyModeModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelSourcesReplyModeModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelSourcesReplyModeModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelSourcesReplyModeModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelSourcesReplyModeModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelSourcesReplyModeModelDefault struct {
}

type BetaClaudeTagSlackChannelSourcesReplyModeModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelSourcesReplyModeSlackGridChannelSlackModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelSourcesReplyModeSlackGridChannelSlackModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

func (u *BetaClaudeTagSlackChannelSourcesEnabledModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesEnabledModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesEnabledModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesEnabledModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesEnabledModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesEnabledModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesEnabledModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelSourcesEnabledModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelSourcesEnabledModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesEnabledModel](state)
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

func (u *BetaClaudeTagSlackChannelSourcesEnvironmentIDModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelSourcesEnvironmentIDModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelSourcesEnvironmentIDModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesEnvironmentIDModel](state)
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

func (u *BetaClaudeTagSlackChannelSourcesGuestPolicyModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesGuestPolicyModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelSourcesGuestPolicyModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelSourcesGuestPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesGuestPolicyModel](state)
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

func (u *BetaClaudeTagSlackChannelSourcesInstructionsModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesInstructionsModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesInstructionsModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesInstructionsModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesInstructionsModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesInstructionsModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesInstructionsModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelSourcesInstructionsModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelSourcesInstructionsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesInstructionsModel](state)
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

func (u *BetaClaudeTagSlackChannelSourcesModelModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesModelModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesModelModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesModelModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesModelModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesModelModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesModelModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelSourcesModelModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelSourcesModelModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesModelModel](state)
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

func (u *BetaClaudeTagSlackChannelSourcesReplyModeModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelSourcesReplyModeModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelSourcesReplyModeModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelSourcesReplyModeModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelSourcesReplyModeModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelSourcesReplyModeModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelSourcesReplyModeModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelSourcesReplyModeModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelSourcesReplyModeModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelSourcesReplyModeModel](state)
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
