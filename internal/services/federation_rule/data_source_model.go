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

type FederationRuleDataSourceModel struct {
	ID                     types.String                                                  `tfsdk:"id" path:"federation_rule_id,computed" json:"id,computed"`
	FederationRuleID       types.String                                                  `tfsdk:"federation_rule_id" path:"federation_rule_id,optional"`
	AppliesToAllWorkspaces types.Bool                                                    `tfsdk:"applies_to_all_workspaces" json:"applies_to_all_workspaces,computed"`
	ArchivedAt             timetypes.RFC3339                                             `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	ArchivedByActorID      types.String                                                  `tfsdk:"archived_by_actor_id" json:"archived_by_actor_id,computed"`
	CreatedAt              timetypes.RFC3339                                             `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID       types.String                                                  `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	Description            types.String                                                  `tfsdk:"description" json:"description,computed"`
	IssuerID               types.String                                                  `tfsdk:"issuer_id" json:"issuer_id,computed"`
	IssuerName             types.String                                                  `tfsdk:"issuer_name" json:"issuer_name,computed"`
	Name                   types.String                                                  `tfsdk:"name" json:"name,computed"`
	OAuthScope             types.String                                                  `tfsdk:"oauth_scope" json:"oauth_scope,computed"`
	TokenLifetimeSeconds   types.Int64                                                   `tfsdk:"token_lifetime_seconds" json:"token_lifetime_seconds,computed"`
	UpdatedAt              timetypes.RFC3339                                             `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UpdatedByActorID       types.String                                                  `tfsdk:"updated_by_actor_id" json:"updated_by_actor_id,computed"`
	WorkspaceIDs           customfield.List[types.String]                                `tfsdk:"workspace_ids" json:"workspace_ids,computed"`
	Match                  customfield.NestedObject[FederationRuleMatchDataSourceModel]  `tfsdk:"match" json:"match,computed"`
	Target                 customfield.NestedObject[FederationRuleTargetDataSourceModel] `tfsdk:"target" json:"target,computed"`
	FindOneBy              *FederationRuleFindOneByDataSourceModel                       `tfsdk:"find_one_by"`
}

func (m *FederationRuleDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationFederationRuleListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationFederationRuleListParams{
		Limit: anthropic.Int(100),
	}

	if !m.FindOneBy.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.FindOneBy.IncludeArchived.ValueBool())
	}
	if !m.FindOneBy.IssuerID.IsNull() {
		params.IssuerID = param.NewOpt(m.FindOneBy.IssuerID.ValueString())
	}

	return
}

type FederationRuleMatchDataSourceModel struct {
	Audience      types.String                  `tfsdk:"audience" json:"audience,computed"`
	Claims        customfield.Map[types.String] `tfsdk:"claims" json:"claims,computed"`
	Condition     types.String                  `tfsdk:"condition" json:"condition,computed"`
	SubjectPrefix types.String                  `tfsdk:"subject_prefix" json:"subject_prefix,computed"`
}

type FederationRuleTargetDataSourceModel struct {
	ServiceAccount *FederationRuleTargetDataSourceModelServiceAccount `tfsdk:"service_account" json:"service_account,computed"`
}

type FederationRuleTargetDataSourceModelServiceAccount struct {
	ServiceAccountID   types.String `tfsdk:"service_account_id" json:"service_account_id,computed"`
	ServiceAccountName types.String `tfsdk:"service_account_name" json:"service_account_name,computed"`
}

type FederationRuleFindOneByDataSourceModel struct {
	IncludeArchived types.Bool   `tfsdk:"include_archived" query:"include_archived,computed_optional"`
	IssuerID        types.String `tfsdk:"issuer_id" query:"issuer_id,optional"`
}

func (u *FederationRuleTargetDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "service_account":

		if u.ServiceAccount == nil {
			u.ServiceAccount = new(FederationRuleTargetDataSourceModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.ServiceAccount = nil
	}
	return nil
}

func (u *FederationRuleTargetDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.ServiceAccount != nil:
		return apijson.UnmarshalComputed(raw, u.ServiceAccount)
	}
	return u.UnmarshalJSON(raw)
}

func (u FederationRuleTargetDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[FederationRuleTargetDataSourceModel](state)
	switch {
	case u.ServiceAccount != nil:
		return apijson.MarshalVariant(u.ServiceAccount, prior, "ServiceAccount", update, "type", "service_account")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
