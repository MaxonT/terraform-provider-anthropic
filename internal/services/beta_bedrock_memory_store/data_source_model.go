// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory_store

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaBedrockMemoryStoreDataSourceModel struct {
	ID            types.String                                                             `tfsdk:"id" path:"memory_store_id,computed" json:"id,computed"`
	MemoryStoreID types.String                                                             `tfsdk:"memory_store_id" path:"memory_store_id,required"`
	Betas         customfield.List[types.String]                                           `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt    timetypes.RFC3339                                                        `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt     timetypes.RFC3339                                                        `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description   types.String                                                             `tfsdk:"description" json:"description,computed"`
	Name          types.String                                                             `tfsdk:"name" json:"name,computed"`
	ResourceARN   types.String                                                             `tfsdk:"resource_arn" json:"resource_arn,computed"`
	UpdatedAt     timetypes.RFC3339                                                        `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Metadata      customfield.Map[types.String]                                            `tfsdk:"metadata" json:"metadata,computed"`
	Backend       customfield.NestedObject[BetaBedrockMemoryStoreBackendDataSourceModel]   `tfsdk:"backend" json:"backend,computed"`
	CreatedBy     customfield.NestedObject[BetaBedrockMemoryStoreCreatedByDataSourceModel] `tfsdk:"created_by" json:"created_by,computed"`
}

func (m *BetaBedrockMemoryStoreDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaBedrockMemoryStoreGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaBedrockMemoryStoreGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaBedrockMemoryStoreBackendDataSourceModel struct {
	Managed *BetaBedrockMemoryStoreBackendDataSourceModelManaged `tfsdk:"managed" json:"managed,computed"`
}

type BetaBedrockMemoryStoreBackendDataSourceModelManaged struct {
}

type BetaBedrockMemoryStoreCreatedByDataSourceModel struct {
	PersonActor *BetaBedrockMemoryStoreCreatedByDataSourceModelPersonActor `tfsdk:"person_actor" json:"person_actor,computed"`
	RoleActor   *BetaBedrockMemoryStoreCreatedByDataSourceModelRoleActor   `tfsdk:"role_actor" json:"role_actor,computed"`
}

type BetaBedrockMemoryStoreCreatedByDataSourceModelPersonActor struct {
	Issuer  types.String `tfsdk:"issuer" json:"issuer,computed"`
	Subject types.String `tfsdk:"subject" json:"subject,computed"`
}

type BetaBedrockMemoryStoreCreatedByDataSourceModelRoleActor struct {
	ARN    types.String `tfsdk:"arn" json:"arn,computed"`
	RoleID types.String `tfsdk:"role_id" json:"role_id,computed"`
}

func (u *BetaBedrockMemoryStoreBackendDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "managed":

		if u.Managed == nil {
			u.Managed = new(BetaBedrockMemoryStoreBackendDataSourceModelManaged)
		}
		return apijson.Unmarshal(raw, u.Managed)
	default:
		u.Managed = nil
	}
	return nil
}

func (u *BetaBedrockMemoryStoreBackendDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Managed != nil:
		return apijson.UnmarshalComputed(raw, u.Managed)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockMemoryStoreBackendDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockMemoryStoreBackendDataSourceModel](state)
	switch {
	case u.Managed != nil:
		return apijson.MarshalVariant(u.Managed, prior, "Managed", update, "type", "managed")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockMemoryStoreCreatedByDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "person_actor":
		u.RoleActor = nil
		if u.PersonActor == nil {
			u.PersonActor = new(BetaBedrockMemoryStoreCreatedByDataSourceModelPersonActor)
		}
		return apijson.Unmarshal(raw, u.PersonActor)
	case "role_actor":
		u.PersonActor = nil
		if u.RoleActor == nil {
			u.RoleActor = new(BetaBedrockMemoryStoreCreatedByDataSourceModelRoleActor)
		}
		return apijson.Unmarshal(raw, u.RoleActor)
	default:
		u.PersonActor = nil
		u.RoleActor = nil
	}
	return nil
}

func (u *BetaBedrockMemoryStoreCreatedByDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.PersonActor != nil:
		return apijson.UnmarshalComputed(raw, u.PersonActor)
	case u.RoleActor != nil:
		return apijson.UnmarshalComputed(raw, u.RoleActor)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockMemoryStoreCreatedByDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockMemoryStoreCreatedByDataSourceModel](state)
	switch {
	case u.PersonActor != nil:
		return apijson.MarshalVariant(u.PersonActor, prior, "PersonActor", update, "type", "person_actor")
	case u.RoleActor != nil:
		return apijson.MarshalVariant(u.RoleActor, prior, "RoleActor", update, "type", "role_actor")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
