// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaBedrockAgentModel struct {
	ID                types.String                                                  `tfsdk:"id" json:"id,computed"`
	ExecutionIdentity *BetaBedrockAgentExecutionIdentityModel                       `tfsdk:"execution_identity" json:"execution_identity,required,create_only"`
	Name              types.String                                                  `tfsdk:"name" json:"name,required"`
	Model             *BetaBedrockAgentModelModel                                   `tfsdk:"model" json:"model,required"`
	Description       types.String                                                  `tfsdk:"description" json:"description,optional"`
	System            types.String                                                  `tfsdk:"system" json:"system,optional"`
	Metadata          customfield.Map[types.String]                                 `tfsdk:"metadata" json:"metadata,optional"`
	MCPServers        customfield.NestedObjectList[BetaBedrockAgentMCPServersModel] `tfsdk:"mcp_servers" json:"mcp_servers,optional"`
	Multiagent        *BetaBedrockAgentMultiagentModel                              `tfsdk:"multiagent" json:"multiagent,optional"`
	Skills            customfield.NestedObjectList[BetaBedrockAgentSkillsModel]     `tfsdk:"skills" json:"skills,optional"`
	Tools             customfield.NestedObjectList[BetaBedrockAgentToolsModel]      `tfsdk:"tools" json:"tools,optional"`
	Betas             customfield.List[types.String]                                `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt        timetypes.RFC3339                                             `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                             `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ResourceARN       types.String                                                  `tfsdk:"resource_arn" json:"resource_arn,computed"`
	UpdatedAt         timetypes.RFC3339                                             `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Version           types.Int64                                                   `tfsdk:"version" json:"version,computed,force_encode,encode_state_for_unknown"`
	CreatedBy         customfield.NestedObject[BetaBedrockAgentCreatedByModel]      `tfsdk:"created_by" json:"created_by,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaBedrockAgentModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaBedrockAgentModel) MarshalJSONForUpdate(state BetaBedrockAgentModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaBedrockAgentExecutionIdentityModel struct {
	AWSRole *BetaBedrockAgentExecutionIdentityModelAWSRole `tfsdk:"aws_role" json:"aws_role,required"`
}

type BetaBedrockAgentExecutionIdentityModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,optional"`
}

type BetaBedrockAgentModelModel struct {
	ID           types.String `tfsdk:"id" json:"id,required"`
	Effort       types.String `tfsdk:"effort" json:"effort,computed_optional,discriminator_only"`
	InferenceGeo types.String `tfsdk:"inference_geo" json:"inference_geo,computed"`
	Speed        types.String `tfsdk:"speed" json:"speed,computed"`
}

type BetaBedrockAgentMCPServersModel struct {
	AWSAgentcoreGateway *BetaBedrockAgentMCPServersModelAWSAgentcoreGateway `tfsdk:"aws_agentcore_gateway" json:"aws_agentcore_gateway,required"`
}

type BetaBedrockAgentMCPServersModelAWSAgentcoreGateway struct {
	GatewayARN types.String `tfsdk:"gateway_arn" json:"gateway_arn,optional"`
	Name       types.String `tfsdk:"name" json:"name,optional"`
}

type BetaBedrockAgentMultiagentModel struct {
	Coordinator *BetaBedrockAgentMultiagentModelCoordinator `tfsdk:"coordinator" json:"coordinator,required"`
}

type BetaBedrockAgentMultiagentModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaBedrockAgentMultiagentCoordinatorAgentsModel] `tfsdk:"agents" json:"agents,optional"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsModel struct {
	Agent *BetaBedrockAgentMultiagentCoordinatorAgentsModelAgent `tfsdk:"agent" json:"agent,optional"`
	Self  *BetaBedrockAgentMultiagentCoordinatorAgentsModelSelf  `tfsdk:"self" json:"self,optional,no_refresh"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,optional"`
	Version types.Int64  `tfsdk:"version" json:"version,computed_optional"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsModelSelf struct {
}

type BetaBedrockAgentSkillsModel struct {
	SandboxPath *BetaBedrockAgentSkillsModelSandboxPath `tfsdk:"sandbox_path" json:"sandbox_path,optional"`
	S3Mount     *BetaBedrockAgentSkillsModelS3Mount     `tfsdk:"s3_mount" json:"s3_mount,optional"`
}

type BetaBedrockAgentSkillsModelSandboxPath struct {
	Path types.String `tfsdk:"path" json:"path,optional"`
}

type BetaBedrockAgentSkillsModelS3Mount struct {
	MountPath types.String          `tfsdk:"mount_path" json:"mount_path,optional"`
	Region    types.String          `tfsdk:"region" json:"region,optional"`
	S3URI     customfield.URLString `tfsdk:"s3_uri" json:"s3_uri,optional"`
}

type BetaBedrockAgentToolsModel struct {
	AgentToolset20260401  *BetaBedrockAgentToolsModelAgentToolset20260401  `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,optional"`
	MCPToolset            *BetaBedrockAgentToolsModelMCPToolset            `tfsdk:"mcp_toolset" json:"mcp_toolset,optional"`
	Custom                *BetaBedrockAgentToolsModelCustom                `tfsdk:"custom" json:"custom,optional"`
	MemoryToolset20261030 *BetaBedrockAgentToolsModelMemoryToolset20261030 `tfsdk:"memory_toolset_20261030" json:"memory_toolset_20261030,optional"`
}

type BetaBedrockAgentToolsModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModel struct {
	Bash      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelBash      `tfsdk:"bash" json:"bash,optional"`
	Edit      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelEdit      `tfsdk:"edit" json:"edit,optional"`
	Read      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelRead      `tfsdk:"read" json:"read,optional"`
	Write     *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWrite     `tfsdk:"write" json:"write,optional"`
	Glob      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGlob      `tfsdk:"glob" json:"glob,optional"`
	Grep      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGrep      `tfsdk:"grep" json:"grep,optional"`
	WebFetch  *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,optional"`
	WebSearch *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebSearch `tfsdk:"web_search" json:"web_search,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelBash struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelEdit struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelRead struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWrite struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGlob struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGrep struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebFetch struct {
	AllowedDomains   customfield.List[customfield.DomainString]                               `tfsdk:"allowed_domains" json:"allowed_domains,optional"`
	BlockedDomains   customfield.List[customfield.DomainString]                               `tfsdk:"blocked_domains" json:"blocked_domains,optional"`
	Enabled          types.Bool                                                               `tfsdk:"enabled" json:"enabled,computed_optional"`
	MaxContentTokens types.Int64                                                              `tfsdk:"max_content_tokens" json:"max_content_tokens,optional"`
	PermissionPolicy types.String                                                             `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
	URLSources       *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesModel `tfsdk:"url_sources" json:"url_sources,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesModel struct {
	ClientToolResults *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel `tfsdk:"client_tool_results" json:"client_tool_results,optional"`
	ServerToolResults *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel `tfsdk:"server_tool_results" json:"server_tool_results,optional"`
	UserInput         types.String                                                                              `tfsdk:"user_input" json:"user_input,optional,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel struct {
	All    *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll    `tfsdk:"all" json:"all,optional"`
	None   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone   `tfsdk:"none" json:"none,optional"`
	Only   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly   `tfsdk:"only" json:"only,optional"`
	Except *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept `tfsdk:"except" json:"except,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel struct {
	All    *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll    `tfsdk:"all" json:"all,optional"`
	None   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone   `tfsdk:"none" json:"none,optional"`
	Only   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly   `tfsdk:"only" json:"only,optional"`
	Except *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept `tfsdk:"except" json:"except,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebSearch struct {
	AllowedDomains   customfield.List[customfield.DomainString]                                  `tfsdk:"allowed_domains" json:"allowed_domains,optional"`
	BlockedDomains   customfield.List[customfield.DomainString]                                  `tfsdk:"blocked_domains" json:"blocked_domains,optional"`
	Enabled          types.Bool                                                                  `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String                                                                `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
	UserLocation     *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationModel `tfsdk:"user_location" json:"user_location,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationModel struct {
	City     types.String `tfsdk:"city" json:"city,optional"`
	Country  types.String `tfsdk:"country" json:"country,optional"`
	Region   types.String `tfsdk:"region" json:"region,optional"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,optional"`
	Type     string       `tfsdk:"-" json:"type" default:"approximate"`
}

type BetaBedrockAgentToolsAgentToolset20260401DefaultConfigModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsModelMCPToolset struct {
	MCPServerName types.String                                                                `tfsdk:"mcp_server_name" json:"mcp_server_name,optional"`
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsMCPToolsetConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsMCPToolsetDefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaBedrockAgentToolsMCPToolsetConfigsModel struct {
	Name             types.String `tfsdk:"name" json:"name,required"`
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsMCPToolsetDefaultConfigModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentToolsModelCustom struct {
	Description types.String         `tfsdk:"description" json:"description,optional"`
	InputSchema jsontypes.Normalized `tfsdk:"input_schema" json:"input_schema,optional"`
	Name        types.String         `tfsdk:"name" json:"name,optional"`
}

type BetaBedrockAgentToolsModelMemoryToolset20261030 struct {
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsMemoryToolset20261030ConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaBedrockAgentToolsMemoryToolset20261030ConfigsModel struct {
	Name             types.String `tfsdk:"name" json:"name,required"`
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
	Type             types.String `tfsdk:"type" json:"type,computed_optional"`
}

type BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed_optional,discriminator_only"`
}

type BetaBedrockAgentCreatedByModel struct {
	PersonActor *BetaBedrockAgentCreatedByModelPersonActor `tfsdk:"person_actor" json:"person_actor,computed"`
	RoleActor   *BetaBedrockAgentCreatedByModelRoleActor   `tfsdk:"role_actor" json:"role_actor,computed"`
}

type BetaBedrockAgentCreatedByModelPersonActor struct {
	Issuer  types.String `tfsdk:"issuer" json:"issuer,computed"`
	Subject types.String `tfsdk:"subject" json:"subject,computed"`
}

type BetaBedrockAgentCreatedByModelRoleActor struct {
	ARN    types.String `tfsdk:"arn" json:"arn,computed"`
	RoleID types.String `tfsdk:"role_id" json:"role_id,computed"`
}

func (u *BetaBedrockAgentExecutionIdentityModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_role":

		if u.AWSRole == nil {
			u.AWSRole = new(BetaBedrockAgentExecutionIdentityModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	default:
		u.AWSRole = nil
	}
	return nil
}

func (u *BetaBedrockAgentExecutionIdentityModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSRole != nil:
		return apijson.UnmarshalComputed(raw, u.AWSRole)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentExecutionIdentityModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentExecutionIdentityModel](state)
	switch {
	case u.AWSRole != nil:
		return apijson.MarshalVariant(u.AWSRole, prior, "AWSRole", update, "type", "aws_role")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMCPServersModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_agentcore_gateway":

		if u.AWSAgentcoreGateway == nil {
			u.AWSAgentcoreGateway = new(BetaBedrockAgentMCPServersModelAWSAgentcoreGateway)
		}
		return apijson.Unmarshal(raw, u.AWSAgentcoreGateway)
	default:
		u.AWSAgentcoreGateway = nil
	}
	return nil
}

func (u *BetaBedrockAgentMCPServersModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSAgentcoreGateway != nil:
		return apijson.UnmarshalComputed(raw, u.AWSAgentcoreGateway)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMCPServersModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMCPServersModel](state)
	switch {
	case u.AWSAgentcoreGateway != nil:
		return apijson.MarshalVariant(u.AWSAgentcoreGateway, prior, "AWSAgentcoreGateway", update, "type", "aws_agentcore_gateway")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMultiagentModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "coordinator":

		if u.Coordinator == nil {
			u.Coordinator = new(BetaBedrockAgentMultiagentModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	default:
		u.Coordinator = nil
	}
	return nil
}

func (u *BetaBedrockAgentMultiagentModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Coordinator != nil:
		return apijson.UnmarshalComputed(raw, u.Coordinator)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMultiagentModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMultiagentModel](state)
	switch {
	case u.Coordinator != nil:
		return apijson.MarshalVariant(u.Coordinator, prior, "Coordinator", update, "type", "coordinator")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMultiagentCoordinatorAgentsModel) UnmarshalJSON(raw []byte) error {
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
			u.Agent = new(BetaBedrockAgentMultiagentCoordinatorAgentsModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "self":
		u.Agent = nil
		if u.Self == nil {
			u.Self = new(BetaBedrockAgentMultiagentCoordinatorAgentsModelSelf)
		}
		return apijson.Unmarshal(raw, u.Self)
	default:
		u.Agent = nil
		u.Self = nil
	}
	return nil
}

func (u *BetaBedrockAgentMultiagentCoordinatorAgentsModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentMultiagentCoordinatorAgentsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMultiagentCoordinatorAgentsModel](state)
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

func (u *BetaBedrockAgentSkillsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "sandbox_path":
		u.S3Mount = nil
		if u.SandboxPath == nil {
			u.SandboxPath = new(BetaBedrockAgentSkillsModelSandboxPath)
		}
		return apijson.Unmarshal(raw, u.SandboxPath)
	case "s3_mount":
		u.SandboxPath = nil
		if u.S3Mount == nil {
			u.S3Mount = new(BetaBedrockAgentSkillsModelS3Mount)
		}
		return apijson.Unmarshal(raw, u.S3Mount)
	default:
		u.SandboxPath = nil
		u.S3Mount = nil
	}
	return nil
}

func (u *BetaBedrockAgentSkillsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SandboxPath != nil:
		return apijson.UnmarshalComputed(raw, u.SandboxPath)
	case u.S3Mount != nil:
		return apijson.UnmarshalComputed(raw, u.S3Mount)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentSkillsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentSkillsModel](state)
	switch {
	case u.SandboxPath != nil:
		return apijson.MarshalVariant(u.SandboxPath, prior, "SandboxPath", update, "type", "sandbox_path")
	case u.S3Mount != nil:
		return apijson.MarshalVariant(u.S3Mount, prior, "S3Mount", update, "type", "s3_mount")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsModel) UnmarshalJSON(raw []byte) error {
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
		u.MemoryToolset20261030 = nil
		if u.AgentToolset20260401 == nil {
			u.AgentToolset20260401 = new(BetaBedrockAgentToolsModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		u.MemoryToolset20261030 = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaBedrockAgentToolsModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.MemoryToolset20261030 = nil
		if u.Custom == nil {
			u.Custom = new(BetaBedrockAgentToolsModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	case "memory_toolset_20261030":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
		if u.MemoryToolset20261030 == nil {
			u.MemoryToolset20261030 = new(BetaBedrockAgentToolsModelMemoryToolset20261030)
		}
		return apijson.Unmarshal(raw, u.MemoryToolset20261030)
	default:
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
		u.MemoryToolset20261030 = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsModel) UnmarshalComputedJSON(raw []byte) error {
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
	case u.MemoryToolset20261030 != nil:
		return apijson.UnmarshalComputed(raw, u.MemoryToolset20261030)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsModel](state)
	switch {
	case u.AgentToolset20260401 != nil:
		return apijson.MarshalVariant(u.AgentToolset20260401, prior, "AgentToolset20260401", update, "type", "agent_toolset_20260401")
	case u.MCPToolset != nil:
		return apijson.MarshalVariant(u.MCPToolset, prior, "MCPToolset", update, "type", "mcp_toolset")
	case u.Custom != nil:
		return apijson.MarshalVariant(u.Custom, prior, "Custom", update, "type", "custom")
	case u.MemoryToolset20261030 != nil:
		return apijson.MarshalVariant(u.MemoryToolset20261030, prior, "MemoryToolset20261030", update, "type", "memory_toolset_20261030")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsModel) UnmarshalJSON(raw []byte) error {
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
			u.Bash = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelBash)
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
			u.Edit = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelEdit)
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
			u.Read = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelRead)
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
			u.Write = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWrite)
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
			u.Glob = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGlob)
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
			u.Grep = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGrep)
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
			u.WebFetch = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebFetch)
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
			u.WebSearch = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebSearch)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsModel](state)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel](state)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel](state)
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

func (u *BetaBedrockAgentCreatedByModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "person_actor":
		u.RoleActor = nil
		if u.PersonActor == nil {
			u.PersonActor = new(BetaBedrockAgentCreatedByModelPersonActor)
		}
		return apijson.Unmarshal(raw, u.PersonActor)
	case "role_actor":
		u.PersonActor = nil
		if u.RoleActor == nil {
			u.RoleActor = new(BetaBedrockAgentCreatedByModelRoleActor)
		}
		return apijson.Unmarshal(raw, u.RoleActor)
	default:
		u.PersonActor = nil
		u.RoleActor = nil
	}
	return nil
}

func (u *BetaBedrockAgentCreatedByModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.PersonActor != nil:
		return apijson.UnmarshalComputed(raw, u.PersonActor)
	case u.RoleActor != nil:
		return apijson.UnmarshalComputed(raw, u.RoleActor)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentCreatedByModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentCreatedByModel](state)
	switch {
	case u.PersonActor != nil:
		return apijson.MarshalVariant(u.PersonActor, prior, "PersonActor", update, "type", "person_actor")
	case u.RoleActor != nil:
		return apijson.MarshalVariant(u.RoleActor, prior, "RoleActor", update, "type", "role_actor")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
