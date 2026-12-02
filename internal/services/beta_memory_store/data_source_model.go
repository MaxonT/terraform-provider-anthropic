// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_memory_store

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaMemoryStoreDataSourceModel struct {
	ID            types.String                   `tfsdk:"id" path:"memory_store_id,computed" json:"id,computed"`
	MemoryStoreID types.String                   `tfsdk:"memory_store_id" path:"memory_store_id,required"`
	Betas         customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt    timetypes.RFC3339              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt     timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description   types.String                   `tfsdk:"description" json:"description,computed"`
	Name          types.String                   `tfsdk:"name" json:"name,computed"`
	UpdatedAt     timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Metadata      customfield.Map[types.String]  `tfsdk:"metadata" json:"metadata,computed"`
}

func (m *BetaMemoryStoreDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaMemoryStoreGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaMemoryStoreGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}
