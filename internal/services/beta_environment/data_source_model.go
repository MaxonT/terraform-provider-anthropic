// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaEnvironmentDataSourceModel struct {
	ID            types.String                                                   `tfsdk:"id" path:"environment_id,computed" json:"id,computed"`
	EnvironmentID types.String                                                   `tfsdk:"environment_id" path:"environment_id,required"`
	Betas         customfield.List[types.String]                                 `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt    types.String                                                   `tfsdk:"archived_at" json:"archived_at,computed"`
	CreatedAt     types.String                                                   `tfsdk:"created_at" json:"created_at,computed"`
	Description   types.String                                                   `tfsdk:"description" json:"description,computed"`
	Name          types.String                                                   `tfsdk:"name" json:"name,computed"`
	Scope         types.String                                                   `tfsdk:"scope" json:"scope,computed"`
	UpdatedAt     types.String                                                   `tfsdk:"updated_at" json:"updated_at,computed"`
	Metadata      customfield.Map[types.String]                                  `tfsdk:"metadata" json:"metadata,computed"`
	Config        customfield.NestedObject[BetaEnvironmentConfigDataSourceModel] `tfsdk:"config" json:"config,computed"`
}

func (m *BetaEnvironmentDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaEnvironmentGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaEnvironmentGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaEnvironmentConfigDataSourceModel struct {
	Cloud      *BetaEnvironmentConfigDataSourceModelCloud      `tfsdk:"cloud" json:"cloud,computed"`
	SelfHosted *BetaEnvironmentConfigDataSourceModelSelfHosted `tfsdk:"self_hosted" json:"self_hosted,computed"`
}

type BetaEnvironmentConfigDataSourceModelCloud struct {
	Networking customfield.NestedObject[BetaEnvironmentConfigCloudNetworkingDataSourceModel] `tfsdk:"networking" json:"networking,computed"`
	Packages   customfield.NestedObject[BetaEnvironmentConfigCloudPackagesDataSourceModel]   `tfsdk:"packages" json:"packages,computed"`
}

type BetaEnvironmentConfigCloudNetworkingDataSourceModel struct {
	Unrestricted *BetaEnvironmentConfigCloudNetworkingDataSourceModelUnrestricted `tfsdk:"unrestricted" json:"unrestricted,computed"`
	Limited      *BetaEnvironmentConfigCloudNetworkingDataSourceModelLimited      `tfsdk:"limited" json:"limited,computed"`
}

type BetaEnvironmentConfigCloudNetworkingDataSourceModelUnrestricted struct {
}

type BetaEnvironmentConfigCloudNetworkingDataSourceModelLimited struct {
	AllowMCPServers      types.Bool                                          `tfsdk:"allow_mcp_servers" json:"allow_mcp_servers,computed"`
	AllowPackageManagers types.Bool                                          `tfsdk:"allow_package_managers" json:"allow_package_managers,computed"`
	AllowedHosts         customfield.List[customfield.CaseInsensitiveString] `tfsdk:"allowed_hosts" json:"allowed_hosts,computed"`
}

type BetaEnvironmentConfigCloudPackagesDataSourceModel struct {
	Apt   customfield.List[types.String] `tfsdk:"apt" json:"apt,computed"`
	Cargo customfield.List[types.String] `tfsdk:"cargo" json:"cargo,computed"`
	Gem   customfield.List[types.String] `tfsdk:"gem" json:"gem,computed"`
	Go    customfield.List[types.String] `tfsdk:"go" json:"go,computed"`
	Npm   customfield.List[types.String] `tfsdk:"npm" json:"npm,computed"`
	Pip   customfield.List[types.String] `tfsdk:"pip" json:"pip,computed"`
	Type  types.String                   `tfsdk:"type" json:"type,computed"`
}

type BetaEnvironmentConfigDataSourceModelSelfHosted struct {
}

func (u *BetaEnvironmentConfigDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "cloud":
		u.SelfHosted = nil
		if u.Cloud == nil {
			u.Cloud = new(BetaEnvironmentConfigDataSourceModelCloud)
		}
		return apijson.Unmarshal(raw, u.Cloud)
	case "self_hosted":
		u.Cloud = nil
		if u.SelfHosted == nil {
			u.SelfHosted = new(BetaEnvironmentConfigDataSourceModelSelfHosted)
		}
		return apijson.Unmarshal(raw, u.SelfHosted)
	default:
		u.Cloud = nil
		u.SelfHosted = nil
	}
	return nil
}

func (u *BetaEnvironmentConfigDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Cloud != nil:
		return apijson.UnmarshalComputed(raw, u.Cloud)
	case u.SelfHosted != nil:
		return apijson.UnmarshalComputed(raw, u.SelfHosted)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaEnvironmentConfigDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEnvironmentConfigDataSourceModel](state)
	switch {
	case u.Cloud != nil:
		return apijson.MarshalVariant(u.Cloud, prior, "Cloud", update, "type", "cloud")
	case u.SelfHosted != nil:
		return apijson.MarshalVariant(u.SelfHosted, prior, "SelfHosted", update, "type", "self_hosted")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaEnvironmentConfigCloudNetworkingDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Unrestricted = new(BetaEnvironmentConfigCloudNetworkingDataSourceModelUnrestricted)
		}
		return apijson.Unmarshal(raw, u.Unrestricted)
	case "limited":
		u.Unrestricted = nil
		if u.Limited == nil {
			u.Limited = new(BetaEnvironmentConfigCloudNetworkingDataSourceModelLimited)
		}
		return apijson.Unmarshal(raw, u.Limited)
	default:
		u.Unrestricted = nil
		u.Limited = nil
	}
	return nil
}

func (u *BetaEnvironmentConfigCloudNetworkingDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaEnvironmentConfigCloudNetworkingDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEnvironmentConfigCloudNetworkingDataSourceModel](state)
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
