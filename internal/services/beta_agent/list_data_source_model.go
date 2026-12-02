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

type BetaAgentsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaAgentsItemsDataSourceModel] `json:"data,computed"`
}

type BetaAgentsDataSourceModel struct {
	CreatedAtGte    timetypes.RFC3339                                            `tfsdk:"created_at_gte" query:"created_at[gte],optional" format:"date-time"`
	CreatedAtLte    timetypes.RFC3339                                            `tfsdk:"created_at_lte" query:"created_at[lte],optional" format:"date-time"`
	IncludeArchived types.Bool                                                   `tfsdk:"include_archived" query:"include_archived,optional"`
	Betas           customfield.List[types.String]                               `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                  `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaAgentsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaAgentsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaAgentListParams, diags diag.Diagnostics) {
	params = anthropic.BetaAgentListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.CreatedAtGte.IsNull() {
		mCreatedAtGte, errs := m.CreatedAtGte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtGte = param.NewOpt(mCreatedAtGte)
	}
	if !m.CreatedAtLte.IsNull() {
		mCreatedAtLte, errs := m.CreatedAtLte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtLte = param.NewOpt(mCreatedAtLte)
	}
	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaAgentsItemsDataSourceModel struct {
	ID                types.String                                                         `tfsdk:"id" json:"id,computed"`
	ArchivedAt        timetypes.RFC3339                                                    `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                                                         `tfsdk:"description" json:"description,computed"`
	ExecutionIdentity customfield.NestedObject[BetaAgentsExecutionIdentityDataSourceModel] `tfsdk:"execution_identity" json:"execution_identity,computed"`
	MCPServers        customfield.NestedObjectList[BetaAgentsMCPServersDataSourceModel]    `tfsdk:"mcp_servers" json:"mcp_servers,computed"`
	Metadata          customfield.Map[types.String]                                        `tfsdk:"metadata" json:"metadata,computed"`
	Model             customfield.NestedObject[BetaAgentsModelDataSourceModel]             `tfsdk:"model" json:"model,computed"`
	Multiagent        customfield.NestedObject[BetaAgentsMultiagentDataSourceModel]        `tfsdk:"multiagent" json:"multiagent,computed"`
	Name              types.String                                                         `tfsdk:"name" json:"name,computed"`
	Skills            customfield.NestedObjectList[BetaAgentsSkillsDataSourceModel]        `tfsdk:"skills" json:"skills,computed"`
	System            types.String                                                         `tfsdk:"system" json:"system,computed"`
	Tools             customfield.NestedObjectList[BetaAgentsToolsDataSourceModel]         `tfsdk:"tools" json:"tools,computed"`
	UpdatedAt         timetypes.RFC3339                                                    `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Version           types.Int64                                                          `tfsdk:"version" json:"version,computed,force_encode,encode_state_for_unknown"`
}

type BetaAgentsExecutionIdentityDataSourceModel struct {
	AWSRole        *BetaAgentsExecutionIdentityDataSourceModelAWSRole        `tfsdk:"aws_role" json:"aws_role,computed"`
	ServiceAccount *BetaAgentsExecutionIdentityDataSourceModelServiceAccount `tfsdk:"service_account" json:"service_account,computed"`
}

type BetaAgentsExecutionIdentityDataSourceModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,computed"`
}

type BetaAgentsExecutionIdentityDataSourceModelServiceAccount struct {
}

type BetaAgentsMCPServersDataSourceModel struct {
	URL *BetaAgentsMCPServersDataSourceModelURL `tfsdk:"url" json:"url,computed"`
}

type BetaAgentsMCPServersDataSourceModelURL struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
	URL  types.String `tfsdk:"url" json:"url,computed,sensitive"`
}

type BetaAgentsModelDataSourceModel struct {
	ID           types.String `tfsdk:"id" json:"id,computed"`
	Effort       types.String `tfsdk:"effort" json:"effort,computed,discriminator_only"`
	InferenceGeo types.String `tfsdk:"inference_geo" json:"inference_geo,computed"`
	Speed        types.String `tfsdk:"speed" json:"speed,computed"`
}

type BetaAgentsMultiagentDataSourceModel struct {
	Coordinator        *BetaAgentsMultiagentDataSourceModelCoordinator        `tfsdk:"coordinator" json:"coordinator,computed"`
	Multiagent20261001 *BetaAgentsMultiagentDataSourceModelMultiagent20261001 `tfsdk:"multiagent_20261001" json:"multiagent_20261001,computed"`
}

type BetaAgentsMultiagentDataSourceModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaAgentsMultiagentCoordinatorAgentsDataSourceModel] `tfsdk:"agents" json:"agents,computed"`
}

type BetaAgentsMultiagentCoordinatorAgentsDataSourceModel struct {
	Agent   *BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAgent   `tfsdk:"agent" json:"agent,computed"`
	Advisor *BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAdvisor `tfsdk:"advisor" json:"advisor,computed"`
}

type BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAdvisor struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentsMultiagentDataSourceModelMultiagent20261001 struct {
	Advisor   customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel]   `tfsdk:"advisor" json:"advisor,computed"`
	Subagents customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel] `tfsdk:"subagents" json:"subagents,computed"`
	Workflows customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel] `tfsdk:"workflows" json:"workflows,computed"`
}

type BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelEnabled struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelDisabled struct {
}

type BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelEnabled struct {
	InlineAgents     types.String                                                                                                        `tfsdk:"inline_agents" json:"inline_agents,computed,discriminator_only"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentsMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentsMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelDisabled struct {
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled struct {
	InlineAgents     types.String                                                                                                        `tfsdk:"inline_agents" json:"inline_agents,computed,discriminator_only"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled struct {
}

type BetaAgentsSkillsDataSourceModel struct {
	Anthropic *BetaAgentsSkillsDataSourceModelAnthropic `tfsdk:"anthropic" json:"anthropic,computed"`
	Custom    *BetaAgentsSkillsDataSourceModelCustom    `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentsSkillsDataSourceModelAnthropic struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsSkillsDataSourceModelCustom struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsToolsDataSourceModel struct {
	AgentToolset20260401 *BetaAgentsToolsDataSourceModelAgentToolset20260401 `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,computed"`
	MCPToolset           *BetaAgentsToolsDataSourceModelMCPToolset           `tfsdk:"mcp_toolset" json:"mcp_toolset,computed"`
	Custom               *BetaAgentsToolsDataSourceModelCustom               `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentsToolsDataSourceModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentsToolsAgentToolset20260401DefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel struct {
	Bash      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelBash      `tfsdk:"bash" json:"bash,computed"`
	Edit      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelEdit      `tfsdk:"edit" json:"edit,computed"`
	Read      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelRead      `tfsdk:"read" json:"read,computed"`
	Write     *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWrite     `tfsdk:"write" json:"write,computed"`
	Glob      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGlob      `tfsdk:"glob" json:"glob,computed"`
	Grep      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGrep      `tfsdk:"grep" json:"grep,computed"`
	WebFetch  *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,computed"`
	WebSearch *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebSearch `tfsdk:"web_search" json:"web_search,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelBash struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelEdit struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelRead struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWrite struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGlob struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGrep struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebFetch struct {
	Enabled          types.Bool                                                                                            `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String                                                                                          `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
	URLSources       customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel] `tfsdk:"url_sources" json:"url_sources,computed"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                            `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                            `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	MaxContentTokens types.Int64                                                                                           `tfsdk:"max_content_tokens" json:"max_content_tokens,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel struct {
	ClientToolResults customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel] `tfsdk:"client_tool_results" json:"client_tool_results,computed"`
	ServerToolResults customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel] `tfsdk:"server_tool_results" json:"server_tool_results,computed"`
	UserInput         types.String                                                                                                           `tfsdk:"user_input" json:"user_input,computed,discriminator_only"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel struct {
	All    *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel struct {
	All    *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebSearch struct {
	Enabled          types.Bool                                                                                               `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String                                                                                             `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                               `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                               `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	UserLocation     customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel] `tfsdk:"user_location" json:"user_location,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel struct {
	City     types.String `tfsdk:"city" json:"city,computed"`
	Country  types.String `tfsdk:"country" json:"country,computed"`
	Region   types.String `tfsdk:"region" json:"region,computed"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,computed"`
}

type BetaAgentsToolsAgentToolset20260401DefaultConfigDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsDataSourceModelMCPToolset struct {
	Configs       customfield.NestedObjectList[BetaAgentsToolsMCPToolsetConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentsToolsMCPToolsetDefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
	MCPServerName types.String                                                                    `tfsdk:"mcp_server_name" json:"mcp_server_name,computed"`
}

type BetaAgentsToolsMCPToolsetConfigsDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	Name             types.String `tfsdk:"name" json:"name,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsMCPToolsetDefaultConfigDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaAgentsToolsDataSourceModelCustom struct {
	Description types.String         `tfsdk:"description" json:"description,computed"`
	InputSchema jsontypes.Normalized `tfsdk:"input_schema" json:"input_schema,computed"`
	Name        types.String         `tfsdk:"name" json:"name,computed"`
}

func (u *BetaAgentsExecutionIdentityDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AWSRole = new(BetaAgentsExecutionIdentityDataSourceModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	case "service_account":
		u.AWSRole = nil
		if u.ServiceAccount == nil {
			u.ServiceAccount = new(BetaAgentsExecutionIdentityDataSourceModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.AWSRole = nil
		u.ServiceAccount = nil
	}
	return nil
}

func (u *BetaAgentsExecutionIdentityDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsExecutionIdentityDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsExecutionIdentityDataSourceModel](state)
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

func (u *BetaAgentsMCPServersDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "url":

		if u.URL == nil {
			u.URL = new(BetaAgentsMCPServersDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	default:
		u.URL = nil
	}
	return nil
}

func (u *BetaAgentsMCPServersDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentsMCPServersDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMCPServersDataSourceModel](state)
	switch {
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentsMultiagentDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Coordinator = new(BetaAgentsMultiagentDataSourceModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	case "multiagent_20261001":
		u.Coordinator = nil
		if u.Multiagent20261001 == nil {
			u.Multiagent20261001 = new(BetaAgentsMultiagentDataSourceModelMultiagent20261001)
		}
		return apijson.Unmarshal(raw, u.Multiagent20261001)
	default:
		u.Coordinator = nil
		u.Multiagent20261001 = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentDataSourceModel](state)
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

func (u *BetaAgentsMultiagentCoordinatorAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Agent = new(BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "advisor":
		u.Agent = nil
		if u.Advisor == nil {
			u.Advisor = new(BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAdvisor)
		}
		return apijson.Unmarshal(raw, u.Advisor)
	default:
		u.Agent = nil
		u.Advisor = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentCoordinatorAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentCoordinatorAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentCoordinatorAgentsDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel](state)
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

func (u *BetaAgentsSkillsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Anthropic = new(BetaAgentsSkillsDataSourceModelAnthropic)
		}
		return apijson.Unmarshal(raw, u.Anthropic)
	case "custom":
		u.Anthropic = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentsSkillsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.Anthropic = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentsSkillsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsSkillsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsSkillsDataSourceModel](state)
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

func (u *BetaAgentsToolsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AgentToolset20260401 = new(BetaAgentsToolsDataSourceModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaAgentsToolsDataSourceModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentsToolsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentsToolsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Bash = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelBash)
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
			u.Edit = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelEdit)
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
			u.Read = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelRead)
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
			u.Write = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWrite)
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
			u.Glob = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGlob)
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
			u.Grep = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGrep)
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
			u.WebFetch = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebFetch)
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
			u.WebSearch = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebSearch)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel](state)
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
