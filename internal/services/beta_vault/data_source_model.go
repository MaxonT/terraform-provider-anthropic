// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaVaultDataSourceModel struct {
	ID          types.String                   `tfsdk:"id" path:"vault_id,computed" json:"id,computed"`
	VaultID     types.String                   `tfsdk:"vault_id" path:"vault_id,required"`
	Betas       customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt  timetypes.RFC3339              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName types.String                   `tfsdk:"display_name" json:"display_name,computed"`
	UpdatedAt   timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Metadata    customfield.Map[types.String]  `tfsdk:"metadata" json:"metadata,computed"`
}

func (m *BetaVaultDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaVaultGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaVaultGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}
