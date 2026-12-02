// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_plugin_marketplace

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

type BetaPluginMarketplacesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaPluginMarketplacesItemsDataSourceModel] `json:"data,computed"`
}

type BetaPluginMarketplacesDataSourceModel struct {
	OrganizationID types.String                                                             `tfsdk:"organization_id" query:"organization_id,optional"`
	OwnerType      types.String                                                             `tfsdk:"owner_type" query:"owner_type,optional"`
	Source         types.String                                                             `tfsdk:"source" query:"source,optional"`
	Betas          customfield.List[types.String]                                           `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems       types.Int64                                                              `tfsdk:"max_items"`
	Items          customfield.NestedObjectList[BetaPluginMarketplacesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaPluginMarketplacesDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationPluginMarketplaceListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationPluginMarketplaceListParams{
		Betas: customfield.Strings(m.Betas),
		Limit: anthropic.Int(1000),
	}

	if !m.OrganizationID.IsNull() {
		params.OrganizationID = param.NewOpt(m.OrganizationID.ValueString())
	}
	if !m.OwnerType.IsNull() {
		params.OwnerType = anthropic.BetaOrganizationPluginMarketplaceListParamsOwnerType(m.OwnerType.ValueString())
	}
	if !m.Source.IsNull() {
		params.Source = anthropic.BetaOrganizationPluginMarketplaceListParamsSource(m.Source.ValueString())
	}

	return
}

type BetaPluginMarketplacesItemsDataSourceModel struct {
	ID                            types.String                                                         `tfsdk:"id" json:"id,computed"`
	CreatedAt                     timetypes.RFC3339                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DefaultInstallationPreference types.String                                                         `tfsdk:"default_installation_preference" json:"default_installation_preference,computed"`
	LastSyncEndedAt               timetypes.RFC3339                                                    `tfsdk:"last_sync_ended_at" json:"last_sync_ended_at,computed" format:"date-time"`
	LastSyncReadSha               types.String                                                         `tfsdk:"last_sync_read_sha" json:"last_sync_read_sha,computed"`
	Name                          types.String                                                         `tfsdk:"name" json:"name,computed"`
	Owner                         customfield.NestedObject[BetaPluginMarketplacesOwnerDataSourceModel] `tfsdk:"owner" json:"owner,computed"`
	Source                        types.String                                                         `tfsdk:"source" json:"source,computed"`
	SyncStatus                    types.String                                                         `tfsdk:"sync_status" json:"sync_status,computed"`
}

type BetaPluginMarketplacesOwnerDataSourceModel struct {
	Organization *BetaPluginMarketplacesOwnerDataSourceModelOrganization `tfsdk:"organization" json:"organization,computed"`
	User         *BetaPluginMarketplacesOwnerDataSourceModelUser         `tfsdk:"user" json:"user,computed"`
}

type BetaPluginMarketplacesOwnerDataSourceModelOrganization struct {
}

type BetaPluginMarketplacesOwnerDataSourceModelUser struct {
	UserID types.String `tfsdk:"user_id" json:"user_id,computed"`
}

func (u *BetaPluginMarketplacesOwnerDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "organization":
		u.User = nil
		if u.Organization == nil {
			u.Organization = new(BetaPluginMarketplacesOwnerDataSourceModelOrganization)
		}
		return apijson.Unmarshal(raw, u.Organization)
	case "user":
		u.Organization = nil
		if u.User == nil {
			u.User = new(BetaPluginMarketplacesOwnerDataSourceModelUser)
		}
		return apijson.Unmarshal(raw, u.User)
	default:
		u.Organization = nil
		u.User = nil
	}
	return nil
}

func (u *BetaPluginMarketplacesOwnerDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Organization != nil:
		return apijson.UnmarshalComputed(raw, u.Organization)
	case u.User != nil:
		return apijson.UnmarshalComputed(raw, u.User)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaPluginMarketplacesOwnerDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaPluginMarketplacesOwnerDataSourceModel](state)
	switch {
	case u.Organization != nil:
		return apijson.MarshalVariant(u.Organization, prior, "Organization", update, "type", "organization")
	case u.User != nil:
		return apijson.MarshalVariant(u.User, prior, "User", update, "type", "user")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
