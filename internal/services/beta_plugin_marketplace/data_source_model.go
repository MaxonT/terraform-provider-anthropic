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

type BetaPluginMarketplaceDataSourceModel struct {
	ID                            types.String                                                        `tfsdk:"id" path:"marketplace_id,computed" json:"id,computed"`
	MarketplaceID                 types.String                                                        `tfsdk:"marketplace_id" path:"marketplace_id,required"`
	OrganizationID                types.String                                                        `tfsdk:"organization_id" query:"organization_id,optional"`
	Betas                         customfield.List[types.String]                                      `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt                     timetypes.RFC3339                                                   `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DefaultInstallationPreference types.String                                                        `tfsdk:"default_installation_preference" json:"default_installation_preference,computed"`
	LastSyncEndedAt               timetypes.RFC3339                                                   `tfsdk:"last_sync_ended_at" json:"last_sync_ended_at,computed" format:"date-time"`
	LastSyncReadSha               types.String                                                        `tfsdk:"last_sync_read_sha" json:"last_sync_read_sha,computed"`
	Name                          types.String                                                        `tfsdk:"name" json:"name,computed"`
	Source                        types.String                                                        `tfsdk:"source" json:"source,computed"`
	SyncStatus                    types.String                                                        `tfsdk:"sync_status" json:"sync_status,computed"`
	Owner                         customfield.NestedObject[BetaPluginMarketplaceOwnerDataSourceModel] `tfsdk:"owner" json:"owner,computed"`
}

func (m *BetaPluginMarketplaceDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationPluginMarketplaceGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationPluginMarketplaceGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.OrganizationID.IsNull() {
		params.OrganizationID = param.NewOpt(m.OrganizationID.ValueString())
	}

	return
}

type BetaPluginMarketplaceOwnerDataSourceModel struct {
	Organization *BetaPluginMarketplaceOwnerDataSourceModelOrganization `tfsdk:"organization" json:"organization,computed"`
	User         *BetaPluginMarketplaceOwnerDataSourceModelUser         `tfsdk:"user" json:"user,computed"`
}

type BetaPluginMarketplaceOwnerDataSourceModelOrganization struct {
}

type BetaPluginMarketplaceOwnerDataSourceModelUser struct {
	UserID types.String `tfsdk:"user_id" json:"user_id,computed"`
}

func (u *BetaPluginMarketplaceOwnerDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Organization = new(BetaPluginMarketplaceOwnerDataSourceModelOrganization)
		}
		return apijson.Unmarshal(raw, u.Organization)
	case "user":
		u.Organization = nil
		if u.User == nil {
			u.User = new(BetaPluginMarketplaceOwnerDataSourceModelUser)
		}
		return apijson.Unmarshal(raw, u.User)
	default:
		u.Organization = nil
		u.User = nil
	}
	return nil
}

func (u *BetaPluginMarketplaceOwnerDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaPluginMarketplaceOwnerDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaPluginMarketplaceOwnerDataSourceModel](state)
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
