// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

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

type BetaBedrockAgentDataSourceModel struct {
	ID                types.String                                                               `tfsdk:"id" path:"agent_id,computed" json:"id,computed"`
	AgentID           types.String                                                               `tfsdk:"agent_id" path:"agent_id,required"`
	Version           types.Int64                                                                `tfsdk:"version" query:"version,computed_optional" json:"version,computed"`
	Betas             customfield.List[types.String]                                             `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt        timetypes.RFC3339                                                          `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                                          `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                                                               `tfsdk:"description" json:"description,computed"`
	Name              types.String                                                               `tfsdk:"name" json:"name,computed"`
	ResourceARN       types.String                                                               `tfsdk:"resource_arn" json:"resource_arn,computed"`
	System            types.String                                                               `tfsdk:"system" json:"system,computed"`
	UpdatedAt         timetypes.RFC3339                                                          `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Metadata          customfield.Map[types.String]                                              `tfsdk:"metadata" json:"metadata,computed"`
	CreatedBy         customfield.NestedObject[BetaBedrockAgentCreatedByDataSourceModel]         `tfsdk:"created_by" json:"created_by,computed"`
	ExecutionIdentity customfield.NestedObject[BetaBedrockAgentExecutionIdentityDataSourceModel] `tfsdk:"execution_identity" json:"execution_identity,computed"`
	MCPServers        customfield.NestedObjectList[BetaBedrockAgentMCPServersDataSourceModel]    `tfsdk:"mcp_servers" json:"mcp_servers,computed"`
	Model             customfield.NestedObject[BetaBedrockAgentModelDataSourceModel]             `tfsdk:"model" json:"model,computed"`
	Multiagent        customfield.NestedObject[BetaBedrockAgentMultiagentDataSourceModel]        `tfsdk:"multiagent" json:"multiagent,computed"`
	Skills            customfield.NestedObjectList[BetaBedrockAgentSkillsDataSourceModel]        `tfsdk:"skills" json:"skills,computed"`
	Tools             customfield.NestedObjectList[BetaBedrockAgentToolsDataSourceModel]         `tfsdk:"tools" json:"tools,computed"`
}

func (m *BetaBedrockAgentDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaBedrockAgentGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaBedrockAgentGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.Version.IsNull() {
		params.Version = param.NewOpt(m.Version.ValueInt64())
	}

	return
}

type BetaBedrockAgentCreatedByDataSourceModel struct {
	PersonActor *BetaBedrockAgentCreatedByDataSourceModelPersonActor `tfsdk:"person_actor" json:"person_actor,computed"`
	RoleActor   *BetaBedrockAgentCreatedByDataSourceModelRoleActor   `tfsdk:"role_actor" json:"role_actor,computed"`
}

type BetaBedrockAgentCreatedByDataSourceModelPersonActor struct {
	Issuer  types.String `tfsdk:"issuer" json:"issuer,computed"`
	Subject types.String `tfsdk:"subject" json:"subject,computed"`
}

type BetaBedrockAgentCreatedByDataSourceModelRoleActor struct {
	ARN    types.String `tfsdk:"arn" json:"arn,computed"`
	RoleID types.String `tfsdk:"role_id" json:"role_id,computed"`
}

type BetaBedrockAgentExecutionIdentityDataSourceModel struct {
	AWSRole *BetaBedrockAgentExecutionIdentityDataSourceModelAWSRole `tfsdk:"aws_role" json:"aws_role,computed"`
}

type BetaBedrockAgentExecutionIdentityDataSourceModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,computed"`
}

type BetaBedrockAgentMCPServersDataSourceModel struct {
	AWSAgentcoreGateway *BetaBedrockAgentMCPServersDataSourceModelAWSAgentcoreGateway `tfsdk:"aws_agentcore_gateway" json:"aws_agentcore_gateway,computed"`
}

type BetaBedrockAgentMCPServersDataSourceModelAWSAgentcoreGateway struct {
	GatewayARN types.String `tfsdk:"gateway_arn" json:"gateway_arn,computed"`
	Name       types.String `tfsdk:"name" json:"name,computed"`
}

type BetaBedrockAgentModelDataSourceModel struct {
	ID           types.String `tfsdk:"id" json:"id,computed"`
	Effort       types.String `tfsdk:"effort" json:"effort,computed,discriminator_only"`
	InferenceGeo types.String `tfsdk:"inference_geo" json:"inference_geo,computed"`
	Speed        types.String `tfsdk:"speed" json:"speed,computed"`
}

type BetaBedrockAgentMultiagentDataSourceModel struct {
	Coordinator *BetaBedrockAgentMultiagentDataSourceModelCoordinator `tfsdk:"coordinator" json:"coordinator,computed"`
}

type BetaBedrockAgentMultiagentDataSourceModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModel] `tfsdk:"agents" json:"agents,computed"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModel struct {
	Agent *BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModelAgent `tfsdk:"agent" json:"agent,computed"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaBedrockAgentSkillsDataSourceModel struct {
	SandboxPath *BetaBedrockAgentSkillsDataSourceModelSandboxPath `tfsdk:"sandbox_path" json:"sandbox_path,computed"`
	S3Mount     *BetaBedrockAgentSkillsDataSourceModelS3Mount     `tfsdk:"s3_mount" json:"s3_mount,computed"`
}

type BetaBedrockAgentSkillsDataSourceModelSandboxPath struct {
	Path types.String `tfsdk:"path" json:"path,computed"`
}

type BetaBedrockAgentSkillsDataSourceModelS3Mount struct {
	MountPath types.String          `tfsdk:"mount_path" json:"mount_path,computed"`
	Region    types.String          `tfsdk:"region" json:"region,computed"`
	S3URI     customfield.URLString `tfsdk:"s3_uri" json:"s3_uri,computed"`
}

type BetaBedrockAgentToolsDataSourceModel struct {
	AgentToolset20260401  *BetaBedrockAgentToolsDataSourceModelAgentToolset20260401  `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,computed"`
	MCPToolset            *BetaBedrockAgentToolsDataSourceModelMCPToolset            `tfsdk:"mcp_toolset" json:"mcp_toolset,computed"`
	Custom                *BetaBedrockAgentToolsDataSourceModelCustom                `tfsdk:"custom" json:"custom,computed"`
	MemoryToolset20261030 *BetaBedrockAgentToolsDataSourceModelMemoryToolset20261030 `tfsdk:"memory_toolset_20261030" json:"memory_toolset_20261030,computed"`
}

type BetaBedrockAgentToolsDataSourceModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModel struct {
	Bash      *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelBash      `tfsdk:"bash" json:"bash,computed"`
	Edit      *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit      `tfsdk:"edit" json:"edit,computed"`
	Read      *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelRead      `tfsdk:"read" json:"read,computed"`
	Write     *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite     `tfsdk:"write" json:"write,computed"`
	Glob      *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob      `tfsdk:"glob" json:"glob,computed"`
	Grep      *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep      `tfsdk:"grep" json:"grep,computed"`
	WebFetch  *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,computed"`
	WebSearch *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch `tfsdk:"web_search" json:"web_search,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelBash struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelRead struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch struct {
	Enabled          types.Bool                                                                                                  `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String                                                                                                `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
	URLSources       customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel] `tfsdk:"url_sources" json:"url_sources,computed"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                                  `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                                  `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	MaxContentTokens types.Int64                                                                                                 `tfsdk:"max_content_tokens" json:"max_content_tokens,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel struct {
	ClientToolResults customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel] `tfsdk:"client_tool_results" json:"client_tool_results,computed"`
	ServerToolResults customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel] `tfsdk:"server_tool_results" json:"server_tool_results,computed"`
	UserInput         types.String                                                                                                                 `tfsdk:"user_input" json:"user_input,computed,discriminator_only"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel struct {
	All    *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel struct {
	All    *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch struct {
	Enabled          types.Bool                                                                                                     `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String                                                                                                   `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                                     `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                                     `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	UserLocation     customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel] `tfsdk:"user_location" json:"user_location,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel struct {
	City     types.String `tfsdk:"city" json:"city,computed"`
	Country  types.String `tfsdk:"country" json:"country,computed"`
	Region   types.String `tfsdk:"region" json:"region,computed"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,computed"`
}

type BetaBedrockAgentToolsAgentToolset20260401DefaultConfigDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsDataSourceModelMCPToolset struct {
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsMCPToolsetConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsMCPToolsetDefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
	MCPServerName types.String                                                                          `tfsdk:"mcp_server_name" json:"mcp_server_name,computed"`
}

type BetaBedrockAgentToolsMCPToolsetConfigsDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	Name             types.String `tfsdk:"name" json:"name,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsMCPToolsetDefaultConfigDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

type BetaBedrockAgentToolsDataSourceModelCustom struct {
	Description types.String         `tfsdk:"description" json:"description,computed"`
	InputSchema jsontypes.Normalized `tfsdk:"input_schema" json:"input_schema,computed"`
	Name        types.String         `tfsdk:"name" json:"name,computed"`
}

type BetaBedrockAgentToolsDataSourceModelMemoryToolset20261030 struct {
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsMemoryToolset20261030ConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaBedrockAgentToolsMemoryToolset20261030ConfigsDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	Name             types.String `tfsdk:"name" json:"name,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
	Type             types.String `tfsdk:"type" json:"type,computed"`
}

type BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigDataSourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy types.String `tfsdk:"permission_policy" json:"permission_policy,computed,discriminator_only"`
}

func (u *BetaBedrockAgentCreatedByDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.PersonActor = new(BetaBedrockAgentCreatedByDataSourceModelPersonActor)
		}
		return apijson.Unmarshal(raw, u.PersonActor)
	case "role_actor":
		u.PersonActor = nil
		if u.RoleActor == nil {
			u.RoleActor = new(BetaBedrockAgentCreatedByDataSourceModelRoleActor)
		}
		return apijson.Unmarshal(raw, u.RoleActor)
	default:
		u.PersonActor = nil
		u.RoleActor = nil
	}
	return nil
}

func (u *BetaBedrockAgentCreatedByDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentCreatedByDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentCreatedByDataSourceModel](state)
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

func (u *BetaBedrockAgentExecutionIdentityDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_role":

		if u.AWSRole == nil {
			u.AWSRole = new(BetaBedrockAgentExecutionIdentityDataSourceModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	default:
		u.AWSRole = nil
	}
	return nil
}

func (u *BetaBedrockAgentExecutionIdentityDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSRole != nil:
		return apijson.UnmarshalComputed(raw, u.AWSRole)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentExecutionIdentityDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentExecutionIdentityDataSourceModel](state)
	switch {
	case u.AWSRole != nil:
		return apijson.MarshalVariant(u.AWSRole, prior, "AWSRole", update, "type", "aws_role")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMCPServersDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_agentcore_gateway":

		if u.AWSAgentcoreGateway == nil {
			u.AWSAgentcoreGateway = new(BetaBedrockAgentMCPServersDataSourceModelAWSAgentcoreGateway)
		}
		return apijson.Unmarshal(raw, u.AWSAgentcoreGateway)
	default:
		u.AWSAgentcoreGateway = nil
	}
	return nil
}

func (u *BetaBedrockAgentMCPServersDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSAgentcoreGateway != nil:
		return apijson.UnmarshalComputed(raw, u.AWSAgentcoreGateway)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMCPServersDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMCPServersDataSourceModel](state)
	switch {
	case u.AWSAgentcoreGateway != nil:
		return apijson.MarshalVariant(u.AWSAgentcoreGateway, prior, "AWSAgentcoreGateway", update, "type", "aws_agentcore_gateway")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMultiagentDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "coordinator":

		if u.Coordinator == nil {
			u.Coordinator = new(BetaBedrockAgentMultiagentDataSourceModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	default:
		u.Coordinator = nil
	}
	return nil
}

func (u *BetaBedrockAgentMultiagentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Coordinator != nil:
		return apijson.UnmarshalComputed(raw, u.Coordinator)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMultiagentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMultiagentDataSourceModel](state)
	switch {
	case u.Coordinator != nil:
		return apijson.MarshalVariant(u.Coordinator, prior, "Coordinator", update, "type", "coordinator")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":

		if u.Agent == nil {
			u.Agent = new(BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	default:
		u.Agent = nil
	}
	return nil
}

func (u *BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentSkillsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.SandboxPath = new(BetaBedrockAgentSkillsDataSourceModelSandboxPath)
		}
		return apijson.Unmarshal(raw, u.SandboxPath)
	case "s3_mount":
		u.SandboxPath = nil
		if u.S3Mount == nil {
			u.S3Mount = new(BetaBedrockAgentSkillsDataSourceModelS3Mount)
		}
		return apijson.Unmarshal(raw, u.S3Mount)
	default:
		u.SandboxPath = nil
		u.S3Mount = nil
	}
	return nil
}

func (u *BetaBedrockAgentSkillsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentSkillsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentSkillsDataSourceModel](state)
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

func (u *BetaBedrockAgentToolsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AgentToolset20260401 = new(BetaBedrockAgentToolsDataSourceModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		u.MemoryToolset20261030 = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaBedrockAgentToolsDataSourceModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.MemoryToolset20261030 = nil
		if u.Custom == nil {
			u.Custom = new(BetaBedrockAgentToolsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	case "memory_toolset_20261030":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
		if u.MemoryToolset20261030 == nil {
			u.MemoryToolset20261030 = new(BetaBedrockAgentToolsDataSourceModelMemoryToolset20261030)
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

func (u *BetaBedrockAgentToolsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentToolsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsDataSourceModel](state)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Bash = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelBash)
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
			u.Edit = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit)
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
			u.Read = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelRead)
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
			u.Write = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite)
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
			u.Glob = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob)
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
			u.Grep = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep)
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
			u.WebFetch = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch)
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
			u.WebSearch = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModel](state)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel](state)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept)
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

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel](state)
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
