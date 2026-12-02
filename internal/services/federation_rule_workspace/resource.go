// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule_workspace

import (
	"context"
	"errors"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/tidwall/gjson"
)

var _ resource.ResourceWithConfigure = (*FederationRuleWorkspaceResource)(nil)
var _ resource.ResourceWithModifyPlan = (*FederationRuleWorkspaceResource)(nil)
var _ resource.ResourceWithImportState = (*FederationRuleWorkspaceResource)(nil)

func NewResource() resource.Resource {
	return &FederationRuleWorkspaceResource{}
}

type FederationRuleWorkspaceResource struct {
	client *anthropic.Client
}

func (r *FederationRuleWorkspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_federation_rule_workspace"
}

func (r *FederationRuleWorkspaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *FederationRuleWorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *FederationRuleWorkspaceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Organization.Federation.Rules.Workspaces.Add(
		ctx,
		data.FederationRuleID.ValueString(),
		anthropic.OrganizationFederationRuleWorkspaceAddParams{},
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
		return
	}
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	data.ID = data.WorkspaceID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FederationRuleWorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Update is not supported for this resource
}

func (r *FederationRuleWorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *FederationRuleWorkspaceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	page, err := r.client.Organization.Federation.Rules.Workspaces.List(
		ctx,
		data.FederationRuleID.ValueString(),
		anthropic.OrganizationFederationRuleWorkspaceListParams{
			Limit: anthropic.Int(100),
		},
	)
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}

	// The list is this resource's only way back from the API: find its row.
	found := false
	for page != nil {
		for _, item := range gjson.GetBytes([]byte(page.RawJSON()), "data").Array() {
			if item.Get("workspace_id").String() != data.WorkspaceID.ValueString() {
				continue
			}
			if err := apijson.Unmarshal([]byte(item.Raw), &data); err != nil {
				resp.Diagnostics.AddError("failed to deserialize http request", logging.ErrorDetail(err, nil))
				return
			}
			found = true
			break
		}
		if found {
			break
		}
		page, err = page.GetNextPage()
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}
	}
	if !found {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	data.ID = data.WorkspaceID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FederationRuleWorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *FederationRuleWorkspaceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	_, err := r.client.Organization.Federation.Rules.Workspaces.Remove(
		ctx,
		data.WorkspaceID.ValueString(),
		anthropic.OrganizationFederationRuleWorkspaceRemoveParams{
			FederationRuleID: data.FederationRuleID.ValueString(),
		},
		option.WithResponseBodyInto(&res),
	)
	if res != nil && res.StatusCode == 404 {
		err = nil // already deleted out of band: destroy is idempotent
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	data.ID = data.WorkspaceID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FederationRuleWorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	pathFederationRuleID := ""
	pathWorkspaceID := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<federation_rule_id>/<workspace_id>",
		&pathFederationRuleID,
		&pathWorkspaceID,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("federation_rule_id"), pathFederationRuleID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), pathWorkspaceID)...)
}

func (r *FederationRuleWorkspaceResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}
