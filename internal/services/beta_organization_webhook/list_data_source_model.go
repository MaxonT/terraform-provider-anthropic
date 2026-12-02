// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_organization_webhook

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaOrganizationWebhooksDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaOrganizationWebhooksItemsDataSourceModel] `json:"data,computed"`
}

type BetaOrganizationWebhooksDataSourceModel struct {
	Order    types.String                                                               `tfsdk:"order" query:"order,optional"`
	Betas    customfield.List[types.String]                                             `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems types.Int64                                                                `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[BetaOrganizationWebhooksItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaOrganizationWebhooksDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationWebhookListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationWebhookListParams{
		Betas: customfield.Strings(m.Betas),
		Limit: anthropic.Int(100),
	}

	if !m.Order.IsNull() {
		params.Order = anthropic.BetaOrganizationWebhookListParamsOrder(m.Order.ValueString())
	}

	return
}

type BetaOrganizationWebhooksItemsDataSourceModel struct {
	ID             types.String                  `tfsdk:"id" json:"id,computed"`
	CreatedAt      timetypes.RFC3339             `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description    types.String                  `tfsdk:"description" json:"description,computed"`
	DisabledReason types.String                  `tfsdk:"disabled_reason" json:"disabled_reason,computed"`
	EnabledEvents  customfield.Set[types.String] `tfsdk:"enabled_events" json:"enabled_events,computed"`
	Name           types.String                  `tfsdk:"name" json:"name,computed"`
	State          types.String                  `tfsdk:"state" json:"state,computed"`
	UpdatedAt      timetypes.RFC3339             `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	URL            types.String                  `tfsdk:"url" json:"url,computed"`
}
