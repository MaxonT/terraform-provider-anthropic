// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_memory

import (
	"context"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaBedrockMemoryResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaBedrockMemoryResource)(nil)
var _ resource.ResourceWithImportState = (*BetaBedrockMemoryResource)(nil)

func NewResource() resource.Resource {
	return &BetaBedrockMemoryResource{}
}

type BetaBedrockMemoryResource struct {
	client *anthropic.Client
}

func (r *BetaBedrockMemoryResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_bedrock_memory"
}

func (r *BetaBedrockMemoryResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaBedrockMemoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaBedrockMemoryModel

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
	_, err = r.client.Beta.Bedrock.MemoryStores.Memories.New(
		ctx,
		data.MemoryStoreID.ValueString(),
		anthropic.BetaBedrockMemoryStoreMemoryNewParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, err, dataBytes)...)
		return
	}
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, err, dataBytes)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)

	if data.ID.IsNull() {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, apierror.ErrNoID, nil)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaBedrockMemoryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaBedrockMemoryModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if type_helpers.EqualIgnoringVolatile(req.Plan.Raw, req.State.Raw, "betas") {
		_, err := r.client.Beta.Bedrock.MemoryStores.Memories.Get(
			ctx,
			data.ID.ValueString(),
			anthropic.BetaBedrockMemoryStoreMemoryGetParams{
				MemoryStoreID: data.MemoryStoreID.ValueString(),
				Betas:         customfield.Strings(data.Betas),
			},
		)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	var state *BetaBedrockMemoryModel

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
	_, err = r.client.Beta.Bedrock.MemoryStores.Memories.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaBedrockMemoryStoreMemoryUpdateParams{
			MemoryStoreID: data.MemoryStoreID.ValueString(),
			Betas:         customfield.Strings(data.Betas),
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaBedrockMemoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaBedrockMemoryModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Bedrock.MemoryStores.Memories.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaBedrockMemoryStoreMemoryGetParams{
			MemoryStoreID: data.MemoryStoreID.ValueString(),
			Betas:         customfield.Strings(data.Betas),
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaBedrockMemoryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaBedrockMemoryModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Bedrock.MemoryStores.Memories.Delete(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaBedrockMemoryStoreMemoryDeleteParams{
			MemoryStoreID: data.MemoryStoreID.ValueString(),
			Betas:         customfield.Strings(data.Betas),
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

func (r *BetaBedrockMemoryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaBedrockMemoryModel)

	path_memory_store_id := ""
	path_memory_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<memory_store_id>/<memory_id>",
		&path_memory_store_id,
		&path_memory_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.MemoryStoreID = types.StringValue(path_memory_store_id)
	data.ID = types.StringValue(path_memory_id)

	var bytes []byte
	_, err := r.client.Beta.Bedrock.MemoryStores.Memories.Get(
		ctx,
		path_memory_id,
		anthropic.BetaBedrockMemoryStoreMemoryGetParams{
			MemoryStoreID: path_memory_store_id,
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaBedrockMemoryResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	type_helpers.ReplanVolatile(ctx, req, resp, "content_sha256", "content_size_bytes", "memory_version_id", "updated_at")
}
