// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel

import (
	"context"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/deletionprotection"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaTunnelResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaTunnelResource)(nil)
var _ resource.ResourceWithImportState = (*BetaTunnelResource)(nil)

var protection = deletionprotection.Kind{
	Noun: "tunnel",
	Verb: "archive",
	Loss: "Archiving a tunnel cannot be undone. Its certificates are archived, its token stops working, and its domain is never assigned again, so MCP server URLs under that domain stop working.",
}

func NewResource() resource.Resource {
	return &BetaTunnelResource{}
}

type BetaTunnelResource struct {
	client *anthropic.Client
}

func (r *BetaTunnelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_tunnel"
}

func (r *BetaTunnelResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaTunnelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaTunnelModel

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
	_, err = r.client.Beta.Tunnels.New(
		ctx,
		anthropic.BetaTunnelNewParams{
			Betas: customfield.Strings(data.Betas),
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

	if data.ID.IsNull() {
		resp.Diagnostics.Append(apierror.Explain(apierror.ErrNoID, nil)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaTunnelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaTunnelModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if !deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw) {
		_, err := r.client.Beta.Tunnels.Get(
			ctx,
			data.ID.ValueString(),
			anthropic.BetaTunnelGetParams{
				Betas: customfield.Strings(data.Betas),
			},
		)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}
	}
	// Nothing is written to the API here, and state may not hold an unknown value.
	data.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(data.DeletionProtection))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaTunnelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaTunnelModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Tunnels.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaTunnelGetParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithResponseInto(&res),
		option.WithResponseBodyInto(&bytes),
	)
	if res != nil && res.StatusCode == 404 {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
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
	if !data.ArchivedAt.IsNull() && !data.ArchivedAt.IsUnknown() {
		resp.Diagnostics.AddWarning("Resource archived", "The resource was archived outside Terraform and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	// State from before the attribute existed holds null: record the default.
	data.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(data.DeletionProtection))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaTunnelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaTunnelModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.IsProtected(data.DeletionProtection) {
		resp.Diagnostics.AddError(protection.Summary(), protection.DeleteRefused())
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Tunnels.Archive(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaTunnelArchiveParams{
			Betas: customfield.Strings(data.Betas),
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaTunnelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaTunnelModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<tunnel_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)
	data.DeletionProtection = types.BoolValue(deletionprotection.Default)

	var bytes []byte
	_, err := r.client.Beta.Tunnels.Get(
		ctx,
		path,
		anthropic.BetaTunnelGetParams{},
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaTunnelResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	protection.CheckPlan(ctx, req, resp, path.Root("display_name"))
}
