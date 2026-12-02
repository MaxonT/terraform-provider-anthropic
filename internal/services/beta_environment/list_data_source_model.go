// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_environment

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaEnvironmentsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaEnvironmentsItemsDataSourceModel] `json:"data,computed"`
}

type BetaEnvironmentsDataSourceModel struct {
	IncludeArchived types.Bool                                                         `tfsdk:"include_archived" query:"include_archived,computed_optional"`
	Betas           customfield.List[types.String]                                     `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                        `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaEnvironmentsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaEnvironmentsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaEnvironmentListParams, diags diag.Diagnostics) {
	params = anthropic.BetaEnvironmentListParams{
		Betas: customfield.Strings(m.Betas),
		Limit: anthropic.Int(1000),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaEnvironmentsItemsDataSourceModel struct {
	ID          types.String                                                    `tfsdk:"id" json:"id,computed"`
	ArchivedAt  types.String                                                    `tfsdk:"archived_at" json:"archived_at,computed"`
	Config      customfield.NestedObject[BetaEnvironmentsConfigDataSourceModel] `tfsdk:"config" json:"config,computed"`
	CreatedAt   types.String                                                    `tfsdk:"created_at" json:"created_at,computed"`
	Description types.String                                                    `tfsdk:"description" json:"description,computed"`
	Metadata    customfield.Map[types.String]                                   `tfsdk:"metadata" json:"metadata,computed"`
	Name        types.String                                                    `tfsdk:"name" json:"name,computed"`
	UpdatedAt   types.String                                                    `tfsdk:"updated_at" json:"updated_at,computed"`
	Scope       types.String                                                    `tfsdk:"scope" json:"scope,computed"`
}

type BetaEnvironmentsConfigDataSourceModel struct {
	Cloud      *BetaEnvironmentsConfigDataSourceModelCloud      `tfsdk:"cloud" json:"cloud,computed"`
	SelfHosted *BetaEnvironmentsConfigDataSourceModelSelfHosted `tfsdk:"self_hosted" json:"self_hosted,computed"`
}

type BetaEnvironmentsConfigDataSourceModelCloud struct {
	Networking customfield.NestedObject[BetaEnvironmentsConfigCloudNetworkingDataSourceModel] `tfsdk:"networking" json:"networking,computed"`
	Packages   customfield.NestedObject[BetaEnvironmentsConfigCloudPackagesDataSourceModel]   `tfsdk:"packages" json:"packages,computed"`
}

type BetaEnvironmentsConfigCloudNetworkingDataSourceModel struct {
	Unrestricted *BetaEnvironmentsConfigCloudNetworkingDataSourceModelUnrestricted `tfsdk:"unrestricted" json:"unrestricted,computed"`
	Limited      *BetaEnvironmentsConfigCloudNetworkingDataSourceModelLimited      `tfsdk:"limited" json:"limited,computed"`
}

type BetaEnvironmentsConfigCloudNetworkingDataSourceModelUnrestricted struct {
}

type BetaEnvironmentsConfigCloudNetworkingDataSourceModelLimited struct {
	AllowMCPServers      types.Bool                                          `tfsdk:"allow_mcp_servers" json:"allow_mcp_servers,computed"`
	AllowPackageManagers types.Bool                                          `tfsdk:"allow_package_managers" json:"allow_package_managers,computed"`
	AllowedHosts         customfield.List[customfield.CaseInsensitiveString] `tfsdk:"allowed_hosts" json:"allowed_hosts,computed"`
}

type BetaEnvironmentsConfigCloudPackagesDataSourceModel struct {
	Apt   customfield.List[types.String] `tfsdk:"apt" json:"apt,computed"`
	Cargo customfield.List[types.String] `tfsdk:"cargo" json:"cargo,computed"`
	Gem   customfield.List[types.String] `tfsdk:"gem" json:"gem,computed"`
	Go    customfield.List[types.String] `tfsdk:"go" json:"go,computed"`
	Npm   customfield.List[types.String] `tfsdk:"npm" json:"npm,computed"`
	Pip   customfield.List[types.String] `tfsdk:"pip" json:"pip,computed"`
	Type  types.String                   `tfsdk:"type" json:"type,computed"`
}

type BetaEnvironmentsConfigDataSourceModelSelfHosted struct {
}

func (u *BetaEnvironmentsConfigDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Cloud = new(BetaEnvironmentsConfigDataSourceModelCloud)
		}
		return apijson.Unmarshal(raw, u.Cloud)
	case "self_hosted":
		u.Cloud = nil
		if u.SelfHosted == nil {
			u.SelfHosted = new(BetaEnvironmentsConfigDataSourceModelSelfHosted)
		}
		return apijson.Unmarshal(raw, u.SelfHosted)
	default:
		u.Cloud = nil
		u.SelfHosted = nil
	}
	return nil
}

func (u *BetaEnvironmentsConfigDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaEnvironmentsConfigDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEnvironmentsConfigDataSourceModel](state)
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

func (u *BetaEnvironmentsConfigCloudNetworkingDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Unrestricted = new(BetaEnvironmentsConfigCloudNetworkingDataSourceModelUnrestricted)
		}
		return apijson.Unmarshal(raw, u.Unrestricted)
	case "limited":
		u.Unrestricted = nil
		if u.Limited == nil {
			u.Limited = new(BetaEnvironmentsConfigCloudNetworkingDataSourceModelLimited)
		}
		return apijson.Unmarshal(raw, u.Limited)
	default:
		u.Unrestricted = nil
		u.Limited = nil
	}
	return nil
}

func (u *BetaEnvironmentsConfigCloudNetworkingDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaEnvironmentsConfigCloudNetworkingDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEnvironmentsConfigCloudNetworkingDataSourceModel](state)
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
