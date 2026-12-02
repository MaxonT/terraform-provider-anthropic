// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaVaultsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaVaultsItemsDataSourceModel] `json:"data,computed"`
}

type BetaVaultsDataSourceModel struct {
	IncludeArchived types.Bool                                                   `tfsdk:"include_archived" query:"include_archived,optional"`
	Betas           customfield.List[types.String]                               `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                  `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaVaultsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaVaultsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaVaultListParams, diags diag.Diagnostics) {
	params = anthropic.BetaVaultListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaVaultsItemsDataSourceModel struct {
	ID          types.String                  `tfsdk:"id" json:"id,computed"`
	ArchivedAt  timetypes.RFC3339             `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339             `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName types.String                  `tfsdk:"display_name" json:"display_name,computed"`
	Metadata    customfield.Map[types.String] `tfsdk:"metadata" json:"metadata,computed"`
	UpdatedAt   timetypes.RFC3339             `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}
