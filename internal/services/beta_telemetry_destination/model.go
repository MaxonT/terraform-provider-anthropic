// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaTelemetryDestinationModel struct {
	ID               types.String                                                          `tfsdk:"id" json:"id,computed"`
	EndpointURL      types.String                                                          `tfsdk:"endpoint_url" json:"endpoint_url,required"`
	Workspaces       *BetaTelemetryDestinationWorkspacesModel                              `tfsdk:"workspaces" json:"workspaces,required"`
	DisplayName      types.String                                                          `tfsdk:"display_name" json:"display_name,optional"`
	HeadersWo        customfield.Map[types.String]                                         `tfsdk:"headers_wo" json:"headers,optional,no_refresh,write_only,write_only_keys=header_names"`
	Traces           customfield.NestedObject[BetaTelemetryDestinationTracesModel]         `tfsdk:"traces" json:"traces,computed_optional"`
	Betas            customfield.List[types.String]                                        `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt        timetypes.RFC3339                                                     `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt        timetypes.RFC3339                                                     `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	HeaderNames      customfield.List[types.String]                                        `tfsdk:"header_names" json:"header_names,computed"`
	DeliveryHealth   customfield.NestedObject[BetaTelemetryDestinationDeliveryHealthModel] `tfsdk:"delivery_health" json:"delivery_health,computed"`
	State            customfield.NestedObject[BetaTelemetryDestinationStateModel]          `tfsdk:"state" json:"state,computed"`
	HeadersWoVersion types.Int64                                                           `tfsdk:"headers_wo_version"`
}

func (m BetaTelemetryDestinationModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaTelemetryDestinationModel) MarshalJSONForUpdate(state BetaTelemetryDestinationModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaTelemetryDestinationWorkspacesModel struct {
	All     *BetaTelemetryDestinationWorkspacesModelAll     `tfsdk:"all" json:"all,optional"`
	Include *BetaTelemetryDestinationWorkspacesModelInclude `tfsdk:"include" json:"include,optional"`
	Exclude *BetaTelemetryDestinationWorkspacesModelExclude `tfsdk:"exclude" json:"exclude,optional"`
}

type BetaTelemetryDestinationWorkspacesModelAll struct {
}

type BetaTelemetryDestinationWorkspacesModelInclude struct {
	WorkspaceIDs customfield.Set[types.String] `tfsdk:"workspace_ids" json:"workspace_ids,optional,no_refresh"`
}

type BetaTelemetryDestinationWorkspacesModelExclude struct {
	WorkspaceIDs customfield.Set[types.String] `tfsdk:"workspace_ids" json:"workspace_ids,optional,no_refresh"`
}

type BetaTelemetryDestinationTracesModel struct {
	ContentMode     types.String `tfsdk:"content_mode" json:"content_mode,computed_optional"`
	Enabled         types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	EndpointURL     types.String `tfsdk:"endpoint_url" json:"endpoint_url,optional"`
	MaxContentBytes types.Int64  `tfsdk:"max_content_bytes" json:"max_content_bytes,optional"`
}

type BetaTelemetryDestinationDeliveryHealthModel struct {
	LastError     types.String      `tfsdk:"last_error" json:"last_error,computed"`
	LastErrorAt   timetypes.RFC3339 `tfsdk:"last_error_at" json:"last_error_at,computed" format:"date-time"`
	LastSuccessAt timetypes.RFC3339 `tfsdk:"last_success_at" json:"last_success_at,computed" format:"date-time"`
}

type BetaTelemetryDestinationStateModel struct {
	Enabled  *BetaTelemetryDestinationStateModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaTelemetryDestinationStateModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaTelemetryDestinationStateModelEnabled struct {
}

type BetaTelemetryDestinationStateModelDisabled struct {
	Reason types.String `tfsdk:"reason" json:"reason,computed,discriminator_only"`
}

func (u *BetaTelemetryDestinationWorkspacesModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "all":
		u.Include = nil
		u.Exclude = nil
		if u.All == nil {
			u.All = new(BetaTelemetryDestinationWorkspacesModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "include":
		u.All = nil
		u.Exclude = nil
		if u.Include == nil {
			u.Include = new(BetaTelemetryDestinationWorkspacesModelInclude)
		}
		return apijson.Unmarshal(raw, u.Include)
	case "exclude":
		u.All = nil
		u.Include = nil
		if u.Exclude == nil {
			u.Exclude = new(BetaTelemetryDestinationWorkspacesModelExclude)
		}
		return apijson.Unmarshal(raw, u.Exclude)
	default:
		u.All = nil
		u.Include = nil
		u.Exclude = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationWorkspacesModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.All != nil:
		return apijson.UnmarshalComputed(raw, u.All)
	case u.Include != nil:
		return apijson.UnmarshalComputed(raw, u.Include)
	case u.Exclude != nil:
		return apijson.UnmarshalComputed(raw, u.Exclude)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaTelemetryDestinationWorkspacesModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationWorkspacesModel](state)
	switch {
	case u.All != nil:
		return apijson.MarshalVariant(u.All, prior, "All", update, "type", "all")
	case u.Include != nil:
		return apijson.MarshalVariant(u.Include, prior, "Include", update, "type", "include")
	case u.Exclude != nil:
		return apijson.MarshalVariant(u.Exclude, prior, "Exclude", update, "type", "exclude")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaTelemetryDestinationStateModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaTelemetryDestinationStateModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaTelemetryDestinationStateModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationStateModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaTelemetryDestinationStateModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationStateModel](state)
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
