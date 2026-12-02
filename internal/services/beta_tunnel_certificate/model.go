// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaTunnelCertificateModel struct {
	ID               types.String                   `tfsdk:"id" json:"id,computed,create_only"`
	TunnelID         types.String                   `tfsdk:"tunnel_id" path:"tunnel_id,required"`
	CACertificatePEM types.String                   `tfsdk:"ca_certificate_pem" json:"ca_certificate_pem,required,no_refresh,create_only"`
	Betas            customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt       timetypes.RFC3339              `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt        timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ExpiresAt        timetypes.RFC3339              `tfsdk:"expires_at" json:"expires_at,computed" format:"date-time"`
	Fingerprint      types.String                   `tfsdk:"fingerprint" json:"fingerprint,computed"`
}

func (m BetaTunnelCertificateModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaTunnelCertificateModel) MarshalJSONForUpdate(state BetaTunnelCertificateModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
