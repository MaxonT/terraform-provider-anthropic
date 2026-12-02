// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_role_permission

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type RBACRolePermissionsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[RBACRolePermissionsItemsDataSourceModel] `json:"data,computed"`
}

type RBACRolePermissionsDataSourceModel struct {
	RBACRoleID types.String                                                          `tfsdk:"rbac_role_id" path:"rbac_role_id,required"`
	MaxItems   types.Int64                                                           `tfsdk:"max_items"`
	Items      customfield.NestedObjectList[RBACRolePermissionsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *RBACRolePermissionsDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationRBACRolePermissionListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationRBACRolePermissionListParams{
		Limit: anthropic.Int(1000),
	}

	return
}

type RBACRolePermissionsItemsDataSourceModel struct {
	Action   types.String                                                         `tfsdk:"action" json:"action,computed"`
	Resource customfield.NestedObject[RBACRolePermissionsResourceDataSourceModel] `tfsdk:"resource" json:"resource,computed"`
}

type RBACRolePermissionsResourceDataSourceModel struct {
	Organization   *RBACRolePermissionsResourceDataSourceModelOrganization   `tfsdk:"organization" json:"organization,computed"`
	ConnectorTool  *RBACRolePermissionsResourceDataSourceModelConnectorTool  `tfsdk:"connector_tool" json:"connector_tool,computed"`
	ConnectorScope *RBACRolePermissionsResourceDataSourceModelConnectorScope `tfsdk:"connector_scope" json:"connector_scope,computed"`
	Connector      *RBACRolePermissionsResourceDataSourceModelConnector      `tfsdk:"connector" json:"connector,computed"`
	AllConnectors  *RBACRolePermissionsResourceDataSourceModelAllConnectors  `tfsdk:"all_connectors" json:"all_connectors,computed"`
}

type RBACRolePermissionsResourceDataSourceModelOrganization struct {
	OrganizationID types.String `tfsdk:"organization_id" json:"organization_id,computed"`
}

type RBACRolePermissionsResourceDataSourceModelConnectorTool struct {
	ConnectorID types.String `tfsdk:"connector_id" json:"connector_id,computed"`
	ToolName    types.String `tfsdk:"tool_name" json:"tool_name,computed"`
}

type RBACRolePermissionsResourceDataSourceModelConnectorScope struct {
	ConnectorID types.String `tfsdk:"connector_id" json:"connector_id,computed"`
	Scope       types.String `tfsdk:"scope" json:"scope,computed"`
}

type RBACRolePermissionsResourceDataSourceModelConnector struct {
	ConnectorID types.String `tfsdk:"connector_id" json:"connector_id,computed"`
}

type RBACRolePermissionsResourceDataSourceModelAllConnectors struct {
}

func (u *RBACRolePermissionsResourceDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "organization":
		u.ConnectorTool = nil
		u.ConnectorScope = nil
		u.Connector = nil
		u.AllConnectors = nil
		if u.Organization == nil {
			u.Organization = new(RBACRolePermissionsResourceDataSourceModelOrganization)
		}
		return apijson.Unmarshal(raw, u.Organization)
	case "connector_tool":
		u.Organization = nil
		u.ConnectorScope = nil
		u.Connector = nil
		u.AllConnectors = nil
		if u.ConnectorTool == nil {
			u.ConnectorTool = new(RBACRolePermissionsResourceDataSourceModelConnectorTool)
		}
		return apijson.Unmarshal(raw, u.ConnectorTool)
	case "connector_scope":
		u.Organization = nil
		u.ConnectorTool = nil
		u.Connector = nil
		u.AllConnectors = nil
		if u.ConnectorScope == nil {
			u.ConnectorScope = new(RBACRolePermissionsResourceDataSourceModelConnectorScope)
		}
		return apijson.Unmarshal(raw, u.ConnectorScope)
	case "connector":
		u.Organization = nil
		u.ConnectorTool = nil
		u.ConnectorScope = nil
		u.AllConnectors = nil
		if u.Connector == nil {
			u.Connector = new(RBACRolePermissionsResourceDataSourceModelConnector)
		}
		return apijson.Unmarshal(raw, u.Connector)
	case "all_connectors":
		u.Organization = nil
		u.ConnectorTool = nil
		u.ConnectorScope = nil
		u.Connector = nil
		if u.AllConnectors == nil {
			u.AllConnectors = new(RBACRolePermissionsResourceDataSourceModelAllConnectors)
		}
		return apijson.Unmarshal(raw, u.AllConnectors)
	default:
		u.Organization = nil
		u.ConnectorTool = nil
		u.ConnectorScope = nil
		u.Connector = nil
		u.AllConnectors = nil
	}
	return nil
}

func (u *RBACRolePermissionsResourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Organization != nil:
		return apijson.UnmarshalComputed(raw, u.Organization)
	case u.ConnectorTool != nil:
		return apijson.UnmarshalComputed(raw, u.ConnectorTool)
	case u.ConnectorScope != nil:
		return apijson.UnmarshalComputed(raw, u.ConnectorScope)
	case u.Connector != nil:
		return apijson.UnmarshalComputed(raw, u.Connector)
	case u.AllConnectors != nil:
		return apijson.UnmarshalComputed(raw, u.AllConnectors)
	}
	return u.UnmarshalJSON(raw)
}

func (u RBACRolePermissionsResourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[RBACRolePermissionsResourceDataSourceModel](state)
	switch {
	case u.Organization != nil:
		return apijson.MarshalVariant(u.Organization, prior, "Organization", update, "type", "organization")
	case u.ConnectorTool != nil:
		return apijson.MarshalVariant(u.ConnectorTool, prior, "ConnectorTool", update, "type", "connector_tool")
	case u.ConnectorScope != nil:
		return apijson.MarshalVariant(u.ConnectorScope, prior, "ConnectorScope", update, "type", "connector_scope")
	case u.Connector != nil:
		return apijson.MarshalVariant(u.Connector, prior, "Connector", update, "type", "connector")
	case u.AllConnectors != nil:
		return apijson.MarshalVariant(u.AllConnectors, prior, "AllConnectors", update, "type", "all_connectors")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
