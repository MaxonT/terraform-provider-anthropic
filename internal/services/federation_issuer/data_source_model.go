// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_issuer

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type FederationIssuerDataSourceModel struct {
	ID                    types.String                                                        `tfsdk:"id" path:"federation_issuer_id,computed" json:"id,computed"`
	FederationIssuerID    types.String                                                        `tfsdk:"federation_issuer_id" path:"federation_issuer_id,required"`
	ArchivedAt            timetypes.RFC3339                                                   `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	ArchivedByActorID     types.String                                                        `tfsdk:"archived_by_actor_id" json:"archived_by_actor_id,computed"`
	CheckJTI              types.Bool                                                          `tfsdk:"check_jti" json:"check_jti,computed"`
	CreatedAt             timetypes.RFC3339                                                   `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID      types.String                                                        `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	IssuerURL             types.String                                                        `tfsdk:"issuer_url" json:"issuer_url,computed"`
	JWKSPollingDisabledAt timetypes.RFC3339                                                   `tfsdk:"jwks_polling_disabled_at" json:"jwks_polling_disabled_at,computed" format:"date-time"`
	MaxJWTLifetimeSeconds types.Int64                                                         `tfsdk:"max_jwt_lifetime_seconds" json:"max_jwt_lifetime_seconds,computed"`
	Name                  types.String                                                        `tfsdk:"name" json:"name,computed"`
	UpdatedAt             timetypes.RFC3339                                                   `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UpdatedByActorID      types.String                                                        `tfsdk:"updated_by_actor_id" json:"updated_by_actor_id,computed"`
	JWKS                  customfield.NestedObject[FederationIssuerJWKSDataSourceModel]       `tfsdk:"jwks" json:"jwks,computed"`
	PollStatus            customfield.NestedObject[FederationIssuerPollStatusDataSourceModel] `tfsdk:"poll_status" json:"poll_status,computed"`
}

type FederationIssuerJWKSDataSourceModel struct {
	Discovery   *FederationIssuerJWKSDataSourceModelDiscovery   `tfsdk:"discovery" json:"discovery,computed"`
	ExplicitURL *FederationIssuerJWKSDataSourceModelExplicitURL `tfsdk:"explicit_url" json:"explicit_url,computed"`
	Inline      *FederationIssuerJWKSDataSourceModelInline      `tfsdk:"inline" json:"inline,computed"`
}

type FederationIssuerJWKSDataSourceModelDiscovery struct {
	CACertPEM     types.String `tfsdk:"ca_cert_pem" json:"ca_cert_pem,computed"`
	DiscoveryBase types.String `tfsdk:"discovery_base" json:"discovery_base,computed"`
}

type FederationIssuerJWKSDataSourceModelExplicitURL struct {
	URL       types.String `tfsdk:"url" json:"url,computed"`
	CACertPEM types.String `tfsdk:"ca_cert_pem" json:"ca_cert_pem,computed"`
}

type FederationIssuerJWKSDataSourceModelInline struct {
	Keys jsontypes.Normalized `tfsdk:"keys" json:"keys,computed"`
}

type FederationIssuerPollStatusDataSourceModel struct {
	ConsecutiveFailures types.Int64       `tfsdk:"consecutive_failures" json:"consecutive_failures,computed"`
	LastFetchedAt       timetypes.RFC3339 `tfsdk:"last_fetched_at" json:"last_fetched_at,computed" format:"date-time"`
	NextPollAt          timetypes.RFC3339 `tfsdk:"next_poll_at" json:"next_poll_at,computed" format:"date-time"`
}

func (u *FederationIssuerJWKSDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "discovery":
		u.ExplicitURL = nil
		u.Inline = nil
		if u.Discovery == nil {
			u.Discovery = new(FederationIssuerJWKSDataSourceModelDiscovery)
		}
		return apijson.Unmarshal(raw, u.Discovery)
	case "explicit_url":
		u.Discovery = nil
		u.Inline = nil
		if u.ExplicitURL == nil {
			u.ExplicitURL = new(FederationIssuerJWKSDataSourceModelExplicitURL)
		}
		return apijson.Unmarshal(raw, u.ExplicitURL)
	case "inline":
		u.Discovery = nil
		u.ExplicitURL = nil
		if u.Inline == nil {
			u.Inline = new(FederationIssuerJWKSDataSourceModelInline)
		}
		return apijson.Unmarshal(raw, u.Inline)
	default:
		u.Discovery = nil
		u.ExplicitURL = nil
		u.Inline = nil
	}
	return nil
}

func (u *FederationIssuerJWKSDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Discovery != nil:
		return apijson.UnmarshalComputed(raw, u.Discovery)
	case u.ExplicitURL != nil:
		return apijson.UnmarshalComputed(raw, u.ExplicitURL)
	case u.Inline != nil:
		return apijson.UnmarshalComputed(raw, u.Inline)
	}
	return u.UnmarshalJSON(raw)
}

func (u FederationIssuerJWKSDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[FederationIssuerJWKSDataSourceModel](state)
	switch {
	case u.Discovery != nil:
		return apijson.MarshalVariant(u.Discovery, prior, "Discovery", update, "type", "discovery")
	case u.ExplicitURL != nil:
		return apijson.MarshalVariant(u.ExplicitURL, prior, "ExplicitURL", update, "type", "explicit_url")
	case u.Inline != nil:
		return apijson.MarshalVariant(u.Inline, prior, "Inline", update, "type", "inline")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
