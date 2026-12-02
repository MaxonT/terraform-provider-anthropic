// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_agent

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaAgentModel struct {
	ID                types.String                                              `tfsdk:"id" json:"id,computed"`
	Name              types.String                                              `tfsdk:"name" json:"name,required"`
	Model             *BetaAgentModelModel                                      `tfsdk:"model" json:"model,required"`
	Description       types.String                                              `tfsdk:"description" json:"description,optional"`
	System            types.String                                              `tfsdk:"system" json:"system,optional"`
	Metadata          customfield.Map[types.String]                             `tfsdk:"metadata" json:"metadata,optional"`
	MCPServers        customfield.NestedObjectList[BetaAgentMCPServersModel]    `tfsdk:"mcp_servers" json:"mcp_servers,optional"`
	Multiagent        *BetaAgentMultiagentModel                                 `tfsdk:"multiagent" json:"multiagent,optional"`
	Skills            customfield.NestedObjectList[BetaAgentSkillsModel]        `tfsdk:"skills" json:"skills,optional"`
	Tools             customfield.NestedObjectList[BetaAgentToolsModel]         `tfsdk:"tools" json:"tools,optional"`
	ExecutionIdentity customfield.NestedObject[BetaAgentExecutionIdentityModel] `tfsdk:"execution_identity" json:"execution_identity,computed_optional"`
	Betas             customfield.List[types.String]                            `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt        timetypes.RFC3339                                         `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                         `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt         timetypes.RFC3339                                         `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Version           types.Int64                                               `tfsdk:"version" json:"version,computed,force_encode,encode_state_for_unknown"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaAgentModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaAgentModel) MarshalJSONForUpdate(state BetaAgentModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaAgentModelModel struct {
	ID           types.String `tfsdk:"id" json:"id,required"`
	Effort       types.String `tfsdk:"effort" json:"effort,computed_optional,discriminator_only"`
	InferenceGeo types.String `tfsdk:"inference_geo" json:"inference_geo,optional"`
	Speed        types.String `tfsdk:"speed" json:"speed,computed_optional"`
}

type BetaAgentMCPServersModel struct {
	URL *BetaAgentMCPServersModelURL `tfsdk:"url" json:"url,required"`
}

type BetaAgentMCPServersModelURL struct {
	Name types.String `tfsdk:"name" json:"name,optional"`
	URL  types.String `tfsdk:"url" json:"url,optional"`
}

type BetaAgentMultiagentModel struct {
	Coordinator        *BetaAgentMultiagentModelCoordinator        `tfsdk:"coordinator" json:"coordinator,optional"`
	Multiagent20261001 *BetaAgentMultiagentModelMultiagent20261001 `tfsdk:"multiagent_20261001" json:"multiagent_20261001,optional"`
}

type BetaAgentMultiagentModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaAgentMultiagentCoordinatorAgentsModel] `tfsdk:"agents" json:"agents,optional"`
}

type BetaAgentMultiagentCoordinatorAgentsModel struct {
	Agent   *BetaAgentMultiagentCoordinatorAgentsModelAgent   `tfsdk:"agent" json:"agent,optional"`
	Self    *BetaAgentMultiagentCoordinatorAgentsModelSelf    `tfsdk:"self" json:"self,optional,no_refresh"`
	Advisor *BetaAgentMultiagentCoordinatorAgentsModelAdvisor `tfsdk:"advisor" json:"advisor,optional"`
}

type BetaAgentMultiagentCoordinatorAgentsModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,optional"`
	Version types.Int64  `tfsdk:"version" json:"version,computed_optional"`
}

type BetaAgentMultiagentCoordinatorAgentsModelSelf struct {
}

type BetaAgentMultiagentCoordinatorAgentsModelAdvisor struct {
	Model types.String `tfsdk:"model" json:"model,optional"`
}

type BetaAgentMultiagentModelMultiagent20261001 struct {
	Advisor   customfield.NestedObject[BetaAgentMultiagentMultiagent20261001AdvisorModel]   `tfsdk:"advisor" json:"advisor,computed_optional"`
	Subagents customfield.NestedObject[BetaAgentMultiagentMultiagent20261001SubagentsModel] `tfsdk:"subagents" json:"subagents,computed_optional"`
	Workflows customfield.NestedObject[BetaAgentMultiagentMultiagent20261001WorkflowsModel] `tfsdk:"workflows" json:"workflows,computed_optional"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001AdvisorModelEnabled  `tfsdk:"enabled" json:"enabled,optional"`
	Disabled *BetaAgentMultiagentMultiagent20261001AdvisorModelDisabled `tfsdk:"disabled" json:"disabled,optional"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorModelEnabled struct {
	Model types.String `tfsdk:"model" json:"model,optional"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001SubagentsModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001SubagentsModelEnabled  `tfsdk:"enabled" json:"enabled,optional"`
	Disabled *BetaAgentMultiagentMultiagent20261001SubagentsModelDisabled `tfsdk:"disabled" json:"disabled,optional"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsModelEnabled struct {
	InlineAgents     types.String                                                                                             `tfsdk:"inline_agents" json:"inline_agents,computed_optional,discriminator_only"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModel] `tfsdk:"predefined_agents" json:"predefined_agents,optional"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModel struct {
	Agent *BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModelAgent `tfsdk:"agent" json:"agent,optional"`
	Self  *BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModelSelf  `tfsdk:"self" json:"self,optional,no_refresh"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,optional"`
	Version types.Int64  `tfsdk:"version" json:"version,computed_optional"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModelSelf struct {
}

type BetaAgentMultiagentMultiagent20261001SubagentsModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001WorkflowsModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001WorkflowsModelEnabled  `tfsdk:"enabled" json:"enabled,optional"`
	Disabled *BetaAgentMultiagentMultiagent20261001WorkflowsModelDisabled `tfsdk:"disabled" json:"disabled,optional"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsModelEnabled struct {
	InlineAgents     types.String                                                                                             `tfsdk:"inline_agents" json:"inline_agents,computed_optional,discriminator_only"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModel] `tfsdk:"predefined_agents" json:"predefined_agents,optional"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModel struct {
	Agent *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModelAgent `tfsdk:"agent" json:"agent,optional"`
	Self  *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModelSelf  `tfsdk:"self" json:"self,optional,no_refresh"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,optional"`
	Version types.Int64  `tfsdk:"version" json:"version,computed_optional"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModelSelf struct {
}

type BetaAgentMultiagentMultiagent20261001WorkflowsModelDisabled struct {
}

type BetaAgentSkillsModel struct {
	Anthropic *BetaAgentSkillsModelAnthropic `tfsdk:"anthropic" json:"anthropic,optional"`
	Custom    *BetaAgentSkillsModelCustom    `tfsdk:"custom" json:"custom,optional"`
}

type BetaAgentSkillsModelAnthropic struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,optional"`
	Version types.String `tfsdk:"version" json:"version,computed_optional"`
}

type BetaAgentSkillsModelCustom struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,optional"`
	Version types.String `tfsdk:"version" json:"version,computed_optional"`
}

type BetaAgentToolsModel struct {
	AgentToolset20260401 *BetaAgentToolsModelAgentToolset20260401 `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,optional"`
	MCPToolset           *BetaAgentToolsModelMCPToolset           `tfsdk:"mcp_toolset" json:"mcp_toolset,optional"`
	Custom               *BetaAgentToolsModelCustom               `tfsdk:"custom" json:"custom,optional"`
}

type BetaAgentToolsModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaAgentToolsAgentToolset20260401DefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModel struct {
	Bash      *BetaAgentToolsAgentToolset20260401ConfigsModelBash      `tfsdk:"bash" json:"bash,optional"`
	Edit      *BetaAgentToolsAgentToolset20260401ConfigsModelEdit      `tfsdk:"edit" json:"edit,optional"`
	Read      *BetaAgentToolsAgentToolset20260401ConfigsModelRead      `tfsdk:"read" json:"read,optional"`
	Write     *BetaAgentToolsAgentToolset20260401ConfigsModelWrite     `tfsdk:"write" json:"write,optional"`
	Glob      *BetaAgentToolsAgentToolset20260401ConfigsModelGlob      `tfsdk:"glob" json:"glob,optional"`
	Grep      *BetaAgentToolsAgentToolset20260401ConfigsModelGrep      `tfsdk:"grep" json:"grep,optional"`
	WebFetch  *BetaAgentToolsAgentToolset20260401ConfigsModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,optional"`
	WebSearch *BetaAgentToolsAgentToolset20260401ConfigsModelWebSearch `tfsdk:"web_search" json:"web_search,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelBash struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelEdit struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelRead struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelWrite struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelGlob struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelGrep struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelWebFetch struct {
	AllowedDomains   customfield.List[customfield.DomainString]                        `tfsdk:"allowed_domains" json:"allowed_domains,optional"`
	BlockedDomains   customfield.List[customfield.DomainString]                        `tfsdk:"blocked_domains" json:"blocked_domains,optional"`
	Enabled          types.Bool                                                        `tfsdk:"enabled" json:"enabled,computed_optional"`
	MaxContentTokens types.Int64                                                       `tfsdk:"max_content_tokens" json:"max_content_tokens,optional"`
	PermissionPolicy types.String                                                      `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
	URLSources       *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesModel `tfsdk:"url_sources" json:"url_sources,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesModel struct {
	ClientToolResults *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel `tfsdk:"client_tool_results" json:"client_tool_results,optional"`
	ServerToolResults *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel `tfsdk:"server_tool_results" json:"server_tool_results,optional"`
	UserInput         types.String                                                                       `tfsdk:"user_input" json:"user_input,optional,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel struct {
	All    *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll    `tfsdk:"all" json:"all,optional"`
	None   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone   `tfsdk:"none" json:"none,optional"`
	Only   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly   `tfsdk:"only" json:"only,optional"`
	Except *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept `tfsdk:"except" json:"except,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel struct {
	All    *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll    `tfsdk:"all" json:"all,optional"`
	None   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone   `tfsdk:"none" json:"none,optional"`
	Only   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly   `tfsdk:"only" json:"only,optional"`
	Except *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept `tfsdk:"except" json:"except,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaAgentToolsAgentToolset20260401ConfigsModelWebSearch struct {
	AllowedDomains   customfield.List[customfield.DomainString]                           `tfsdk:"allowed_domains" json:"allowed_domains,optional"`
	BlockedDomains   customfield.List[customfield.DomainString]                           `tfsdk:"blocked_domains" json:"blocked_domains,optional"`
	Enabled          types.Bool                                                           `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String                                                         `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
	UserLocation     *BetaAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationModel `tfsdk:"user_location" json:"user_location,optional"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationModel struct {
	City     types.String `tfsdk:"city" json:"city,optional"`
	Country  types.String `tfsdk:"country" json:"country,optional"`
	Region   types.String `tfsdk:"region" json:"region,optional"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,optional"`
	Type     string       `tfsdk:"-" json:"type" default:"approximate"`
}

type BetaAgentToolsAgentToolset20260401DefaultConfigModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsModelMCPToolset struct {
	MCPServerName types.String                                                         `tfsdk:"mcp_server_name" json:"mcp_server_name,optional"`
	Configs       customfield.NestedObjectList[BetaAgentToolsMCPToolsetConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaAgentToolsMCPToolsetDefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaAgentToolsMCPToolsetConfigsModel struct {
	Name             types.String `tfsdk:"name" json:"name,required"`
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsMCPToolsetDefaultConfigModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaAgentToolsModelCustom struct {
	Description types.String         `tfsdk:"description" json:"description,optional"`
	InputSchema jsontypes.Normalized `tfsdk:"input_schema" json:"input_schema,optional"`
	Name        types.String         `tfsdk:"name" json:"name,optional"`
}

type BetaAgentExecutionIdentityModel struct {
	AWSRole        *BetaAgentExecutionIdentityModelAWSRole        `tfsdk:"aws_role" json:"aws_role,optional"`
	ServiceAccount *BetaAgentExecutionIdentityModelServiceAccount `tfsdk:"service_account" json:"service_account,optional"`
}

type BetaAgentExecutionIdentityModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,optional"`
}

type BetaAgentExecutionIdentityModelServiceAccount struct {
}

func (u *BetaAgentMCPServersModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "url":

		if u.URL == nil {
			u.URL = new(BetaAgentMCPServersModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	default:
		u.URL = nil
	}
	return nil
}

func (u *BetaAgentMCPServersModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMCPServersModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMCPServersModel](state)
	switch {
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "coordinator":
		u.Multiagent20261001 = nil
		if u.Coordinator == nil {
			u.Coordinator = new(BetaAgentMultiagentModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	case "multiagent_20261001":
		u.Coordinator = nil
		if u.Multiagent20261001 == nil {
			u.Multiagent20261001 = new(BetaAgentMultiagentModelMultiagent20261001)
		}
		return apijson.Unmarshal(raw, u.Multiagent20261001)
	default:
		u.Coordinator = nil
		u.Multiagent20261001 = nil
	}
	return nil
}

func (u *BetaAgentMultiagentModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Coordinator != nil:
		return apijson.UnmarshalComputed(raw, u.Coordinator)
	case u.Multiagent20261001 != nil:
		return apijson.UnmarshalComputed(raw, u.Multiagent20261001)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentModel](state)
	switch {
	case u.Coordinator != nil:
		return apijson.MarshalVariant(u.Coordinator, prior, "Coordinator", update, "type", "coordinator")
	case u.Multiagent20261001 != nil:
		return apijson.MarshalVariant(u.Multiagent20261001, prior, "Multiagent20261001", update, "type", "multiagent_20261001")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentCoordinatorAgentsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	if u.Self != nil {
		return nil
	}
	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":
		u.Self = nil
		u.Advisor = nil
		if u.Agent == nil {
			u.Agent = new(BetaAgentMultiagentCoordinatorAgentsModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "self":
		u.Agent = nil
		u.Advisor = nil
		if u.Self == nil {
			u.Self = new(BetaAgentMultiagentCoordinatorAgentsModelSelf)
		}
		return apijson.Unmarshal(raw, u.Self)
	case "advisor":
		u.Agent = nil
		u.Self = nil
		if u.Advisor == nil {
			u.Advisor = new(BetaAgentMultiagentCoordinatorAgentsModelAdvisor)
		}
		return apijson.Unmarshal(raw, u.Advisor)
	default:
		u.Agent = nil
		u.Self = nil
		u.Advisor = nil
	}
	return nil
}

func (u *BetaAgentMultiagentCoordinatorAgentsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	case u.Self != nil:
		return apijson.UnmarshalComputed(raw, u.Self)
	case u.Advisor != nil:
		return apijson.UnmarshalComputed(raw, u.Advisor)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentCoordinatorAgentsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentCoordinatorAgentsModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	case u.Self != nil:
		return apijson.MarshalVariant(u.Self, prior, "Self", update, "type", "self")
	case u.Advisor != nil:
		return apijson.MarshalVariant(u.Advisor, prior, "Advisor", update, "type", "advisor")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001AdvisorModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001AdvisorModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001AdvisorModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001AdvisorModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001AdvisorModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001AdvisorModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001SubagentsModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001SubagentsModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001SubagentsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001SubagentsModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	if u.Self != nil {
		return nil
	}
	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":
		u.Self = nil
		if u.Agent == nil {
			u.Agent = new(BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "self":
		u.Agent = nil
		if u.Self == nil {
			u.Self = new(BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModelSelf)
		}
		return apijson.Unmarshal(raw, u.Self)
	default:
		u.Agent = nil
		u.Self = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	case u.Self != nil:
		return apijson.UnmarshalComputed(raw, u.Self)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	case u.Self != nil:
		return apijson.MarshalVariant(u.Self, prior, "Self", update, "type", "self")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001WorkflowsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001WorkflowsModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	if u.Self != nil {
		return nil
	}
	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":
		u.Self = nil
		if u.Agent == nil {
			u.Agent = new(BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "self":
		u.Agent = nil
		if u.Self == nil {
			u.Self = new(BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModelSelf)
		}
		return apijson.Unmarshal(raw, u.Self)
	default:
		u.Agent = nil
		u.Self = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	case u.Self != nil:
		return apijson.UnmarshalComputed(raw, u.Self)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	case u.Self != nil:
		return apijson.MarshalVariant(u.Self, prior, "Self", update, "type", "self")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentSkillsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "anthropic":
		u.Custom = nil
		if u.Anthropic == nil {
			u.Anthropic = new(BetaAgentSkillsModelAnthropic)
		}
		return apijson.Unmarshal(raw, u.Anthropic)
	case "custom":
		u.Anthropic = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentSkillsModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.Anthropic = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentSkillsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Anthropic != nil:
		return apijson.UnmarshalComputed(raw, u.Anthropic)
	case u.Custom != nil:
		return apijson.UnmarshalComputed(raw, u.Custom)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentSkillsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentSkillsModel](state)
	switch {
	case u.Anthropic != nil:
		return apijson.MarshalVariant(u.Anthropic, prior, "Anthropic", update, "type", "anthropic")
	case u.Custom != nil:
		return apijson.MarshalVariant(u.Custom, prior, "Custom", update, "type", "custom")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentToolsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent_toolset_20260401":
		u.MCPToolset = nil
		u.Custom = nil
		if u.AgentToolset20260401 == nil {
			u.AgentToolset20260401 = new(BetaAgentToolsModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaAgentToolsModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentToolsModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentToolsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AgentToolset20260401 != nil:
		return apijson.UnmarshalComputed(raw, u.AgentToolset20260401)
	case u.MCPToolset != nil:
		return apijson.UnmarshalComputed(raw, u.MCPToolset)
	case u.Custom != nil:
		return apijson.UnmarshalComputed(raw, u.Custom)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentToolsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsModel](state)
	switch {
	case u.AgentToolset20260401 != nil:
		return apijson.MarshalVariant(u.AgentToolset20260401, prior, "AgentToolset20260401", update, "type", "agent_toolset_20260401")
	case u.MCPToolset != nil:
		return apijson.MarshalVariant(u.MCPToolset, prior, "MCPToolset", update, "type", "mcp_toolset")
	case u.Custom != nil:
		return apijson.MarshalVariant(u.Custom, prior, "Custom", update, "type", "custom")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "bash":
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Bash == nil {
			u.Bash = new(BetaAgentToolsAgentToolset20260401ConfigsModelBash)
		}
		return apijson.Unmarshal(raw, u.Bash)
	case "edit":
		u.Bash = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Edit == nil {
			u.Edit = new(BetaAgentToolsAgentToolset20260401ConfigsModelEdit)
		}
		return apijson.Unmarshal(raw, u.Edit)
	case "read":
		u.Bash = nil
		u.Edit = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Read == nil {
			u.Read = new(BetaAgentToolsAgentToolset20260401ConfigsModelRead)
		}
		return apijson.Unmarshal(raw, u.Read)
	case "write":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Write == nil {
			u.Write = new(BetaAgentToolsAgentToolset20260401ConfigsModelWrite)
		}
		return apijson.Unmarshal(raw, u.Write)
	case "glob":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Glob == nil {
			u.Glob = new(BetaAgentToolsAgentToolset20260401ConfigsModelGlob)
		}
		return apijson.Unmarshal(raw, u.Glob)
	case "grep":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Grep == nil {
			u.Grep = new(BetaAgentToolsAgentToolset20260401ConfigsModelGrep)
		}
		return apijson.Unmarshal(raw, u.Grep)
	case "web_fetch":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebSearch = nil
		if u.WebFetch == nil {
			u.WebFetch = new(BetaAgentToolsAgentToolset20260401ConfigsModelWebFetch)
		}
		return apijson.Unmarshal(raw, u.WebFetch)
	case "web_search":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		if u.WebSearch == nil {
			u.WebSearch = new(BetaAgentToolsAgentToolset20260401ConfigsModelWebSearch)
		}
		return apijson.Unmarshal(raw, u.WebSearch)
	default:
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Bash != nil:
		return apijson.UnmarshalComputed(raw, u.Bash)
	case u.Edit != nil:
		return apijson.UnmarshalComputed(raw, u.Edit)
	case u.Read != nil:
		return apijson.UnmarshalComputed(raw, u.Read)
	case u.Write != nil:
		return apijson.UnmarshalComputed(raw, u.Write)
	case u.Glob != nil:
		return apijson.UnmarshalComputed(raw, u.Glob)
	case u.Grep != nil:
		return apijson.UnmarshalComputed(raw, u.Grep)
	case u.WebFetch != nil:
		return apijson.UnmarshalComputed(raw, u.WebFetch)
	case u.WebSearch != nil:
		return apijson.UnmarshalComputed(raw, u.WebSearch)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentToolsAgentToolset20260401ConfigsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsModel](state)
	switch {
	case u.Bash != nil:
		return apijson.MarshalVariant(u.Bash, prior, "Bash", update, "name", "bash", "type", "bash")
	case u.Edit != nil:
		return apijson.MarshalVariant(u.Edit, prior, "Edit", update, "name", "edit", "type", "edit")
	case u.Read != nil:
		return apijson.MarshalVariant(u.Read, prior, "Read", update, "name", "read", "type", "read")
	case u.Write != nil:
		return apijson.MarshalVariant(u.Write, prior, "Write", update, "name", "write", "type", "write")
	case u.Glob != nil:
		return apijson.MarshalVariant(u.Glob, prior, "Glob", update, "name", "glob", "type", "glob")
	case u.Grep != nil:
		return apijson.MarshalVariant(u.Grep, prior, "Grep", update, "name", "grep", "type", "grep")
	case u.WebFetch != nil:
		return apijson.MarshalVariant(u.WebFetch, prior, "WebFetch", update, "name", "web_fetch", "type", "web_fetch")
	case u.WebSearch != nil:
		return apijson.MarshalVariant(u.WebSearch, prior, "WebSearch", update, "name", "web_search", "type", "web_search")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "all":
		u.None = nil
		u.Only = nil
		u.Except = nil
		if u.All == nil {
			u.All = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept)
		}
		return apijson.Unmarshal(raw, u.Except)
	default:
		u.All = nil
		u.None = nil
		u.Only = nil
		u.Except = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.All != nil:
		return apijson.UnmarshalComputed(raw, u.All)
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	case u.Only != nil:
		return apijson.UnmarshalComputed(raw, u.Only)
	case u.Except != nil:
		return apijson.UnmarshalComputed(raw, u.Except)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel](state)
	switch {
	case u.All != nil:
		return apijson.MarshalVariant(u.All, prior, "All", update, "type", "all")
	case u.None != nil:
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	case u.Only != nil:
		return apijson.MarshalVariant(u.Only, prior, "Only", update, "type", "only")
	case u.Except != nil:
		return apijson.MarshalVariant(u.Except, prior, "Except", update, "type", "except")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "all":
		u.None = nil
		u.Only = nil
		u.Except = nil
		if u.All == nil {
			u.All = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept)
		}
		return apijson.Unmarshal(raw, u.Except)
	default:
		u.All = nil
		u.None = nil
		u.Only = nil
		u.Except = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.All != nil:
		return apijson.UnmarshalComputed(raw, u.All)
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	case u.Only != nil:
		return apijson.UnmarshalComputed(raw, u.Only)
	case u.Except != nil:
		return apijson.UnmarshalComputed(raw, u.Except)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel](state)
	switch {
	case u.All != nil:
		return apijson.MarshalVariant(u.All, prior, "All", update, "type", "all")
	case u.None != nil:
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	case u.Only != nil:
		return apijson.MarshalVariant(u.Only, prior, "Only", update, "type", "only")
	case u.Except != nil:
		return apijson.MarshalVariant(u.Except, prior, "Except", update, "type", "except")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentExecutionIdentityModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_role":
		u.ServiceAccount = nil
		if u.AWSRole == nil {
			u.AWSRole = new(BetaAgentExecutionIdentityModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	case "service_account":
		u.AWSRole = nil
		if u.ServiceAccount == nil {
			u.ServiceAccount = new(BetaAgentExecutionIdentityModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.AWSRole = nil
		u.ServiceAccount = nil
	}
	return nil
}

func (u *BetaAgentExecutionIdentityModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSRole != nil:
		return apijson.UnmarshalComputed(raw, u.AWSRole)
	case u.ServiceAccount != nil:
		return apijson.UnmarshalComputed(raw, u.ServiceAccount)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentExecutionIdentityModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentExecutionIdentityModel](state)
	switch {
	case u.AWSRole != nil:
		return apijson.MarshalVariant(u.AWSRole, prior, "AWSRole", update, "type", "aws_role")
	case u.ServiceAccount != nil:
		return apijson.MarshalVariant(u.ServiceAccount, prior, "ServiceAccount", update, "type", "service_account")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
