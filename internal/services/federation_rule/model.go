// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule

import (
	"slices"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type FederationRuleModel struct {
	ID                     types.String                   `tfsdk:"id" json:"id,computed"`
	IssuerID               types.String                   `tfsdk:"issuer_id" json:"issuer_id,required,create_only"`
	Name                   types.String                   `tfsdk:"name" json:"name,required"`
	OAuthScope             types.String                   `tfsdk:"oauth_scope" json:"oauth_scope,required"`
	Match                  *FederationRuleMatchModel      `tfsdk:"match" json:"match,required"`
	Target                 *FederationRuleTargetModel     `tfsdk:"target" json:"target,required"`
	Description            types.String                   `tfsdk:"description" json:"description,optional"`
	WorkspaceID            types.String                   `tfsdk:"workspace_id" json:"workspace_id,optional,no_refresh"`
	AppliesToAllWorkspaces types.Bool                     `tfsdk:"applies_to_all_workspaces" json:"applies_to_all_workspaces,computed_optional"`
	TokenLifetimeSeconds   types.Int64                    `tfsdk:"token_lifetime_seconds" json:"token_lifetime_seconds,computed_optional"`
	ArchivedAt             timetypes.RFC3339              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	ArchivedByActorID      types.String                   `tfsdk:"archived_by_actor_id" json:"archived_by_actor_id,computed"`
	CreatedAt              timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID       types.String                   `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	IssuerName             types.String                   `tfsdk:"issuer_name" json:"issuer_name,computed"`
	UpdatedAt              timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UpdatedByActorID       types.String                   `tfsdk:"updated_by_actor_id" json:"updated_by_actor_id,computed"`
	WorkspaceIDs           customfield.List[types.String] `tfsdk:"workspace_ids" json:"workspace_ids,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m FederationRuleModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m FederationRuleModel) MarshalJSONForUpdate(state FederationRuleModel) (data []byte, err error) {
	if !m.WorkspaceID.IsNull() && !m.sendsWorkspaceID(state) {
		m.WorkspaceID, state.WorkspaceID = types.StringNull(), types.StringNull()
	}
	return apijson.MarshalForUpdate(m, state)
}

// sendsWorkspaceID reports whether an update can carry the planned workspace_id.
// The API takes it as the rule's only workspace: the update fails on a rule
// enabled for several, and disables the workspace of a rule enabled for one. That
// one has to be the planned workspace or the one the configuration named before,
// because any other is not this attribute's to disable.
func (m FederationRuleModel) sendsWorkspaceID(state FederationRuleModel) bool {
	switch enabled := customfield.Strings(state.WorkspaceIDs); len(enabled) {
	case 0:
		return true
	case 1:
		return enabled[0] == m.WorkspaceID.ValueString() || enabled[0] == state.WorkspaceID.ValueString()
	default:
		return false
	}
}

// refreshedWorkspaceID is the workspace_id a refresh records: the one in state
// for as long as the rule is enabled for it. After that it is null, so that the
// plan shows the workspace someone took off the rule outside Terraform. An older
// rule can list no workspaces at all, which says nothing either way.
func refreshedWorkspaceID(current types.String, enabled []string) types.String {
	if len(enabled) == 0 || slices.Contains(enabled, current.ValueString()) {
		return current
	}
	return types.StringNull()
}

type FederationRuleMatchModel struct {
	Audience      types.String                  `tfsdk:"audience" json:"audience,optional"`
	Claims        customfield.Map[types.String] `tfsdk:"claims" json:"claims,optional,replaced_whole"`
	Condition     types.String                  `tfsdk:"condition" json:"condition,optional"`
	SubjectPrefix types.String                  `tfsdk:"subject_prefix" json:"subject_prefix,optional"`
}

type FederationRuleTargetModel struct {
	ServiceAccount *FederationRuleTargetModelServiceAccount `tfsdk:"service_account" json:"service_account,required"`
}

type FederationRuleTargetModelServiceAccount struct {
	ServiceAccountID   types.String `tfsdk:"service_account_id" json:"service_account_id,optional"`
	ServiceAccountName types.String `tfsdk:"service_account_name" json:"service_account_name,computed"`
}

func (u *FederationRuleTargetModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "service_account":

		if u.ServiceAccount == nil {
			u.ServiceAccount = new(FederationRuleTargetModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.ServiceAccount = nil
	}
	return nil
}

func (u *FederationRuleTargetModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.ServiceAccount != nil:
		return apijson.UnmarshalComputed(raw, u.ServiceAccount)
	}
	return u.UnmarshalJSON(raw)
}

func (u FederationRuleTargetModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[FederationRuleTargetModel](state)
	switch {
	case u.ServiceAccount != nil:
		return apijson.MarshalVariant(u.ServiceAccount, prior, "ServiceAccount", update, "type", "service_account")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
