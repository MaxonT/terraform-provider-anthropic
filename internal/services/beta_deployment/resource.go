// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_deployment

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

var _ resource.ResourceWithConfigure = (*BetaDeploymentResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaDeploymentResource)(nil)
var _ resource.ResourceWithImportState = (*BetaDeploymentResource)(nil)

func NewResource() resource.Resource {
	return &BetaDeploymentResource{}
}

type BetaDeploymentResource struct {
	client *anthropic.Client
}

func (r *BetaDeploymentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_deployment"
}

func (r *BetaDeploymentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaDeploymentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaDeploymentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var config *BetaDeploymentModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	apijson.ApplyWriteOnly(data, config, nil)

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Beta.Deployments.New(
		ctx,
		anthropic.BetaDeploymentNewParams{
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

func (r *BetaDeploymentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaDeploymentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if type_helpers.EqualIgnoringVolatile(req.Plan.Raw, req.State.Raw, "betas") {
		_, err := r.client.Beta.Deployments.Get(
			ctx,
			data.ID.ValueString(),
			anthropic.BetaDeploymentGetParams{
				Betas: customfield.Strings(data.Betas),
			},
		)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	var state *BetaDeploymentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var config *BetaDeploymentModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	apijson.ApplyWriteOnly(data, config, state)

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Beta.Deployments.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaDeploymentUpdateParams{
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaDeploymentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaDeploymentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Deployments.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaDeploymentGetParams{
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaDeploymentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaDeploymentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Deployments.Archive(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaDeploymentArchiveParams{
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

func (r *BetaDeploymentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaDeploymentModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<deployment_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)

	var bytes []byte
	_, err := r.client.Beta.Deployments.Get(
		ctx,
		path,
		anthropic.BetaDeploymentGetParams{},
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

func (r *BetaDeploymentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Identity: []string{"agent.agent.id", "initial_events.user_message.content.text.text", "initial_events.user_message.content.image.source.base64.data", "initial_events.user_message.content.image.source.base64.media_type", "initial_events.user_message.content.image.source.url.url", "initial_events.user_message.content.image.source.file.file_id", "initial_events.user_message.content.document.source.base64.data", "initial_events.user_message.content.document.source.base64.media_type", "initial_events.user_message.content.document.source.text.data", "initial_events.user_message.content.document.source.url.url", "initial_events.user_message.content.document.source.file.file_id", "initial_events.user_define_outcome.description", "initial_events.user_define_outcome.rubric.file.file_id", "initial_events.user_define_outcome.rubric.text.content", "initial_events.system_message.content.text.text", "budget.limit.max_list_cost.amount", "budget.limit.max_list_cost.currency", "resources.github_repository.url", "resources.github_repository.checkout.branch.name", "resources.github_repository.checkout.commit.sha", "resources.file.file_id", "resources.memory_store.memory_store_id", "schedule.cron.expression", "schedule.cron.timezone"}})
	if type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Volatile: []string{"schedule.cron.last_run_at", "schedule.cron.upcoming_runs_at"}, Identity: []string{"agent.agent.id", "initial_events.user_message.content.text.text", "initial_events.user_message.content.image.source.base64.data", "initial_events.user_message.content.image.source.base64.media_type", "initial_events.user_message.content.image.source.url.url", "initial_events.user_message.content.image.source.file.file_id", "initial_events.user_message.content.document.source.base64.data", "initial_events.user_message.content.document.source.base64.media_type", "initial_events.user_message.content.document.source.text.data", "initial_events.user_message.content.document.source.url.url", "initial_events.user_message.content.document.source.file.file_id", "initial_events.user_define_outcome.description", "initial_events.user_define_outcome.rubric.file.file_id", "initial_events.user_define_outcome.rubric.text.content", "initial_events.system_message.content.text.text", "budget.limit.max_list_cost.amount", "budget.limit.max_list_cost.currency", "resources.github_repository.url", "resources.github_repository.checkout.branch.name", "resources.github_repository.checkout.commit.sha", "resources.file.file_id", "resources.memory_store.memory_store_id", "schedule.cron.expression", "schedule.cron.timezone"}})
	type_helpers.ReplanVolatile(ctx, req, resp, "status", "updated_at", "paused_reason")
}
