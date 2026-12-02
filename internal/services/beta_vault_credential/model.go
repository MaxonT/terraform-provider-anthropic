// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaVaultCredentialModel struct {
	ID          types.String                   `tfsdk:"id" json:"id,computed"`
	VaultID     types.String                   `tfsdk:"vault_id" path:"vault_id,required"`
	Auth        *BetaVaultCredentialAuthModel  `tfsdk:"auth" json:"auth,required"`
	Metadata    customfield.Map[types.String]  `tfsdk:"metadata" json:"metadata,optional"`
	DisplayName types.String                   `tfsdk:"display_name" json:"display_name,computed_optional"`
	Betas       customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt  timetypes.RFC3339              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt   timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m BetaVaultCredentialModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaVaultCredentialModel) MarshalJSONForUpdate(state BetaVaultCredentialModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaVaultCredentialAuthModel struct {
	MCPOAuth            *BetaVaultCredentialAuthModelMCPOAuth            `tfsdk:"mcp_oauth" json:"mcp_oauth,optional"`
	StaticBearer        *BetaVaultCredentialAuthModelStaticBearer        `tfsdk:"static_bearer" json:"static_bearer,optional"`
	EnvironmentVariable *BetaVaultCredentialAuthModelEnvironmentVariable `tfsdk:"environment_variable" json:"environment_variable,optional"`
}

type BetaVaultCredentialAuthModelMCPOAuth struct {
	AccessTokenWo        types.String                                 `tfsdk:"access_token_wo" json:"access_token,optional,no_refresh,write_only"`
	MCPServerURL         customfield.URLString                        `tfsdk:"mcp_server_url" json:"mcp_server_url,optional,create_only"`
	ExpiresAt            timetypes.RFC3339                            `tfsdk:"expires_at" json:"expires_at,computed_optional" format:"date-time"`
	Refresh              *BetaVaultCredentialAuthMCPOAuthRefreshModel `tfsdk:"refresh" json:"refresh,optional"`
	AccessTokenWoVersion types.Int64                                  `tfsdk:"access_token_wo_version"`
}

type BetaVaultCredentialAuthMCPOAuthRefreshModel struct {
	ClientID              types.String                                                  `tfsdk:"client_id" json:"client_id,required,create_only"`
	RefreshTokenWo        types.String                                                  `tfsdk:"refresh_token_wo" json:"refresh_token,required,no_refresh,write_only"`
	TokenEndpoint         customfield.URLString                                         `tfsdk:"token_endpoint" json:"token_endpoint,required,create_only"`
	TokenEndpointAuth     *BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModel `tfsdk:"token_endpoint_auth" json:"token_endpoint_auth,required"`
	Resource              types.String                                                  `tfsdk:"resource" json:"resource,optional,create_only"`
	Scope                 types.String                                                  `tfsdk:"scope" json:"scope,computed_optional"`
	RefreshTokenWoVersion types.Int64                                                   `tfsdk:"refresh_token_wo_version"`
}

type BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModel struct {
	None              *BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelNone              `tfsdk:"none" json:"none,optional,create_only"`
	ClientSecretBasic *BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelClientSecretBasic `tfsdk:"client_secret_basic" json:"client_secret_basic,optional"`
	ClientSecretPost  *BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelClientSecretPost  `tfsdk:"client_secret_post" json:"client_secret_post,optional"`
}

type BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelNone struct {
}

type BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelClientSecretBasic struct {
	ClientSecretWo        types.String `tfsdk:"client_secret_wo" json:"client_secret,optional,no_refresh,write_only"`
	ClientSecretWoVersion types.Int64  `tfsdk:"client_secret_wo_version"`
}

type BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelClientSecretPost struct {
	ClientSecretWo        types.String `tfsdk:"client_secret_wo" json:"client_secret,optional,no_refresh,write_only"`
	ClientSecretWoVersion types.Int64  `tfsdk:"client_secret_wo_version"`
}

type BetaVaultCredentialAuthModelStaticBearer struct {
	TokenWo        types.String          `tfsdk:"token_wo" json:"token,optional,no_refresh,write_only"`
	MCPServerURL   customfield.URLString `tfsdk:"mcp_server_url" json:"mcp_server_url,optional,create_only"`
	TokenWoVersion types.Int64           `tfsdk:"token_wo_version"`
}

type BetaVaultCredentialAuthModelEnvironmentVariable struct {
	Networking           *BetaVaultCredentialAuthEnvironmentVariableNetworkingModel                                 `tfsdk:"networking" json:"networking,optional"`
	SecretName           types.String                                                                               `tfsdk:"secret_name" json:"secret_name,optional,create_only"`
	SecretValueWo        types.String                                                                               `tfsdk:"secret_value_wo" json:"secret_value,optional,no_refresh,write_only"`
	InjectionLocation    customfield.NestedObject[BetaVaultCredentialAuthEnvironmentVariableInjectionLocationModel] `tfsdk:"injection_location" json:"injection_location,computed_optional"`
	SecretValueWoVersion types.Int64                                                                                `tfsdk:"secret_value_wo_version"`
}

type BetaVaultCredentialAuthEnvironmentVariableNetworkingModel struct {
	Unrestricted *BetaVaultCredentialAuthEnvironmentVariableNetworkingModelUnrestricted `tfsdk:"unrestricted" json:"unrestricted,optional"`
	Limited      *BetaVaultCredentialAuthEnvironmentVariableNetworkingModelLimited      `tfsdk:"limited" json:"limited,optional"`
}

type BetaVaultCredentialAuthEnvironmentVariableNetworkingModelUnrestricted struct {
}

type BetaVaultCredentialAuthEnvironmentVariableNetworkingModelLimited struct {
	AllowedHosts customfield.List[types.String] `tfsdk:"allowed_hosts" json:"allowed_hosts,optional"`
}

type BetaVaultCredentialAuthEnvironmentVariableInjectionLocationModel struct {
	Body   types.Bool `tfsdk:"body" json:"body,computed_optional"`
	Header types.Bool `tfsdk:"header" json:"header,computed_optional"`
}

func (u *BetaVaultCredentialAuthModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "mcp_oauth":
		u.StaticBearer = nil
		u.EnvironmentVariable = nil
		if u.MCPOAuth == nil {
			u.MCPOAuth = new(BetaVaultCredentialAuthModelMCPOAuth)
		}
		return apijson.Unmarshal(raw, u.MCPOAuth)
	case "static_bearer":
		u.MCPOAuth = nil
		u.EnvironmentVariable = nil
		if u.StaticBearer == nil {
			u.StaticBearer = new(BetaVaultCredentialAuthModelStaticBearer)
		}
		return apijson.Unmarshal(raw, u.StaticBearer)
	case "environment_variable":
		u.MCPOAuth = nil
		u.StaticBearer = nil
		if u.EnvironmentVariable == nil {
			u.EnvironmentVariable = new(BetaVaultCredentialAuthModelEnvironmentVariable)
		}
		return apijson.Unmarshal(raw, u.EnvironmentVariable)
	default:
		u.MCPOAuth = nil
		u.StaticBearer = nil
		u.EnvironmentVariable = nil
	}
	return nil
}

func (u *BetaVaultCredentialAuthModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.MCPOAuth != nil:
		return apijson.UnmarshalComputed(raw, u.MCPOAuth)
	case u.StaticBearer != nil:
		return apijson.UnmarshalComputed(raw, u.StaticBearer)
	case u.EnvironmentVariable != nil:
		return apijson.UnmarshalComputed(raw, u.EnvironmentVariable)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaVaultCredentialAuthModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaVaultCredentialAuthModel](state)
	switch {
	case u.MCPOAuth != nil:
		return apijson.MarshalVariant(u.MCPOAuth, prior, "MCPOAuth", update, "type", "mcp_oauth")
	case u.StaticBearer != nil:
		return apijson.MarshalVariant(u.StaticBearer, prior, "StaticBearer", update, "type", "static_bearer")
	case u.EnvironmentVariable != nil:
		return apijson.MarshalVariant(u.EnvironmentVariable, prior, "EnvironmentVariable", update, "type", "environment_variable")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "none":
		u.ClientSecretBasic = nil
		u.ClientSecretPost = nil
		if u.None == nil {
			u.None = new(BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "client_secret_basic":
		u.None = nil
		u.ClientSecretPost = nil
		if u.ClientSecretBasic == nil {
			u.ClientSecretBasic = new(BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelClientSecretBasic)
		}
		return apijson.Unmarshal(raw, u.ClientSecretBasic)
	case "client_secret_post":
		u.None = nil
		u.ClientSecretBasic = nil
		if u.ClientSecretPost == nil {
			u.ClientSecretPost = new(BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModelClientSecretPost)
		}
		return apijson.Unmarshal(raw, u.ClientSecretPost)
	default:
		u.None = nil
		u.ClientSecretBasic = nil
		u.ClientSecretPost = nil
	}
	return nil
}

func (u *BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	case u.ClientSecretBasic != nil:
		return apijson.UnmarshalComputed(raw, u.ClientSecretBasic)
	case u.ClientSecretPost != nil:
		return apijson.UnmarshalComputed(raw, u.ClientSecretPost)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaVaultCredentialAuthMCPOAuthRefreshTokenEndpointAuthModel](state)
	switch {
	case u.None != nil:
		if prior != nil {
			return nil, nil
		}
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	case u.ClientSecretBasic != nil:
		return apijson.MarshalVariant(u.ClientSecretBasic, prior, "ClientSecretBasic", update, "type", "client_secret_basic")
	case u.ClientSecretPost != nil:
		return apijson.MarshalVariant(u.ClientSecretPost, prior, "ClientSecretPost", update, "type", "client_secret_post")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaVaultCredentialAuthEnvironmentVariableNetworkingModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "unrestricted":
		u.Limited = nil
		if u.Unrestricted == nil {
			u.Unrestricted = new(BetaVaultCredentialAuthEnvironmentVariableNetworkingModelUnrestricted)
		}
		return apijson.Unmarshal(raw, u.Unrestricted)
	case "limited":
		u.Unrestricted = nil
		if u.Limited == nil {
			u.Limited = new(BetaVaultCredentialAuthEnvironmentVariableNetworkingModelLimited)
		}
		return apijson.Unmarshal(raw, u.Limited)
	default:
		u.Unrestricted = nil
		u.Limited = nil
	}
	return nil
}

func (u *BetaVaultCredentialAuthEnvironmentVariableNetworkingModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Unrestricted != nil:
		return apijson.UnmarshalComputed(raw, u.Unrestricted)
	case u.Limited != nil:
		return apijson.UnmarshalComputed(raw, u.Limited)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaVaultCredentialAuthEnvironmentVariableNetworkingModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaVaultCredentialAuthEnvironmentVariableNetworkingModel](state)
	switch {
	case u.Unrestricted != nil:
		return apijson.MarshalVariant(u.Unrestricted, prior, "Unrestricted", update, "type", "unrestricted")
	case u.Limited != nil:
		return apijson.MarshalVariant(u.Limited, prior, "Limited", update, "type", "limited")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
