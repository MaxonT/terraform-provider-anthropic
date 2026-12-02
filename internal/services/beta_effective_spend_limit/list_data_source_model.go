// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_effective_spend_limit

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaEffectiveSpendLimitsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaEffectiveSpendLimitsItemsDataSourceModel] `json:"data,computed"`
}

type BetaEffectiveSpendLimitsDataSourceModel struct {
	Period   customfield.List[types.String]                                             `tfsdk:"period" query:"period,optional"`
	UserIDs  customfield.List[types.String]                                             `tfsdk:"user_ids" query:"user_ids,optional"`
	MaxItems types.Int64                                                                `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[BetaEffectiveSpendLimitsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaEffectiveSpendLimitsDataSourceModel) toListParams(ctx context.Context) (params anthropic.BetaOrganizationSpendLimitEffectiveListParams, diags diag.Diagnostics) {
	mPeriod := []anthropic.BetaSpendLimitPeriod{}
	diags.Append(m.Period.ElementsAs(ctx, &mPeriod, true)...)
	if diags.HasError() {
		return
	}
	mUserIDs := []string{}
	diags.Append(m.UserIDs.ElementsAs(ctx, &mUserIDs, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.BetaOrganizationSpendLimitEffectiveListParams{
		Period:  mPeriod,
		UserIDs: mUserIDs,
		Limit:   anthropic.Int(1000),
	}

	return
}

type BetaEffectiveSpendLimitsItemsDataSourceModel struct {
	Actor             customfield.NestedObject[BetaEffectiveSpendLimitsActorDataSourceModel]  `tfsdk:"actor" json:"actor,computed"`
	Amount            types.String                                                            `tfsdk:"amount" json:"amount,computed"`
	Currency          types.String                                                            `tfsdk:"currency" json:"currency,computed"`
	Period            types.String                                                            `tfsdk:"period" json:"period,computed"`
	PeriodToDateSpend types.String                                                            `tfsdk:"period_to_date_spend" json:"period_to_date_spend,computed"`
	Scope             customfield.NestedObject[BetaEffectiveSpendLimitsScopeDataSourceModel]  `tfsdk:"scope" json:"scope,computed"`
	Source            customfield.NestedObject[BetaEffectiveSpendLimitsSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	SpendLimitID      types.String                                                            `tfsdk:"spend_limit_id" json:"spend_limit_id,computed"`
}

type BetaEffectiveSpendLimitsActorDataSourceModel struct {
	UserActor         *BetaEffectiveSpendLimitsActorDataSourceModelUserActor         `tfsdk:"user_actor" json:"user_actor,computed"`
	ScopedAPIKeyActor *BetaEffectiveSpendLimitsActorDataSourceModelScopedAPIKeyActor `tfsdk:"scoped_api_key_actor" json:"scoped_api_key_actor,computed"`
}

type BetaEffectiveSpendLimitsActorDataSourceModelUserActor struct {
	Deleted      types.Bool   `tfsdk:"deleted" json:"deleted,computed"`
	EmailAddress types.String `tfsdk:"email_address" json:"email_address,computed"`
	Name         types.String `tfsdk:"name" json:"name,computed"`
	UserID       types.String `tfsdk:"user_id" json:"user_id,computed"`
}

type BetaEffectiveSpendLimitsActorDataSourceModelScopedAPIKeyActor struct {
	ScopedAPIKeyID types.String `tfsdk:"scoped_api_key_id" json:"scoped_api_key_id,computed"`
}

type BetaEffectiveSpendLimitsScopeDataSourceModel struct {
	User                *BetaEffectiveSpendLimitsScopeDataSourceModelUser                `tfsdk:"user" json:"user,computed"`
	SeatTier            *BetaEffectiveSpendLimitsScopeDataSourceModelSeatTier            `tfsdk:"seat_tier" json:"seat_tier,computed"`
	RBACGroup           *BetaEffectiveSpendLimitsScopeDataSourceModelRBACGroup           `tfsdk:"rbac_group" json:"rbac_group,computed"`
	OrganizationService *BetaEffectiveSpendLimitsScopeDataSourceModelOrganizationService `tfsdk:"organization_service" json:"organization_service,computed"`
	Organization        *BetaEffectiveSpendLimitsScopeDataSourceModelOrganization        `tfsdk:"organization" json:"organization,computed"`
	Workspace           *BetaEffectiveSpendLimitsScopeDataSourceModelWorkspace           `tfsdk:"workspace" json:"workspace,computed"`
	UsageTier           *BetaEffectiveSpendLimitsScopeDataSourceModelUsageTier           `tfsdk:"usage_tier" json:"usage_tier,computed"`
}

type BetaEffectiveSpendLimitsScopeDataSourceModelUser struct {
	UserID types.String `tfsdk:"user_id" json:"user_id,computed"`
}

type BetaEffectiveSpendLimitsScopeDataSourceModelSeatTier struct {
	SeatTier types.String `tfsdk:"seat_tier" json:"seat_tier,computed"`
}

type BetaEffectiveSpendLimitsScopeDataSourceModelRBACGroup struct {
	RBACGroupID types.String `tfsdk:"rbac_group_id" json:"rbac_group_id,computed"`
}

type BetaEffectiveSpendLimitsScopeDataSourceModelOrganizationService struct {
	Service types.String `tfsdk:"service" json:"service,computed"`
}

type BetaEffectiveSpendLimitsScopeDataSourceModelOrganization struct {
}

type BetaEffectiveSpendLimitsScopeDataSourceModelWorkspace struct {
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaEffectiveSpendLimitsScopeDataSourceModelUsageTier struct {
}

type BetaEffectiveSpendLimitsSourceDataSourceModel struct {
	User                *BetaEffectiveSpendLimitsSourceDataSourceModelUser                `tfsdk:"user" json:"user,computed"`
	SeatTier            *BetaEffectiveSpendLimitsSourceDataSourceModelSeatTier            `tfsdk:"seat_tier" json:"seat_tier,computed"`
	RBACGroup           *BetaEffectiveSpendLimitsSourceDataSourceModelRBACGroup           `tfsdk:"rbac_group" json:"rbac_group,computed"`
	OrganizationService *BetaEffectiveSpendLimitsSourceDataSourceModelOrganizationService `tfsdk:"organization_service" json:"organization_service,computed"`
	Organization        *BetaEffectiveSpendLimitsSourceDataSourceModelOrganization        `tfsdk:"organization" json:"organization,computed"`
	Workspace           *BetaEffectiveSpendLimitsSourceDataSourceModelWorkspace           `tfsdk:"workspace" json:"workspace,computed"`
	UsageTier           *BetaEffectiveSpendLimitsSourceDataSourceModelUsageTier           `tfsdk:"usage_tier" json:"usage_tier,computed"`
}

type BetaEffectiveSpendLimitsSourceDataSourceModelUser struct {
	UserID types.String `tfsdk:"user_id" json:"user_id,computed"`
}

type BetaEffectiveSpendLimitsSourceDataSourceModelSeatTier struct {
	SeatTier types.String `tfsdk:"seat_tier" json:"seat_tier,computed"`
}

type BetaEffectiveSpendLimitsSourceDataSourceModelRBACGroup struct {
	RBACGroupID types.String `tfsdk:"rbac_group_id" json:"rbac_group_id,computed"`
}

type BetaEffectiveSpendLimitsSourceDataSourceModelOrganizationService struct {
	Service types.String `tfsdk:"service" json:"service,computed"`
}

type BetaEffectiveSpendLimitsSourceDataSourceModelOrganization struct {
}

type BetaEffectiveSpendLimitsSourceDataSourceModelWorkspace struct {
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type BetaEffectiveSpendLimitsSourceDataSourceModelUsageTier struct {
}

func (u *BetaEffectiveSpendLimitsActorDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "user_actor":
		u.ScopedAPIKeyActor = nil
		if u.UserActor == nil {
			u.UserActor = new(BetaEffectiveSpendLimitsActorDataSourceModelUserActor)
		}
		return apijson.Unmarshal(raw, u.UserActor)
	case "scoped_api_key_actor":
		u.UserActor = nil
		if u.ScopedAPIKeyActor == nil {
			u.ScopedAPIKeyActor = new(BetaEffectiveSpendLimitsActorDataSourceModelScopedAPIKeyActor)
		}
		return apijson.Unmarshal(raw, u.ScopedAPIKeyActor)
	default:
		u.UserActor = nil
		u.ScopedAPIKeyActor = nil
	}
	return nil
}

func (u *BetaEffectiveSpendLimitsActorDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.UserActor != nil:
		return apijson.UnmarshalComputed(raw, u.UserActor)
	case u.ScopedAPIKeyActor != nil:
		return apijson.UnmarshalComputed(raw, u.ScopedAPIKeyActor)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaEffectiveSpendLimitsActorDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEffectiveSpendLimitsActorDataSourceModel](state)
	switch {
	case u.UserActor != nil:
		return apijson.MarshalVariant(u.UserActor, prior, "UserActor", update, "type", "user_actor")
	case u.ScopedAPIKeyActor != nil:
		return apijson.MarshalVariant(u.ScopedAPIKeyActor, prior, "ScopedAPIKeyActor", update, "type", "scoped_api_key_actor")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaEffectiveSpendLimitsScopeDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "user":
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.User == nil {
			u.User = new(BetaEffectiveSpendLimitsScopeDataSourceModelUser)
		}
		return apijson.Unmarshal(raw, u.User)
	case "seat_tier":
		u.User = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.SeatTier == nil {
			u.SeatTier = new(BetaEffectiveSpendLimitsScopeDataSourceModelSeatTier)
		}
		return apijson.Unmarshal(raw, u.SeatTier)
	case "rbac_group":
		u.User = nil
		u.SeatTier = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.RBACGroup == nil {
			u.RBACGroup = new(BetaEffectiveSpendLimitsScopeDataSourceModelRBACGroup)
		}
		return apijson.Unmarshal(raw, u.RBACGroup)
	case "organization_service":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.OrganizationService == nil {
			u.OrganizationService = new(BetaEffectiveSpendLimitsScopeDataSourceModelOrganizationService)
		}
		return apijson.Unmarshal(raw, u.OrganizationService)
	case "organization":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.Organization == nil {
			u.Organization = new(BetaEffectiveSpendLimitsScopeDataSourceModelOrganization)
		}
		return apijson.Unmarshal(raw, u.Organization)
	case "workspace":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.UsageTier = nil
		if u.Workspace == nil {
			u.Workspace = new(BetaEffectiveSpendLimitsScopeDataSourceModelWorkspace)
		}
		return apijson.Unmarshal(raw, u.Workspace)
	case "usage_tier":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		if u.UsageTier == nil {
			u.UsageTier = new(BetaEffectiveSpendLimitsScopeDataSourceModelUsageTier)
		}
		return apijson.Unmarshal(raw, u.UsageTier)
	default:
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
	}
	return nil
}

func (u *BetaEffectiveSpendLimitsScopeDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.User != nil:
		return apijson.UnmarshalComputed(raw, u.User)
	case u.SeatTier != nil:
		return apijson.UnmarshalComputed(raw, u.SeatTier)
	case u.RBACGroup != nil:
		return apijson.UnmarshalComputed(raw, u.RBACGroup)
	case u.OrganizationService != nil:
		return apijson.UnmarshalComputed(raw, u.OrganizationService)
	case u.Organization != nil:
		return apijson.UnmarshalComputed(raw, u.Organization)
	case u.Workspace != nil:
		return apijson.UnmarshalComputed(raw, u.Workspace)
	case u.UsageTier != nil:
		return apijson.UnmarshalComputed(raw, u.UsageTier)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaEffectiveSpendLimitsScopeDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEffectiveSpendLimitsScopeDataSourceModel](state)
	switch {
	case u.User != nil:
		return apijson.MarshalVariant(u.User, prior, "User", update, "type", "user")
	case u.SeatTier != nil:
		return apijson.MarshalVariant(u.SeatTier, prior, "SeatTier", update, "type", "seat_tier")
	case u.RBACGroup != nil:
		return apijson.MarshalVariant(u.RBACGroup, prior, "RBACGroup", update, "type", "rbac_group")
	case u.OrganizationService != nil:
		return apijson.MarshalVariant(u.OrganizationService, prior, "OrganizationService", update, "type", "organization_service")
	case u.Organization != nil:
		return apijson.MarshalVariant(u.Organization, prior, "Organization", update, "type", "organization")
	case u.Workspace != nil:
		return apijson.MarshalVariant(u.Workspace, prior, "Workspace", update, "type", "workspace")
	case u.UsageTier != nil:
		return apijson.MarshalVariant(u.UsageTier, prior, "UsageTier", update, "type", "usage_tier")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaEffectiveSpendLimitsSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "user":
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.User == nil {
			u.User = new(BetaEffectiveSpendLimitsSourceDataSourceModelUser)
		}
		return apijson.Unmarshal(raw, u.User)
	case "seat_tier":
		u.User = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.SeatTier == nil {
			u.SeatTier = new(BetaEffectiveSpendLimitsSourceDataSourceModelSeatTier)
		}
		return apijson.Unmarshal(raw, u.SeatTier)
	case "rbac_group":
		u.User = nil
		u.SeatTier = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.RBACGroup == nil {
			u.RBACGroup = new(BetaEffectiveSpendLimitsSourceDataSourceModelRBACGroup)
		}
		return apijson.Unmarshal(raw, u.RBACGroup)
	case "organization_service":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.OrganizationService == nil {
			u.OrganizationService = new(BetaEffectiveSpendLimitsSourceDataSourceModelOrganizationService)
		}
		return apijson.Unmarshal(raw, u.OrganizationService)
	case "organization":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Workspace = nil
		u.UsageTier = nil
		if u.Organization == nil {
			u.Organization = new(BetaEffectiveSpendLimitsSourceDataSourceModelOrganization)
		}
		return apijson.Unmarshal(raw, u.Organization)
	case "workspace":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.UsageTier = nil
		if u.Workspace == nil {
			u.Workspace = new(BetaEffectiveSpendLimitsSourceDataSourceModelWorkspace)
		}
		return apijson.Unmarshal(raw, u.Workspace)
	case "usage_tier":
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		if u.UsageTier == nil {
			u.UsageTier = new(BetaEffectiveSpendLimitsSourceDataSourceModelUsageTier)
		}
		return apijson.Unmarshal(raw, u.UsageTier)
	default:
		u.User = nil
		u.SeatTier = nil
		u.RBACGroup = nil
		u.OrganizationService = nil
		u.Organization = nil
		u.Workspace = nil
		u.UsageTier = nil
	}
	return nil
}

func (u *BetaEffectiveSpendLimitsSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.User != nil:
		return apijson.UnmarshalComputed(raw, u.User)
	case u.SeatTier != nil:
		return apijson.UnmarshalComputed(raw, u.SeatTier)
	case u.RBACGroup != nil:
		return apijson.UnmarshalComputed(raw, u.RBACGroup)
	case u.OrganizationService != nil:
		return apijson.UnmarshalComputed(raw, u.OrganizationService)
	case u.Organization != nil:
		return apijson.UnmarshalComputed(raw, u.Organization)
	case u.Workspace != nil:
		return apijson.UnmarshalComputed(raw, u.Workspace)
	case u.UsageTier != nil:
		return apijson.UnmarshalComputed(raw, u.UsageTier)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaEffectiveSpendLimitsSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaEffectiveSpendLimitsSourceDataSourceModel](state)
	switch {
	case u.User != nil:
		return apijson.MarshalVariant(u.User, prior, "User", update, "type", "user")
	case u.SeatTier != nil:
		return apijson.MarshalVariant(u.SeatTier, prior, "SeatTier", update, "type", "seat_tier")
	case u.RBACGroup != nil:
		return apijson.MarshalVariant(u.RBACGroup, prior, "RBACGroup", update, "type", "rbac_group")
	case u.OrganizationService != nil:
		return apijson.MarshalVariant(u.OrganizationService, prior, "OrganizationService", update, "type", "organization_service")
	case u.Organization != nil:
		return apijson.MarshalVariant(u.Organization, prior, "Organization", update, "type", "organization")
	case u.Workspace != nil:
		return apijson.MarshalVariant(u.Workspace, prior, "Workspace", update, "type", "workspace")
	case u.UsageTier != nil:
		return apijson.MarshalVariant(u.UsageTier, prior, "UsageTier", update, "type", "usage_tier")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
