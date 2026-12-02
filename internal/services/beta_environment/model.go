// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaEnvironmentModel struct {
	ID          types.String                                         `tfsdk:"id" json:"id,computed"`
	Name        types.String                                         `tfsdk:"name" json:"name,required"`
	Description types.String                                         `tfsdk:"description" json:"description,optional"`
	Metadata    customfield.Map[types.String]                        `tfsdk:"metadata" json:"metadata,optional"`
	Scope       types.String                                         `tfsdk:"scope" json:"scope,computed_optional"`
	Config      customfield.NestedObject[BetaEnvironmentConfigModel] `tfsdk:"config" json:"config,computed_optional"`
	Betas       customfield.List[types.String]                       `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt  types.String                                         `tfsdk:"archived_at" json:"archived_at,computed"`
	CreatedAt   types.String                                         `tfsdk:"created_at" json:"created_at,computed"`
	UpdatedAt   types.String                                         `tfsdk:"updated_at" json:"updated_at,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaEnvironmentModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaEnvironmentModel) MarshalJSONForUpdate(state BetaEnvironmentModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaEnvironmentConfigModel struct {
	Cloud      *BetaEnvironmentConfigModelCloud      `tfsdk:"cloud" json:"cloud,optional"`
	SelfHosted *BetaEnvironmentConfigModelSelfHosted `tfsdk:"self_hosted" json:"self_hosted,optional"`
}

type BetaEnvironmentConfigModelCloud struct {
	Networking customfield.NestedObject[BetaEnvironmentConfigCloudNetworkingModel] `tfsdk:"networking" json:"networking,computed_optional"`
	Packages   customfield.NestedObject[BetaEnvironmentConfigCloudPackagesModel]   `tfsdk:"packages" json:"packages,computed_optional"`
}

type BetaEnvironmentConfigCloudNetworkingModel struct {
	Unrestricted *BetaEnvironmentConfigCloudNetworkingModelUnrestricted `tfsdk:"unrestricted" json:"unrestricted,optional"`
	Limited      *BetaEnvironmentConfigCloudNetworkingModelLimited      `tfsdk:"limited" json:"limited,optional"`
}

type BetaEnvironmentConfigCloudNetworkingModelUnrestricted struct {
}

type BetaEnvironmentConfigCloudNetworkingModelLimited struct {
	AllowMCPServers      types.Bool                                          `tfsdk:"allow_mcp_servers" json:"allow_mcp_servers,computed_optional"`
	AllowPackageManagers types.Bool                                          `tfsdk:"allow_package_managers" json:"allow_package_managers,computed_optional"`
	AllowedHosts         customfield.List[customfield.CaseInsensitiveString] `tfsdk:"allowed_hosts" json:"allowed_hosts,computed_optional"`
}

type BetaEnvironmentConfigCloudPackagesModel struct {
	Apt   customfield.List[types.String] `tfsdk:"apt" json:"apt,computed_optional"`
	Cargo customfield.List[types.String] `tfsdk:"cargo" json:"cargo,computed_optional"`
	Gem   customfield.List[types.String] `tfsdk:"gem" json:"gem,computed_optional"`
	Go    customfield.List[types.String] `tfsdk:"go" json:"go,computed_optional"`
	Npm   customfield.List[types.String] `tfsdk:"npm" json:"npm,computed_optional"`
	Pip   customfield.List[types.String] `tfsdk:"pip" json:"pip,computed_optional"`
	Type  types.String                   `tfsdk:"type" json:"type,computed_optional"`
}

type BetaEnvironmentConfigModelSelfHosted struct {
}

func (u *BetaEnvironmentConfigModel) UnmarshalJSON(raw []byte) error {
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
			u.Cloud = new(BetaEnvironmentConfigModelCloud)
		}
		return apijson.Unmarshal(raw, u.Cloud)
	case "self_hosted":
		u.Cloud = nil
		if u.SelfHosted == nil {
			u.SelfHosted = new(BetaEnvironmentConfigModelSelfHosted)
		}
		return apijson.Unmarshal(raw, u.SelfHosted)
	default:
		u.Cloud = nil
		u.SelfHosted = nil
	}
	return nil
}

func (u *BetaEnvironmentConfigModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaEnvironmentConfigModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEnvironmentConfigModel](state)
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

func (u *BetaEnvironmentConfigCloudNetworkingModel) UnmarshalJSON(raw []byte) error {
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
			u.Unrestricted = new(BetaEnvironmentConfigCloudNetworkingModelUnrestricted)
		}
		return apijson.Unmarshal(raw, u.Unrestricted)
	case "limited":
		u.Unrestricted = nil
		if u.Limited == nil {
			u.Limited = new(BetaEnvironmentConfigCloudNetworkingModelLimited)
		}
		return apijson.Unmarshal(raw, u.Limited)
	default:
		u.Unrestricted = nil
		u.Limited = nil
	}
	return nil
}

func (u *BetaEnvironmentConfigCloudNetworkingModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaEnvironmentConfigCloudNetworkingModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEnvironmentConfigCloudNetworkingModel](state)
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
