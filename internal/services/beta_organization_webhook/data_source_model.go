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

type BetaOrganizationWebhookDataSourceModel struct {
	ID                types.String                   `tfsdk:"id" path:"webhook_endpoint_id,computed" json:"id,computed"`
	WebhookEndpointID types.String                   `tfsdk:"webhook_endpoint_id" path:"webhook_endpoint_id,required"`
	Betas             customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt         timetypes.RFC3339              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                   `tfsdk:"description" json:"description,computed"`
	DisabledReason    types.String                   `tfsdk:"disabled_reason" json:"disabled_reason,computed"`
	Name              types.String                   `tfsdk:"name" json:"name,computed"`
	State             types.String                   `tfsdk:"state" json:"state,computed"`
	UpdatedAt         timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	URL               types.String                   `tfsdk:"url" json:"url,computed"`
	EnabledEvents     customfield.Set[types.String]  `tfsdk:"enabled_events" json:"enabled_events,computed"`
}

func (m *BetaOrganizationWebhookDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationWebhookGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationWebhookGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}
