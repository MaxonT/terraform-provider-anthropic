// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account

import (
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ServiceAccountDataSourceModel struct {
	ID                types.String      `tfsdk:"id" path:"service_account_id,computed" json:"id,computed"`
	ServiceAccountID  types.String      `tfsdk:"service_account_id" path:"service_account_id,required"`
	ArchivedAt        timetypes.RFC3339 `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	ArchivedByActorID types.String      `tfsdk:"archived_by_actor_id" json:"archived_by_actor_id,computed"`
	CreatedAt         timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	CreatedByActorID  types.String      `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
	Description       types.String      `tfsdk:"description" json:"description,computed"`
	Name              types.String      `tfsdk:"name" json:"name,computed"`
	OrganizationRole  types.String      `tfsdk:"organization_role" json:"organization_role,computed"`
	UpdatedAt         timetypes.RFC3339 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UpdatedByActorID  types.String      `tfsdk:"updated_by_actor_id" json:"updated_by_actor_id,computed"`
}
