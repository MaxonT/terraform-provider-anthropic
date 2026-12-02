// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaTunnelCertificatesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaTunnelCertificatesItemsDataSourceModel] `json:"data,computed"`
}

type BetaTunnelCertificatesDataSourceModel struct {
	TunnelID        types.String                                                             `tfsdk:"tunnel_id" path:"tunnel_id,required"`
	IncludeArchived types.Bool                                                               `tfsdk:"include_archived" query:"include_archived,optional"`
	Betas           customfield.List[types.String]                                           `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                              `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaTunnelCertificatesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaTunnelCertificatesDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaTunnelCertificateListParams, diags diag.Diagnostics) {
	params = anthropic.BetaTunnelCertificateListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaTunnelCertificatesItemsDataSourceModel struct {
	ID          types.String      `tfsdk:"id" json:"id,computed"`
	ArchivedAt  timetypes.RFC3339 `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt   timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ExpiresAt   timetypes.RFC3339 `tfsdk:"expires_at" json:"expires_at,computed" format:"date-time"`
	Fingerprint types.String      `tfsdk:"fingerprint" json:"fingerprint,computed"`
	TunnelID    types.String      `tfsdk:"tunnel_id" json:"tunnel_id,computed"`
}
