// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_group_member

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

var _ resource.ResourceWithConfigure = (*BetaRBACGroupMemberResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaRBACGroupMemberResource)(nil)
var _ resource.ResourceWithImportState = (*BetaRBACGroupMemberResource)(nil)

func NewResource() resource.Resource {
	return &BetaRBACGroupMemberResource{}
}

type BetaRBACGroupMemberResource struct {
	client *anthropic.Client
}

func (r *BetaRBACGroupMemberResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_rbac_group_member"
}

func (r *BetaRBACGroupMemberResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaRBACGroupMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaRBACGroupMemberModel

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
	_, err = r.client.Beta.Organization.RBACGroups.Members.Add(
		ctx,
		data.RBACGroupID.ValueString(),
		anthropic.BetaOrganizationRBACGroupMemberAddParams{},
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
	data.ID = data.UserID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaRBACGroupMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Update is not supported for this resource
}

func (r *BetaRBACGroupMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaRBACGroupMemberModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	page, err := r.client.Beta.Organization.RBACGroups.Members.List(
		ctx,
		data.RBACGroupID.ValueString(),
		anthropic.BetaOrganizationRBACGroupMemberListParams{
			Limit: anthropic.Int(1000),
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
			if item.Get("user_id").String() != data.UserID.ValueString() {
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
	data.ID = data.UserID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaRBACGroupMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaRBACGroupMemberModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Organization.RBACGroups.Members.Remove(
		ctx,
		data.UserID.ValueString(),
		anthropic.BetaOrganizationRBACGroupMemberRemoveParams{
			RBACGroupID: data.RBACGroupID.ValueString(),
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
	data.ID = data.UserID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaRBACGroupMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	pathRBACGroupID := ""
	pathUserID := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<rbac_group_id>/<user_id>",
		&pathRBACGroupID,
		&pathUserID,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("rbac_group_id"), pathRBACGroupID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), pathUserID)...)
}

func (r *BetaRBACGroupMemberResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}
