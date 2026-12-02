// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_agent

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaAgentDataSourceModel struct {
	ID                types.String                                                        `tfsdk:"id" path:"agent_id,computed" json:"id,computed"`
	AgentID           types.String                                                        `tfsdk:"agent_id" path:"agent_id,required"`
	Version           types.Int64                                                         `tfsdk:"version" query:"version,computed_optional" json:"version,computed"`
	Betas             customfield.List[types.String]                                      `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt        timetypes.RFC3339                                                   `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                                   `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                                                        `tfsdk:"description" json:"description,computed"`
	Name              types.String                                                        `tfsdk:"name" json:"name,computed"`
	System            types.String                                                        `tfsdk:"system" json:"system,computed"`
	UpdatedAt         timetypes.RFC3339                                                   `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Metadata          customfield.Map[types.String]                                       `tfsdk:"metadata" json:"metadata,computed"`
	ExecutionIdentity customfield.NestedObject[BetaAgentExecutionIdentityDataSourceModel] `tfsdk:"execution_identity" json:"execution_identity,computed"`
	MCPServers        customfield.NestedObjectList[BetaAgentMCPServersDataSourceModel]    `tfsdk:"mcp_servers" json:"mcp_servers,computed"`
	Model             customfield.NestedObject[BetaAgentModelDataSourceModel]             `tfsdk:"model" json:"model,computed"`
	Multiagent        customfield.NestedObject[BetaAgentMultiagentDataSourceModel]        `tfsdk:"multiagent" json:"multiagent,computed"`
	Skills            customfield.NestedObjectList[BetaAgentSkillsDataSourceModel]        `tfsdk:"skills" json:"skills,computed"`
	Tools             customfield.NestedObjectList[BetaAgentToolsDataSourceModel]         `tfsdk:"tools" json:"tools,computed"`
}

func (m *BetaAgentDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaAgentGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaAgentGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.Version.IsNull() {
		params.Version = param.NewOpt(m.Version.ValueInt64())
	}

	return
}

type BetaAgentExecutionIdentityDataSourceModel struct {
	AWSRole        *BetaAgentExecutionIdentityDataSourceModelAWSRole        `tfsdk:"aws_role" json:"aws_role,computed"`
	ServiceAccount *BetaAgentExecutionIdentityDataSourceModelServiceAccount `tfsdk:"service_account" json:"service_account,computed"`
}

type BetaAgentExecutionIdentityDataSourceModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,computed"`
}

type BetaAgentExecutionIdentityDataSourceModelServiceAccount struct {
}

type BetaAgentMCPServersDataSourceModel struct {
	URL *BetaAgentMCPServersDataSourceModelURL `tfsdk:"url" json:"url,computed"`
}

type BetaAgentMCPServersDataSourceModelURL struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
	URL  types.String `tfsdk:"url" json:"url,computed,sensitive"`
}

type BetaAgentModelDataSourceModel struct {
	ID           types.String `tfsdk:"id" json:"id,computed"`
	Effort       types.String `tfsdk:"effort" json:"effort,computed,discriminator_only"`
	InferenceGeo types.String `tfsdk:"inference_geo" json:"inference_geo,computed"`
	Speed        types.String `tfsdk:"speed" json:"speed,computed"`
}

type BetaAgentMultiagentDataSourceModel struct {
	Coordinator        *BetaAgentMultiagentDataSourceModelCoordinator        `tfsdk:"coordinator" json:"coordinator,computed"`
	Multiagent20261001 *BetaAgentMultiagentDataSourceModelMultiagent20261001 `tfsdk:"multiagent_20261001" json:"multiagent_20261001,computed"`
}

type BetaAgentMultiagentDataSourceModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaAgentMultiagentCoordinatorAgentsDataSourceModel] `tfsdk:"agents" json:"agents,computed"`
}

type BetaAgentMultiagentCoordinatorAgentsDataSourceModel struct {
	Agent   *BetaAgentMultiagentCoordinatorAgentsDataSourceModelAgent   `tfsdk:"agent" json:"agent,computed"`
	Advisor *BetaAgentMultiagentCoordinatorAgentsDataSourceModelAdvisor `tfsdk:"advisor" json:"advisor,computed"`
}

type BetaAgentMultiagentCoordinatorAgentsDataSourceModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentMultiagentCoordinatorAgentsDataSourceModelAdvisor struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentMultiagentDataSourceModelMultiagent20261001 struct {
	Advisor   customfield.NestedObject[BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel]   `tfsdk:"advisor" json:"advisor,computed"`
	Subagents customfield.NestedObject[BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel] `tfsdk:"subagents" json:"subagents,computed"`
	Workflows customfield.NestedObject[BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel] `tfsdk:"workflows" json:"workflows,computed"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelEnabled struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelEnabled struct {
	InlineAgents     types.String                                                                                                       `tfsdk:"inline_agents" json:"inline_agents,computed,discriminator_only"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled struct {
	InlineAgents     types.String                                                                                                       `tfsdk:"inline_agents" json:"inline_agents,computed,discriminator_only"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled struct {
}

type BetaAgentSkillsDataSourceModel struct {
	Anthropic *BetaAgentSkillsDataSourceModelAnthropic `tfsdk:"anthropic" json:"anthropic,computed"`
	Custom    *BetaAgentSkillsDataSourceModelCustom    `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentSkillsDataSourceModelAnthropic struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentSkillsDataSourceModelCustom struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentToolsDataSourceModel struct {
	AgentToolset20260401 *BetaAgentToolsDataSourceModelAgentToolset20260401 `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,computed"`
	MCPToolset           *BetaAgentToolsDataSourceModelMCPToolset           `tfsdk:"mcp_toolset" json:"mcp_toolset,computed"`
	Custom               *BetaAgentToolsDataSourceModelCustom               `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentToolsDataSourceModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentToolsAgentToolset20260401DefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel struct {
	Bash      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelBash      `tfsdk:"bash" json:"bash,computed"`
	Edit      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit      `tfsdk:"edit" json:"edit,computed"`
	Read      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelRead      `tfsdk:"read" json:"read,computed"`
	Write     *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite     `tfsdk:"write" json:"write,computed"`
	Glob      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob      `tfsdk:"glob" json:"glob,computed"`
	Grep      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep      `tfsdk:"grep" json:"grep,computed"`
	WebFetch  *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,computed"`
	WebSearch *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch `tfsdk:"web_search" json:"web_search,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelBash struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelRead struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch struct {
	Enabled          types.Bool                                                                                           `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String                                                                                         `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
	URLSources       customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel] `tfsdk:"url_sources" json:"url_sources,computed"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                           `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                           `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	MaxContentTokens types.Int64                                                                                          `tfsdk:"max_content_tokens" json:"max_content_tokens,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel struct {
	ClientToolResults customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel] `tfsdk:"client_tool_results" json:"client_tool_results,computed"`
	ServerToolResults customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel] `tfsdk:"server_tool_results" json:"server_tool_results,computed"`
	UserInput         types.String                                                                                                          `tfsdk:"user_input" json:"user_input,computed,discriminator_only"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel struct {
	All    *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel struct {
	All    *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch struct {
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String                                                                                            `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                              `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                              `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	UserLocation     customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel] `tfsdk:"user_location" json:"user_location,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel struct {
	City     types.String `tfsdk:"city" json:"city,computed"`
	Country  types.String `tfsdk:"country" json:"country,computed"`
	Region   types.String `tfsdk:"region" json:"region,computed"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,computed"`
}

type BetaAgentToolsAgentToolset20260401DefaultConfigDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsDataSourceModelMCPToolset struct {
	Configs       customfield.NestedObjectList[BetaAgentToolsMCPToolsetConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentToolsMCPToolsetDefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
	MCPServerName types.String                                                                   `tfsdk:"mcp_server_name" json:"mcp_server_name,computed"`
}

type BetaAgentToolsMCPToolsetConfigsDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	Name             types.String `tfsdk:"name" json:"name,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsMCPToolsetDefaultConfigDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentToolsDataSourceModelCustom struct {
	Description types.String         `tfsdk:"description" json:"description,computed"`
	InputSchema jsontypes.Normalized `tfsdk:"input_schema" json:"input_schema,computed"`
	Name        types.String         `tfsdk:"name" json:"name,computed"`
}

func (u *BetaAgentExecutionIdentityDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AWSRole = new(BetaAgentExecutionIdentityDataSourceModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	case "service_account":
		u.AWSRole = nil
		if u.ServiceAccount == nil {
			u.ServiceAccount = new(BetaAgentExecutionIdentityDataSourceModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.AWSRole = nil
		u.ServiceAccount = nil
	}
	return nil
}

func (u *BetaAgentExecutionIdentityDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentExecutionIdentityDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentExecutionIdentityDataSourceModel](state)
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

func (u *BetaAgentMCPServersDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "url":

		if u.URL == nil {
			u.URL = new(BetaAgentMCPServersDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	default:
		u.URL = nil
	}
	return nil
}

func (u *BetaAgentMCPServersDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMCPServersDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMCPServersDataSourceModel](state)
	switch {
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Coordinator = new(BetaAgentMultiagentDataSourceModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	case "multiagent_20261001":
		u.Coordinator = nil
		if u.Multiagent20261001 == nil {
			u.Multiagent20261001 = new(BetaAgentMultiagentDataSourceModelMultiagent20261001)
		}
		return apijson.Unmarshal(raw, u.Multiagent20261001)
	default:
		u.Coordinator = nil
		u.Multiagent20261001 = nil
	}
	return nil
}

func (u *BetaAgentMultiagentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentMultiagentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentDataSourceModel](state)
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

func (u *BetaAgentMultiagentCoordinatorAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":
		u.Advisor = nil
		if u.Agent == nil {
			u.Agent = new(BetaAgentMultiagentCoordinatorAgentsDataSourceModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "advisor":
		u.Agent = nil
		if u.Advisor == nil {
			u.Advisor = new(BetaAgentMultiagentCoordinatorAgentsDataSourceModelAdvisor)
		}
		return apijson.Unmarshal(raw, u.Advisor)
	default:
		u.Agent = nil
		u.Advisor = nil
	}
	return nil
}

func (u *BetaAgentMultiagentCoordinatorAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	case u.Advisor != nil:
		return apijson.UnmarshalComputed(raw, u.Advisor)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentCoordinatorAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentCoordinatorAgentsDataSourceModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	case u.Advisor != nil:
		return apijson.MarshalVariant(u.Advisor, prior, "Advisor", update, "type", "advisor")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel](state)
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

func (u *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel](state)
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

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel](state)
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

func (u *BetaAgentSkillsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Anthropic = new(BetaAgentSkillsDataSourceModelAnthropic)
		}
		return apijson.Unmarshal(raw, u.Anthropic)
	case "custom":
		u.Anthropic = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentSkillsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.Anthropic = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentSkillsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentSkillsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentSkillsDataSourceModel](state)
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

func (u *BetaAgentToolsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AgentToolset20260401 = new(BetaAgentToolsDataSourceModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaAgentToolsDataSourceModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentToolsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentToolsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Bash = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelBash)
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
			u.Edit = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit)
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
			u.Read = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelRead)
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
			u.Write = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite)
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
			u.Glob = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob)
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
			u.Grep = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep)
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
			u.WebFetch = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch)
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
			u.WebSearch = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel](state)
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
