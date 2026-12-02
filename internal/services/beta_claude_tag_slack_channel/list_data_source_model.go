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

type BetaClaudeTagSlackChannelsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaClaudeTagSlackChannelsItemsDataSourceModel] `json:"data,computed"`
}

type BetaClaudeTagSlackChannelsDataSourceModel struct {
	SlackWorkspaceID types.String                                                                 `tfsdk:"slack_workspace_id" query:"slack_workspace_id,required"`
	IncludeInherited types.Bool                                                                   `tfsdk:"include_inherited" query:"include_inherited,optional"`
	SlackChannelID   types.String                                                                 `tfsdk:"slack_channel_id" query:"slack_channel_id,optional"`
	Betas            customfield.List[types.String]                                               `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems         types.Int64                                                                  `tfsdk:"max_items"`
	Items            customfield.NestedObjectList[BetaClaudeTagSlackChannelsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaClaudeTagSlackChannelsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationClaudeTagSlackChannelListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeTagSlackChannelListParams{
		SlackWorkspaceID: m.SlackWorkspaceID.ValueString(),
		Betas:            customfield.Strings(m.Betas),
	}

	if !m.IncludeInherited.IsNull() {
		params.IncludeInherited = param.NewOpt(m.IncludeInherited.ValueBool())
	}
	if !m.SlackChannelID.IsNull() {
		params.SlackChannelID = param.NewOpt(m.SlackChannelID.ValueString())
	}

	return
}

type BetaClaudeTagSlackChannelsItemsDataSourceModel struct {
	ID        types.String                                                                `tfsdk:"id" json:"id,computed"`
	CreatedAt timetypes.RFC3339                                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Settings  customfield.NestedObject[BetaClaudeTagSlackChannelsSettingsDataSourceModel] `tfsdk:"settings" json:"settings,computed"`
	Slack     customfield.NestedObject[BetaClaudeTagSlackChannelsSlackDataSourceModel]    `tfsdk:"slack" json:"slack,computed"`
	Sources   customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesDataSourceModel]  `tfsdk:"sources" json:"sources,computed"`
	UpdatedAt timetypes.RFC3339                                                           `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

type BetaClaudeTagSlackChannelsSettingsDataSourceModel struct {
	Enabled       types.Bool                `tfsdk:"enabled" json:"enabled,computed"`
	EnvironmentID types.String              `tfsdk:"environment_id" json:"environment_id,computed"`
	GuestPolicy   types.String              `tfsdk:"guest_policy" json:"guest_policy,computed,discriminator_only"`
	Instructions  customfield.TrimmedString `tfsdk:"instructions" json:"instructions,computed"`
	Model         types.String              `tfsdk:"model" json:"model,computed"`
	ReplyMode     types.String              `tfsdk:"reply_mode" json:"reply_mode,computed,discriminator_only"`
}

type BetaClaudeTagSlackChannelsSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesDataSourceModel struct {
	Enabled       customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModel]          `tfsdk:"enabled" json:"enabled,computed"`
	EnvironmentID customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModel]    `tfsdk:"environment_id" json:"environment_id,computed"`
	GuestPolicy   customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModel]      `tfsdk:"guest_policy" json:"guest_policy,computed"`
	Instructions  customfield.NestedObjectList[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModel] `tfsdk:"instructions" json:"instructions,computed"`
	Model         customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesModelDataSourceModel]            `tfsdk:"model" json:"model,computed"`
	ReplyMode     customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModel]        `tfsdk:"reply_mode" json:"reply_mode,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesEnabledSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnabledSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesEnvironmentIDSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelsSourcesEnvironmentIDSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesGuestPolicySlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelsSourcesGuestPolicySlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesInstructionsSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelsSourcesInstructionsSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesModelDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelsSourcesModelDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesModelDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesModelSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelsSourcesModelSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModel struct {
	SlackChannel       *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackChannel       `tfsdk:"slack_channel" json:"slack_channel,computed"`
	SlackWorkspace     *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackWorkspace     `tfsdk:"slack_workspace" json:"slack_workspace,computed"`
	SlackParentChannel *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackParentChannel `tfsdk:"slack_parent_channel" json:"slack_parent_channel,computed"`
	SlackDefault       *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackDefault       `tfsdk:"slack_default" json:"slack_default,computed"`
	Default            *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelDefault            `tfsdk:"default" json:"default,computed"`
	SlackGridChannel   *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackGridChannel   `tfsdk:"slack_grid_channel" json:"slack_grid_channel,computed"`
}

type BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackWorkspace struct {
	SlackWorkspaceID types.String `tfsdk:"slack_workspace_id" json:"slack_workspace_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackParentChannel struct {
	SlackChannelID types.String `tfsdk:"slack_channel_id" json:"slack_channel_id,computed"`
}

type BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelDefault struct {
}

type BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackGridChannel struct {
	Slack customfield.NestedObject[BetaClaudeTagSlackChannelsSourcesReplyModeSlackGridChannelSlackDataSourceModel] `tfsdk:"slack" json:"slack,computed"`
}

type BetaClaudeTagSlackChannelsSourcesReplyModeSlackGridChannelSlackDataSourceModel struct {
	ChannelID   types.String `tfsdk:"channel_id" json:"channel_id,computed"`
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

func (u *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModel](state)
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

func (u *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModel](state)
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

func (u *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModel](state)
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

func (u *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModel](state)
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

func (u *BetaClaudeTagSlackChannelsSourcesModelDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelsSourcesModelDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelsSourcesModelDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelsSourcesModelDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelsSourcesModelDataSourceModel](state)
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

func (u *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.SlackChannel = new(BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackChannel)
		}
		return apijson.Unmarshal(raw, u.SlackChannel)
	case "slack_workspace":
		u.SlackChannel = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackWorkspace == nil {
			u.SlackWorkspace = new(BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackWorkspace)
		}
		return apijson.Unmarshal(raw, u.SlackWorkspace)
	case "slack_parent_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackDefault = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackParentChannel == nil {
			u.SlackParentChannel = new(BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackParentChannel)
		}
		return apijson.Unmarshal(raw, u.SlackParentChannel)
	case "slack_default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.Default = nil
		u.SlackGridChannel = nil
		if u.SlackDefault == nil {
			u.SlackDefault = new(BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackDefault)
		}
		return apijson.Unmarshal(raw, u.SlackDefault)
	case "default":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.SlackGridChannel = nil
		if u.Default == nil {
			u.Default = new(BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelDefault)
		}
		return apijson.Unmarshal(raw, u.Default)
	case "slack_grid_channel":
		u.SlackChannel = nil
		u.SlackWorkspace = nil
		u.SlackParentChannel = nil
		u.SlackDefault = nil
		u.Default = nil
		if u.SlackGridChannel == nil {
			u.SlackGridChannel = new(BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackGridChannel)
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

func (u *BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModel](state)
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
