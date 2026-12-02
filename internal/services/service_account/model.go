// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ServiceAccountModel struct {
	ID                types.String      `tfsdk:"id" json:"id,computed"`
	Name              types.String      `tfsdk:"name" json:"name,required,create_only"`
	Description       types.String      `tfsdk:"description" json:"description,optional"`
	OrganizationRole  types.String      `tfsdk:"organization_role" json:"organization_role,computed_optional"`
	ArchivedAt        timetypes.RFC3339 `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	ArchivedByActorID types.String      `tfsdk:"archived_by_actor_id" json:"archived_by_actor_id,computed"`
	CreatedAt         timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID  types.String      `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	UpdatedAt         timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UpdatedByActorID  types.String      `tfsdk:"updated_by_actor_id" json:"updated_by_actor_id,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m ServiceAccountModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ServiceAccountModel) MarshalJSONForUpdate(state ServiceAccountModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}
