// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory_store

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaBedrockMemoryStoreModel struct {
	ID          types.String                                                   `tfsdk:"id" json:"id,computed"`
	Backend     customfield.NestedObject[BetaBedrockMemoryStoreBackendModel]   `tfsdk:"backend" json:"backend,computed_optional,create_only"`
	Name        types.String                                                   `tfsdk:"name" json:"name,required"`
	Description types.String                                                   `tfsdk:"description" json:"description,optional"`
	Metadata    customfield.Map[types.String]                                  `tfsdk:"metadata" json:"metadata,optional"`
	Betas       customfield.List[types.String]                                 `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt  timetypes.RFC3339                                              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339                                              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ResourceARN types.String                                                   `tfsdk:"resource_arn" json:"resource_arn,computed"`
	UpdatedAt   timetypes.RFC3339                                              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	CreatedBy   customfield.NestedObject[BetaBedrockMemoryStoreCreatedByModel] `tfsdk:"created_by" json:"created_by,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaBedrockMemoryStoreModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaBedrockMemoryStoreModel) MarshalJSONForUpdate(state BetaBedrockMemoryStoreModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaBedrockMemoryStoreBackendModel struct {
	Managed *BetaBedrockMemoryStoreBackendModelManaged `tfsdk:"managed" json:"managed,required"`
}

type BetaBedrockMemoryStoreBackendModelManaged struct {
}

type BetaBedrockMemoryStoreCreatedByModel struct {
	PersonActor *BetaBedrockMemoryStoreCreatedByModelPersonActor `tfsdk:"person_actor" json:"person_actor,computed"`
	RoleActor   *BetaBedrockMemoryStoreCreatedByModelRoleActor   `tfsdk:"role_actor" json:"role_actor,computed"`
}

type BetaBedrockMemoryStoreCreatedByModelPersonActor struct {
	Issuer  types.String `tfsdk:"issuer" json:"issuer,computed"`
	Subject types.String `tfsdk:"subject" json:"subject,computed"`
}

type BetaBedrockMemoryStoreCreatedByModelRoleActor struct {
	ARN    types.String `tfsdk:"arn" json:"arn,computed"`
	RoleID types.String `tfsdk:"role_id" json:"role_id,computed"`
}

func (u *BetaBedrockMemoryStoreBackendModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "managed":

		if u.Managed == nil {
			u.Managed = new(BetaBedrockMemoryStoreBackendModelManaged)
		}
		return apijson.Unmarshal(raw, u.Managed)
	default:
		u.Managed = nil
	}
	return nil
}

func (u *BetaBedrockMemoryStoreBackendModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Managed != nil:
		return apijson.UnmarshalComputed(raw, u.Managed)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockMemoryStoreBackendModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockMemoryStoreBackendModel](state)
	switch {
	case u.Managed != nil:
		return apijson.MarshalVariant(u.Managed, prior, "Managed", update, "type", "managed")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockMemoryStoreCreatedByModel) UnmarshalJSON(raw []byte) error {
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
			u.PersonActor = new(BetaBedrockMemoryStoreCreatedByModelPersonActor)
		}
		return apijson.Unmarshal(raw, u.PersonActor)
	case "role_actor":
		u.PersonActor = nil
		if u.RoleActor == nil {
			u.RoleActor = new(BetaBedrockMemoryStoreCreatedByModelRoleActor)
		}
		return apijson.Unmarshal(raw, u.RoleActor)
	default:
		u.PersonActor = nil
		u.RoleActor = nil
	}
	return nil
}

func (u *BetaBedrockMemoryStoreCreatedByModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaBedrockMemoryStoreCreatedByModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockMemoryStoreCreatedByModel](state)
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
