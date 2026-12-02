// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_service_account

import (
	"context"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

var _ resource.ResourceWithConfigure = (*WorkspaceServiceAccountResource)(nil)
var _ resource.ResourceWithModifyPlan = (*WorkspaceServiceAccountResource)(nil)
var _ resource.ResourceWithImportState = (*WorkspaceServiceAccountResource)(nil)

func NewResource() resource.Resource {
	return &WorkspaceServiceAccountResource{}
}

type WorkspaceServiceAccountResource struct {
	client *anthropic.Client
}

func (r *WorkspaceServiceAccountResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace_service_account"
}

func (r *WorkspaceServiceAccountResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *WorkspaceServiceAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *WorkspaceServiceAccountModel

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
	_, err = r.client.Organization.Workspaces.ServiceAccounts.Add(
		ctx,
		data.WorkspaceID.ValueString(),
		anthropic.OrganizationWorkspaceServiceAccountAddParams{},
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
	data.ID = data.ServiceAccountID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceServiceAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *WorkspaceServiceAccountModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *WorkspaceServiceAccountModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Organization.Workspaces.ServiceAccounts.Update(
		ctx,
		data.ServiceAccountID.ValueString(),
		anthropic.OrganizationWorkspaceServiceAccountUpdateParams{
			WorkspaceID: data.WorkspaceID.ValueString(),
		},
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
	data.ID = data.ServiceAccountID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceServiceAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *WorkspaceServiceAccountModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Organization.Workspaces.ServiceAccounts.Get(
		ctx,
		data.ServiceAccountID.ValueString(),
		anthropic.OrganizationWorkspaceServiceAccountGetParams{
			WorkspaceID: data.WorkspaceID.ValueString(),
		},
		option.WithResponseInto(&res),
		option.WithResponseBodyInto(&bytes),
	)
	if res != nil && res.StatusCode == 404 {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if res != nil && res.StatusCode == 400 && r.parentArchived(ctx, data) {
		resp.Diagnostics.AddWarning(
			"Workspace archived",
			"The workspace that this resource belongs to was archived, so the resource will be removed from state.",
		)
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	data.ID = data.ServiceAccountID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceServiceAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *WorkspaceServiceAccountModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	_, err := r.client.Organization.Workspaces.ServiceAccounts.Remove(
		ctx,
		data.ServiceAccountID.ValueString(),
		anthropic.OrganizationWorkspaceServiceAccountRemoveParams{
			WorkspaceID: data.WorkspaceID.ValueString(),
		},
		option.WithResponseBodyInto(&res),
	)
	if res != nil && res.StatusCode == 404 {
		err = nil // already deleted out of band: destroy is idempotent
	}
	if res != nil && res.StatusCode == 400 && r.parentArchived(ctx, data) {
		err = nil // the API refuses this delete once the workspace is archived
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	data.ID = data.ServiceAccountID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceServiceAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(WorkspaceServiceAccountModel)

	path_workspace_id := ""
	path_service_account_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<workspace_id>/<service_account_id>",
		&path_workspace_id,
		&path_service_account_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.WorkspaceID = types.StringValue(path_workspace_id)
	data.ServiceAccountID = types.StringValue(path_service_account_id)

	var bytes []byte
	_, err := r.client.Organization.Workspaces.ServiceAccounts.Get(
		ctx,
		path_service_account_id,
		anthropic.OrganizationWorkspaceServiceAccountGetParams{
			WorkspaceID: path_workspace_id,
		},
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	data.ID = data.ServiceAccountID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceServiceAccountResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	type_helpers.ReplanVolatile(ctx, req, resp, "implicit")
}

func (r *WorkspaceServiceAccountResource) parentArchived(ctx context.Context, data *WorkspaceServiceAccountModel) bool {
	var bytes []byte
	_, err := r.client.Organization.Workspaces.Get(
		ctx,
		data.WorkspaceID.ValueString(),
		option.WithResponseBodyInto(&bytes),
	)
	return err == nil && gjson.GetBytes(bytes, "archived_at").Type != gjson.Null
}
