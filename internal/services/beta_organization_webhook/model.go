// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_organization_webhook

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaOrganizationWebhookModel struct {
	ID             types.String                   `tfsdk:"id" json:"id,computed"`
	URL            types.String                   `tfsdk:"url" json:"url,required"`
	EnabledEvents  *[]types.String                `tfsdk:"enabled_events" json:"enabled_events,required"`
	Description    types.String                   `tfsdk:"description" json:"description,computed_optional"`
	Name           types.String                   `tfsdk:"name" json:"name,computed_optional"`
	Betas          customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt      timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisabledReason types.String                   `tfsdk:"disabled_reason" json:"disabled_reason,computed"`
	State          types.String                   `tfsdk:"state" json:"state,computed"`
	UpdatedAt      timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m BetaOrganizationWebhookModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaOrganizationWebhookModel) MarshalJSONForUpdate(state BetaOrganizationWebhookModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
