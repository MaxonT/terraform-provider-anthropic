// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package effective_spend_limit

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type EffectiveSpendLimitsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[EffectiveSpendLimitsItemsDataSourceModel] `json:"data,computed"`
}

type EffectiveSpendLimitsDataSourceModel struct {
	Period   customfield.List[types.String]                                         `tfsdk:"period" query:"period,optional"`
	UserIDs  customfield.List[types.String]                                         `tfsdk:"user_ids" query:"user_ids,optional"`
	MaxItems types.Int64                                                            `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[EffectiveSpendLimitsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *EffectiveSpendLimitsDataSourceModel) toListParams(ctx context.Context) (params anthropic.OrganizationSpendLimitEffectiveListParams, diags diag.Diagnostics) {
	mPeriod := []anthropic.SpendLimitPeriod{}
	diags.Append(m.Period.ElementsAs(ctx, &mPeriod, true)...)
	if diags.HasError() {
		return
	}
	mUserIDs := []string{}
	diags.Append(m.UserIDs.ElementsAs(ctx, &mUserIDs, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.OrganizationSpendLimitEffectiveListParams{
		Period:  mPeriod,
		UserIDs: mUserIDs,
		Limit:   anthropic.Int(1000),
	}

	return
}

type EffectiveSpendLimitsItemsDataSourceModel struct {
	Actor             customfield.NestedObject[EffectiveSpendLimitsActorDataSourceModel]  `tfsdk:"actor" json:"actor,computed"`
	Amount            types.String                                                        `tfsdk:"amount" json:"amount,computed"`
	Currency          types.String                                                        `tfsdk:"currency" json:"currency,computed"`
	Period            types.String                                                        `tfsdk:"period" json:"period,computed"`
	PeriodToDateSpend types.String                                                        `tfsdk:"period_to_date_spend" json:"period_to_date_spend,computed"`
	Scope             customfield.NestedObject[EffectiveSpendLimitsScopeDataSourceModel]  `tfsdk:"scope" json:"scope,computed"`
	Source            customfield.NestedObject[EffectiveSpendLimitsSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	SpendLimitID      types.String                                                        `tfsdk:"spend_limit_id" json:"spend_limit_id,computed"`
}

type EffectiveSpendLimitsActorDataSourceModel struct {
	UserActor         *EffectiveSpendLimitsActorDataSourceModelUserActor         `tfsdk:"user_actor" json:"user_actor,computed"`
	ScopedAPIKeyActor *EffectiveSpendLimitsActorDataSourceModelScopedAPIKeyActor `tfsdk:"scoped_api_key_actor" json:"scoped_api_key_actor,computed"`
}

type EffectiveSpendLimitsActorDataSourceModelUserActor struct {
	Deleted      types.Bool   `tfsdk:"deleted" json:"deleted,computed"`
	EmailAddress types.String `tfsdk:"email_address" json:"email_address,computed"`
	Name         types.String `tfsdk:"name" json:"name,computed"`
	UserID       types.String `tfsdk:"user_id" json:"user_id,computed"`
}

type EffectiveSpendLimitsActorDataSourceModelScopedAPIKeyActor struct {
	ScopedAPIKeyID types.String `tfsdk:"scoped_api_key_id" json:"scoped_api_key_id,computed"`
}

type EffectiveSpendLimitsScopeDataSourceModel struct {
	User                *EffectiveSpendLimitsScopeDataSourceModelUser                `tfsdk:"user" json:"user,computed"`
	SeatTier            *EffectiveSpendLimitsScopeDataSourceModelSeatTier            `tfsdk:"seat_tier" json:"seat_tier,computed"`
	RBACGroup           *EffectiveSpendLimitsScopeDataSourceModelRBACGroup           `tfsdk:"rbac_group" json:"rbac_group,computed"`
	OrganizationService *EffectiveSpendLimitsScopeDataSourceModelOrganizationService `tfsdk:"organization_service" json:"organization_service,computed"`
	Organization        *EffectiveSpendLimitsScopeDataSourceModelOrganization        `tfsdk:"organization" json:"organization,computed"`
	Workspace           *EffectiveSpendLimitsScopeDataSourceModelWorkspace           `tfsdk:"workspace" json:"workspace,computed"`
	UsageTier           *EffectiveSpendLimitsScopeDataSourceModelUsageTier           `tfsdk:"usage_tier" json:"usage_tier,computed"`
}

type EffectiveSpendLimitsScopeDataSourceModelUser struct {
	UserID types.String `tfsdk:"user_id" json:"user_id,computed"`
}

type EffectiveSpendLimitsScopeDataSourceModelSeatTier struct {
	SeatTier types.String `tfsdk:"seat_tier" json:"seat_tier,computed"`
}

type EffectiveSpendLimitsScopeDataSourceModelRBACGroup struct {
	RBACGroupID types.String `tfsdk:"rbac_group_id" json:"rbac_group_id,computed"`
}

type EffectiveSpendLimitsScopeDataSourceModelOrganizationService struct {
	Service types.String `tfsdk:"service" json:"service,computed"`
}

type EffectiveSpendLimitsScopeDataSourceModelOrganization struct {
}

type EffectiveSpendLimitsScopeDataSourceModelWorkspace struct {
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type EffectiveSpendLimitsScopeDataSourceModelUsageTier struct {
}

type EffectiveSpendLimitsSourceDataSourceModel struct {
	User                *EffectiveSpendLimitsSourceDataSourceModelUser                `tfsdk:"user" json:"user,computed"`
	SeatTier            *EffectiveSpendLimitsSourceDataSourceModelSeatTier            `tfsdk:"seat_tier" json:"seat_tier,computed"`
	RBACGroup           *EffectiveSpendLimitsSourceDataSourceModelRBACGroup           `tfsdk:"rbac_group" json:"rbac_group,computed"`
	OrganizationService *EffectiveSpendLimitsSourceDataSourceModelOrganizationService `tfsdk:"organization_service" json:"organization_service,computed"`
	Organization        *EffectiveSpendLimitsSourceDataSourceModelOrganization        `tfsdk:"organization" json:"organization,computed"`
	Workspace           *EffectiveSpendLimitsSourceDataSourceModelWorkspace           `tfsdk:"workspace" json:"workspace,computed"`
	UsageTier           *EffectiveSpendLimitsSourceDataSourceModelUsageTier           `tfsdk:"usage_tier" json:"usage_tier,computed"`
}

type EffectiveSpendLimitsSourceDataSourceModelUser struct {
	UserID types.String `tfsdk:"user_id" json:"user_id,computed"`
}

type EffectiveSpendLimitsSourceDataSourceModelSeatTier struct {
	SeatTier types.String `tfsdk:"seat_tier" json:"seat_tier,computed"`
}

type EffectiveSpendLimitsSourceDataSourceModelRBACGroup struct {
	RBACGroupID types.String `tfsdk:"rbac_group_id" json:"rbac_group_id,computed"`
}

type EffectiveSpendLimitsSourceDataSourceModelOrganizationService struct {
	Service types.String `tfsdk:"service" json:"service,computed"`
}

type EffectiveSpendLimitsSourceDataSourceModelOrganization struct {
}

type EffectiveSpendLimitsSourceDataSourceModelWorkspace struct {
	WorkspaceID types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
}

type EffectiveSpendLimitsSourceDataSourceModelUsageTier struct {
}

func (u *EffectiveSpendLimitsActorDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.UserActor = new(EffectiveSpendLimitsActorDataSourceModelUserActor)
		}
		return apijson.Unmarshal(raw, u.UserActor)
	case "scoped_api_key_actor":
		u.UserActor = nil
		if u.ScopedAPIKeyActor == nil {
			u.ScopedAPIKeyActor = new(EffectiveSpendLimitsActorDataSourceModelScopedAPIKeyActor)
		}
		return apijson.Unmarshal(raw, u.ScopedAPIKeyActor)
	default:
		u.UserActor = nil
		u.ScopedAPIKeyActor = nil
	}
	return nil
}

func (u *EffectiveSpendLimitsActorDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u EffectiveSpendLimitsActorDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[EffectiveSpendLimitsActorDataSourceModel](state)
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

func (u *EffectiveSpendLimitsScopeDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.User = new(EffectiveSpendLimitsScopeDataSourceModelUser)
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
			u.SeatTier = new(EffectiveSpendLimitsScopeDataSourceModelSeatTier)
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
			u.RBACGroup = new(EffectiveSpendLimitsScopeDataSourceModelRBACGroup)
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
			u.OrganizationService = new(EffectiveSpendLimitsScopeDataSourceModelOrganizationService)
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
			u.Organization = new(EffectiveSpendLimitsScopeDataSourceModelOrganization)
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
			u.Workspace = new(EffectiveSpendLimitsScopeDataSourceModelWorkspace)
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
			u.UsageTier = new(EffectiveSpendLimitsScopeDataSourceModelUsageTier)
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

func (u *EffectiveSpendLimitsScopeDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u EffectiveSpendLimitsScopeDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[EffectiveSpendLimitsScopeDataSourceModel](state)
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

func (u *EffectiveSpendLimitsSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.User = new(EffectiveSpendLimitsSourceDataSourceModelUser)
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
			u.SeatTier = new(EffectiveSpendLimitsSourceDataSourceModelSeatTier)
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
			u.RBACGroup = new(EffectiveSpendLimitsSourceDataSourceModelRBACGroup)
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
			u.OrganizationService = new(EffectiveSpendLimitsSourceDataSourceModelOrganizationService)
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
			u.Organization = new(EffectiveSpendLimitsSourceDataSourceModelOrganization)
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
			u.Workspace = new(EffectiveSpendLimitsSourceDataSourceModelWorkspace)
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
			u.UsageTier = new(EffectiveSpendLimitsSourceDataSourceModelUsageTier)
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

func (u *EffectiveSpendLimitsSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u EffectiveSpendLimitsSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[EffectiveSpendLimitsSourceDataSourceModel](state)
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
