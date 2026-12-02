// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule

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

type FederationRulesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[FederationRulesItemsDataSourceModel] `json:"data,computed"`
}

type FederationRulesDataSourceModel struct {
	IssuerID        types.String                                                      `tfsdk:"issuer_id" query:"issuer_id,optional"`
	IncludeArchived types.Bool                                                        `tfsdk:"include_archived" query:"include_archived,computed_optional"`
	MaxItems        types.Int64                                                       `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[FederationRulesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *FederationRulesDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationFederationRuleListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationFederationRuleListParams{
		Limit: anthropic.Int(100),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}
	if !m.IssuerID.IsNull() {
		params.IssuerID = param.NewOpt(m.IssuerID.ValueString())
	}

	return
}

type FederationRulesItemsDataSourceModel struct {
	ID                     types.String                                                   `tfsdk:"id" json:"id,computed"`
	AppliesToAllWorkspaces types.Bool                                                     `tfsdk:"applies_to_all_workspaces" json:"applies_to_all_workspaces,computed"`
	ArchivedAt             timetypes.RFC3339                                              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	ArchivedByActorID      types.String                                                   `tfsdk:"archived_by_actor_id" json:"archived_by_actor_id,computed"`
	CreatedAt              timetypes.RFC3339                                              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID       types.String                                                   `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	Description            types.String                                                   `tfsdk:"description" json:"description,computed"`
	IssuerID               types.String                                                   `tfsdk:"issuer_id" json:"issuer_id,computed"`
	IssuerName             types.String                                                   `tfsdk:"issuer_name" json:"issuer_name,computed"`
	Match                  customfield.NestedObject[FederationRulesMatchDataSourceModel]  `tfsdk:"match" json:"match,computed"`
	Name                   types.String                                                   `tfsdk:"name" json:"name,computed"`
	OAuthScope             types.String                                                   `tfsdk:"oauth_scope" json:"oauth_scope,computed"`
	Target                 customfield.NestedObject[FederationRulesTargetDataSourceModel] `tfsdk:"target" json:"target,computed"`
	TokenLifetimeSeconds   types.Int64                                                    `tfsdk:"token_lifetime_seconds" json:"token_lifetime_seconds,computed"`
	UpdatedAt              timetypes.RFC3339                                              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UpdatedByActorID       types.String                                                   `tfsdk:"updated_by_actor_id" json:"updated_by_actor_id,computed"`
	WorkspaceIDs           customfield.List[types.String]                                 `tfsdk:"workspace_ids" json:"workspace_ids,computed"`
}

type FederationRulesMatchDataSourceModel struct {
	Audience      types.String                  `tfsdk:"audience" json:"audience,computed"`
	Claims        customfield.Map[types.String] `tfsdk:"claims" json:"claims,computed"`
	Condition     types.String                  `tfsdk:"condition" json:"condition,computed"`
	SubjectPrefix types.String                  `tfsdk:"subject_prefix" json:"subject_prefix,computed"`
}

type FederationRulesTargetDataSourceModel struct {
	ServiceAccount *FederationRulesTargetDataSourceModelServiceAccount `tfsdk:"service_account" json:"service_account,computed"`
}

type FederationRulesTargetDataSourceModelServiceAccount struct {
	ServiceAccountID   types.String `tfsdk:"service_account_id" json:"service_account_id,computed"`
	ServiceAccountName types.String `tfsdk:"service_account_name" json:"service_account_name,computed"`
}

func (u *FederationRulesTargetDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "service_account":

		if u.ServiceAccount == nil {
			u.ServiceAccount = new(FederationRulesTargetDataSourceModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.ServiceAccount = nil
	}
	return nil
}

func (u *FederationRulesTargetDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.ServiceAccount != nil:
		return apijson.UnmarshalComputed(raw, u.ServiceAccount)
	}
	return u.UnmarshalJSON(raw)
}

func (u FederationRulesTargetDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[FederationRulesTargetDataSourceModel](state)
	switch {
	case u.ServiceAccount != nil:
		return apijson.MarshalVariant(u.ServiceAccount, prior, "ServiceAccount", update, "type", "service_account")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
