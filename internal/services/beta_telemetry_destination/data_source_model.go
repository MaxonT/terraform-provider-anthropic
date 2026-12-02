// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaTelemetryDestinationDataSourceModel struct {
	ID             types.String                                                                    `tfsdk:"id" path:"destination_id,computed" json:"id,computed"`
	DestinationID  types.String                                                                    `tfsdk:"destination_id" path:"destination_id,required"`
	Betas          customfield.List[types.String]                                                  `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt      timetypes.RFC3339                                                               `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName    types.String                                                                    `tfsdk:"display_name" json:"display_name,computed"`
	EndpointURL    types.String                                                                    `tfsdk:"endpoint_url" json:"endpoint_url,computed"`
	UpdatedAt      timetypes.RFC3339                                                               `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Workspaces     types.String                                                                    `tfsdk:"workspaces" json:"workspaces,computed,discriminator_only"`
	HeaderNames    customfield.List[types.String]                                                  `tfsdk:"header_names" json:"header_names,computed"`
	DeliveryHealth customfield.NestedObject[BetaTelemetryDestinationDeliveryHealthDataSourceModel] `tfsdk:"delivery_health" json:"delivery_health,computed"`
	State          customfield.NestedObject[BetaTelemetryDestinationStateDataSourceModel]          `tfsdk:"state" json:"state,computed"`
	Traces         customfield.NestedObject[BetaTelemetryDestinationTracesDataSourceModel]         `tfsdk:"traces" json:"traces,computed"`
}

func (m *BetaTelemetryDestinationDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationTelemetryDestinationGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationTelemetryDestinationGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaTelemetryDestinationDeliveryHealthDataSourceModel struct {
	LastError     types.String      `tfsdk:"last_error" json:"last_error,computed"`
	LastErrorAt   timetypes.RFC3339 `tfsdk:"last_error_at" json:"last_error_at,computed" format:"date-time"`
	LastSuccessAt timetypes.RFC3339 `tfsdk:"last_success_at" json:"last_success_at,computed" format:"date-time"`
}

type BetaTelemetryDestinationStateDataSourceModel struct {
	Enabled  *BetaTelemetryDestinationStateDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaTelemetryDestinationStateDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaTelemetryDestinationStateDataSourceModelEnabled struct {
}

type BetaTelemetryDestinationStateDataSourceModelDisabled struct {
	Reason types.String `tfsdk:"reason" json:"reason,computed,discriminator_only"`
}

type BetaTelemetryDestinationTracesDataSourceModel struct {
	ContentMode     types.String `tfsdk:"content_mode" json:"content_mode,computed"`
	Enabled         types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	EndpointURL     types.String `tfsdk:"endpoint_url" json:"endpoint_url,computed"`
	MaxContentBytes types.Int64  `tfsdk:"max_content_bytes" json:"max_content_bytes,computed"`
}

func (u *BetaTelemetryDestinationStateDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaTelemetryDestinationStateDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaTelemetryDestinationStateDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationStateDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaTelemetryDestinationStateDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationStateDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
