// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_spend_limit

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaSpendLimitModel struct {
	ID        types.String                   `tfsdk:"id" json:"id,computed"`
	Amount    types.String                   `tfsdk:"amount" json:"amount,required"`
	Scope     *BetaSpendLimitScopeModel      `tfsdk:"scope" json:"scope,required"`
	Period    types.String                   `tfsdk:"period" json:"period,computed_optional"`
	Betas     customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Currency  types.String                   `tfsdk:"currency" json:"currency,computed"`
	IsEnabled types.Bool                     `tfsdk:"is_enabled" json:"is_enabled,computed"`
	UpdatedAt timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m BetaSpendLimitModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaSpendLimitModel) MarshalJSONForUpdate(state BetaSpendLimitModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaSpendLimitScopeModel struct {
	User         *BetaSpendLimitScopeModelUser         `tfsdk:"user" json:"user,optional"`
	Organization *BetaSpendLimitScopeModelOrganization `tfsdk:"organization" json:"organization,optional"`
	Workspace    *BetaSpendLimitScopeModelWorkspace    `tfsdk:"workspace" json:"workspace,optional"`
}

type BetaSpendLimitScopeModelUser struct {
	UserID types.String `tfsdk:"user_id" json:"user_id,optional"`
}

type BetaSpendLimitScopeModelOrganization struct {
}

type BetaSpendLimitScopeModelWorkspace struct {
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,optional"`
}

func (u *BetaSpendLimitScopeModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "user":
		u.Organization = nil
		u.Workspace = nil
		if u.User == nil {
			u.User = new(BetaSpendLimitScopeModelUser)
		}
		return apijson.Unmarshal(raw, u.User)
	case "organization":
		u.User = nil
		u.Workspace = nil
		if u.Organization == nil {
			u.Organization = new(BetaSpendLimitScopeModelOrganization)
		}
		return apijson.Unmarshal(raw, u.Organization)
	case "workspace":
		u.User = nil
		u.Organization = nil
		if u.Workspace == nil {
			u.Workspace = new(BetaSpendLimitScopeModelWorkspace)
		}
		return apijson.Unmarshal(raw, u.Workspace)
	default:
		u.User = nil
		u.Organization = nil
		u.Workspace = nil
	}
	return nil
}

func (u *BetaSpendLimitScopeModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.User != nil:
		return apijson.UnmarshalComputed(raw, u.User)
	case u.Organization != nil:
		return apijson.UnmarshalComputed(raw, u.Organization)
	case u.Workspace != nil:
		return apijson.UnmarshalComputed(raw, u.Workspace)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaSpendLimitScopeModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaSpendLimitScopeModel](state)
	switch {
	case u.User != nil:
		return apijson.MarshalVariant(u.User, prior, "User", update, "type", "user")
	case u.Organization != nil:
		return apijson.MarshalVariant(u.Organization, prior, "Organization", update, "type", "organization")
	case u.Workspace != nil:
		return apijson.MarshalVariant(u.Workspace, prior, "Workspace", update, "type", "workspace")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
