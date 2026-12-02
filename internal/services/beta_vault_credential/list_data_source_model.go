// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential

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

type BetaVaultCredentialsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaVaultCredentialsItemsDataSourceModel] `json:"data,computed"`
}

type BetaVaultCredentialsDataSourceModel struct {
	VaultID         types.String                                                           `tfsdk:"vault_id" path:"vault_id,required"`
	IncludeArchived types.Bool                                                             `tfsdk:"include_archived" query:"include_archived,optional"`
	Betas           customfield.List[types.String]                                         `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                            `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaVaultCredentialsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaVaultCredentialsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaVaultCredentialListParams, diags diag.Diagnostics) {
	params = anthropic.BetaVaultCredentialListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaVaultCredentialsItemsDataSourceModel struct {
	ID          types.String                                                      `tfsdk:"id" json:"id,computed"`
	ArchivedAt  timetypes.RFC3339                                                 `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	Auth        customfield.NestedObject[BetaVaultCredentialsAuthDataSourceModel] `tfsdk:"auth" json:"auth,computed"`
	CreatedAt   timetypes.RFC3339                                                 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Metadata    customfield.Map[types.String]                                     `tfsdk:"metadata" json:"metadata,computed"`
	UpdatedAt   timetypes.RFC3339                                                 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	VaultID     types.String                                                      `tfsdk:"vault_id" json:"vault_id,computed"`
	DisplayName types.String                                                      `tfsdk:"display_name" json:"display_name,computed"`
}

type BetaVaultCredentialsAuthDataSourceModel struct {
	MCPOAuth            *BetaVaultCredentialsAuthDataSourceModelMCPOAuth            `tfsdk:"mcp_oauth" json:"mcp_oauth,computed"`
	StaticBearer        *BetaVaultCredentialsAuthDataSourceModelStaticBearer        `tfsdk:"static_bearer" json:"static_bearer,computed"`
	EnvironmentVariable *BetaVaultCredentialsAuthDataSourceModelEnvironmentVariable `tfsdk:"environment_variable" json:"environment_variable,computed"`
}

type BetaVaultCredentialsAuthDataSourceModelMCPOAuth struct {
	MCPServerURL customfield.URLString                                                            `tfsdk:"mcp_server_url" json:"mcp_server_url,computed,sensitive"`
	ExpiresAt    timetypes.RFC3339                                                                `tfsdk:"expires_at" json:"expires_at,computed" format:"date-time"`
	Refresh      customfield.NestedObject[BetaVaultCredentialsAuthMCPOAuthRefreshDataSourceModel] `tfsdk:"refresh" json:"refresh,computed"`
}

type BetaVaultCredentialsAuthMCPOAuthRefreshDataSourceModel struct {
	ClientID          types.String          `tfsdk:"client_id" json:"client_id,computed"`
	TokenEndpoint     customfield.URLString `tfsdk:"token_endpoint" json:"token_endpoint,computed,sensitive"`
	TokenEndpointAuth types.String          `tfsdk:"token_endpoint_auth" json:"token_endpoint_auth,computed,discriminator_only"`
	Resource          types.String          `tfsdk:"resource" json:"resource,computed"`
	Scope             types.String          `tfsdk:"scope" json:"scope,computed"`
}

type BetaVaultCredentialsAuthDataSourceModelStaticBearer struct {
	MCPServerURL customfield.URLString `tfsdk:"mcp_server_url" json:"mcp_server_url,computed,sensitive"`
}

type BetaVaultCredentialsAuthDataSourceModelEnvironmentVariable struct {
	InjectionLocation customfield.NestedObject[BetaVaultCredentialsAuthEnvironmentVariableInjectionLocationDataSourceModel] `tfsdk:"injection_location" json:"injection_location,computed"`
	Networking        customfield.NestedObject[BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModel]        `tfsdk:"networking" json:"networking,computed"`
	SecretName        types.String                                                                                          `tfsdk:"secret_name" json:"secret_name,computed"`
}

type BetaVaultCredentialsAuthEnvironmentVariableInjectionLocationDataSourceModel struct {
	Body   types.Bool `tfsdk:"body" json:"body,computed"`
	Header types.Bool `tfsdk:"header" json:"header,computed"`
}

type BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModel struct {
	Unrestricted *BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModelUnrestricted `tfsdk:"unrestricted" json:"unrestricted,computed"`
	Limited      *BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModelLimited      `tfsdk:"limited" json:"limited,computed"`
}

type BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModelUnrestricted struct {
}

type BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModelLimited struct {
	AllowedHosts customfield.List[types.String] `tfsdk:"allowed_hosts" json:"allowed_hosts,computed"`
}

func (u *BetaVaultCredentialsAuthDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.MCPOAuth = new(BetaVaultCredentialsAuthDataSourceModelMCPOAuth)
		}
		return apijson.Unmarshal(raw, u.MCPOAuth)
	case "static_bearer":
		u.MCPOAuth = nil
		u.EnvironmentVariable = nil
		if u.StaticBearer == nil {
			u.StaticBearer = new(BetaVaultCredentialsAuthDataSourceModelStaticBearer)
		}
		return apijson.Unmarshal(raw, u.StaticBearer)
	case "environment_variable":
		u.MCPOAuth = nil
		u.StaticBearer = nil
		if u.EnvironmentVariable == nil {
			u.EnvironmentVariable = new(BetaVaultCredentialsAuthDataSourceModelEnvironmentVariable)
		}
		return apijson.Unmarshal(raw, u.EnvironmentVariable)
	default:
		u.MCPOAuth = nil
		u.StaticBearer = nil
		u.EnvironmentVariable = nil
	}
	return nil
}

func (u *BetaVaultCredentialsAuthDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaVaultCredentialsAuthDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaVaultCredentialsAuthDataSourceModel](state)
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

func (u *BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Unrestricted = new(BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModelUnrestricted)
		}
		return apijson.Unmarshal(raw, u.Unrestricted)
	case "limited":
		u.Unrestricted = nil
		if u.Limited == nil {
			u.Limited = new(BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModelLimited)
		}
		return apijson.Unmarshal(raw, u.Limited)
	default:
		u.Unrestricted = nil
		u.Limited = nil
	}
	return nil
}

func (u *BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaVaultCredentialsAuthEnvironmentVariableNetworkingDataSourceModel](state)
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
