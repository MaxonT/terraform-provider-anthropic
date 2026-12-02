// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_channel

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
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaClaudeTagSlackChannelResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaClaudeTagSlackChannelResource)(nil)
var _ resource.ResourceWithImportState = (*BetaClaudeTagSlackChannelResource)(nil)

var protection = deletionprotection.Kind{
	Noun: "Claude Tag Slack channel",
	Verb: "delete",
	Loss: "Deleting it removes the channel from Claude Tag, with everything Claude Tag holds for it: its settings and Bundle Targets, its sessions and their transcripts, running sessions included, its memory, its routines and its artifacts. None of it can be restored. The channel in Slack and its messages are not changed. The API also refuses to remove a channel while Claude is on in it, except in an organization whose compliance configuration does not let it turn Claude off.",
}

func NewResource() resource.Resource {
	return &BetaClaudeTagSlackChannelResource{}
}

type BetaClaudeTagSlackChannelResource struct {
	client *anthropic.Client
}

func (r *BetaClaudeTagSlackChannelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_tag_slack_channel"
}

func (r *BetaClaudeTagSlackChannelResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaClaudeTagSlackChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaClaudeTagSlackChannelModel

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
	_, err = r.client.Beta.Organization.ClaudeTag.SlackChannels.New(
		ctx,
		anthropic.BetaOrganizationClaudeTagSlackChannelNewParams{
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

func (r *BetaClaudeTagSlackChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaClaudeTagSlackChannelModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw, "betas") {
		if !deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw) {
			_, err := r.client.Beta.Organization.ClaudeTag.SlackChannels.Get(
				ctx,
				data.ID.ValueString(),
				anthropic.BetaOrganizationClaudeTagSlackChannelGetParams{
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
		return
	}

	var state *BetaClaudeTagSlackChannelModel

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
	_, err = r.client.Beta.Organization.ClaudeTag.SlackChannels.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagSlackChannelUpdateParams{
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

func (r *BetaClaudeTagSlackChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaClaudeTagSlackChannelModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeTag.SlackChannels.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagSlackChannelGetParams{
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
	// State from before the attribute existed holds null: record the default.
	data.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(data.DeletionProtection))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeTagSlackChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaClaudeTagSlackChannelModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.IsProtected(data.DeletionProtection) {
		resp.Diagnostics.AddError(protection.Summary(), protection.DeleteRefused())
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Organization.ClaudeTag.SlackChannels.Delete(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagSlackChannelDeleteParams{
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

func (r *BetaClaudeTagSlackChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaClaudeTagSlackChannelModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)
	data.DeletionProtection = types.BoolValue(deletionprotection.Default)

	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeTag.SlackChannels.Get(
		ctx,
		path,
		anthropic.BetaOrganizationClaudeTagSlackChannelGetParams{},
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

func (r *BetaClaudeTagSlackChannelResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	protection.CheckPlan(ctx, req, resp, path.Root("slack"))
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Identity: []string{"slack.channel_id", "slack.workspace_id"}})
	if req.State.Raw.IsNull() || type_helpers.Replaces(ctx, req, resp, path.Root("slack")) {
		resp.Diagnostics.AddWarning(
			"Resource Creation Considerations",
			"If the channel is already set up, this resource takes it over. The first apply clears the stored `enabled`, `instructions`, `model`, `environment_id` and `guest_policy` that `settings` leaves out, and the plan does not list them. A cleared setting is inherited, and its old value cannot be restored. Clearing `enabled` can turn Claude on in a channel where it was off, or off in a channel where it was on, so set `enabled` to the value you want. Clearing a `guest_policy` of `restrict` can let Claude answer in the channel while a Slack guest is in it. `reply_mode` keeps its current value when `settings` leaves it out. To see what is stored first, import the channel and run a plan. To keep a setting, add it to `settings`. The API can refuse to clear `guest_policy`, and refuses to clear an `environment_id` that names a restricted runner pool. The apply then fails and changes nothing, so add the stored value to `settings`. Destroying the resource removes the channel from Claude Tag, with the sessions and memory it had before. Before you destroy or replace it, apply `deletion_protection = false`, and `enabled = false` too if Claude is on in the channel.",
		)
	}
	if deletionprotection.NothingElseChanged(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	type_helpers.ReplanVolatile(ctx, req, resp, "updated_at", "sources")
}
