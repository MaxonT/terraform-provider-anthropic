// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaTunnelCertificateDataSourceModel struct {
	ID            types.String                   `tfsdk:"id" path:"certificate_id,computed" json:"id,computed"`
	CertificateID types.String                   `tfsdk:"certificate_id" path:"certificate_id,required"`
	TunnelID      types.String                   `tfsdk:"tunnel_id" path:"tunnel_id,required" json:"tunnel_id,computed"`
	Betas         customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt    timetypes.RFC3339              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt     timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ExpiresAt     timetypes.RFC3339              `tfsdk:"expires_at" json:"expires_at,computed" format:"date-time"`
	Fingerprint   types.String                   `tfsdk:"fingerprint" json:"fingerprint,computed"`
}

func (m *BetaTunnelCertificateDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaTunnelCertificateGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaTunnelCertificateGetParams{
		TunnelID: m.TunnelID.ValueString(),
		Betas:    customfield.Strings(m.Betas),
	}

	return
}
