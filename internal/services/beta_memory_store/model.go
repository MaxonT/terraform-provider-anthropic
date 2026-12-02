// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_memory_store

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaMemoryStoreModel struct {
	ID          types.String                   `tfsdk:"id" json:"id,computed"`
	Name        types.String                   `tfsdk:"name" json:"name,required"`
	Description types.String                   `tfsdk:"description" json:"description,optional"`
	Metadata    customfield.Map[types.String]  `tfsdk:"metadata" json:"metadata,optional"`
	Betas       customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt  timetypes.RFC3339              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt   timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaMemoryStoreModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaMemoryStoreModel) MarshalJSONForUpdate(state BetaMemoryStoreModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
