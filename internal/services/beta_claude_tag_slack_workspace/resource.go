// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_workspace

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
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaClaudeTagSlackWorkspaceResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaClaudeTagSlackWorkspaceResource)(nil)
var _ resource.ResourceWithImportState = (*BetaClaudeTagSlackWorkspaceResource)(nil)

func NewResource() resource.Resource {
	return &BetaClaudeTagSlackWorkspaceResource{}
}

type BetaClaudeTagSlackWorkspaceResource struct {
	client *anthropic.Client
}

func (r *BetaClaudeTagSlackWorkspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_tag_slack_workspace"
}

func (r *BetaClaudeTagSlackWorkspaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaClaudeTagSlackWorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaClaudeTagSlackWorkspaceModel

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
	_, err = r.client.Beta.Organization.ClaudeTag.SlackWorkspaces.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagSlackWorkspaceUpdateParams{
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

func (r *BetaClaudeTagSlackWorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaClaudeTagSlackWorkspaceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if type_helpers.EqualIgnoringVolatile(req.Plan.Raw, req.State.Raw, "betas") {
		_, err := r.client.Beta.Organization.ClaudeTag.SlackWorkspaces.Get(
			ctx,
			data.ID.ValueString(),
			anthropic.BetaOrganizationClaudeTagSlackWorkspaceGetParams{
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

	var state *BetaClaudeTagSlackWorkspaceModel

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
	_, err = r.client.Beta.Organization.ClaudeTag.SlackWorkspaces.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagSlackWorkspaceUpdateParams{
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

func (r *BetaClaudeTagSlackWorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaClaudeTagSlackWorkspaceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeTag.SlackWorkspaces.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagSlackWorkspaceGetParams{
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeTagSlackWorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

}

func (r *BetaClaudeTagSlackWorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaClaudeTagSlackWorkspaceModel)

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

	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeTag.SlackWorkspaces.Get(
		ctx,
		path,
		anthropic.BetaOrganizationClaudeTagSlackWorkspaceGetParams{},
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

func (r *BetaClaudeTagSlackWorkspaceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{})
	if req.State.Raw.IsNull() || type_helpers.Replaces(ctx, req, resp, path.Root("id")) {
		resp.Diagnostics.AddWarning(
			"Resource Creation Considerations",
			"A Slack workspace can already store settings, for example from claude.ai. The first apply clears the stored `enabled`, `instructions`, `model`, `environment_id` and `guest_policy` that `settings` leaves out, and the plan does not list them. A cleared setting is inherited, and its old value cannot be restored. Clearing `enabled` can turn Claude on in a workspace where it was off, or off in a workspace where it was on, so set `enabled` to the value you want. A workspace connected in claude.ai stores `enabled = false` until Claude Tag is launched there. Clearing it can turn Claude on before that setup has saved a monthly spend limit for Claude Tag, so check the limit in claude.ai, in Settings under Usage. Clearing a `guest_policy` of `restrict` can let Claude answer in the workspace's channels while a Slack guest is in them. To see what is stored first, import the workspace and run a plan. To keep a setting, add it to `settings`. The API can refuse to clear `guest_policy`, and refuses to clear an `environment_id` that names a restricted runner pool. The apply then fails and changes nothing, so add the stored value to `settings`.",
		)
	}
	if req.State.Raw.IsNull() {
		resp.Diagnostics.AddWarning(
			"Resource Destruction Considerations",
			"Destroying this resource removes it from the Terraform state but does not change it in the API. To clear the workspace's settings, apply `settings = {}` before you remove the resource.",
		)
	}
	if req.Plan.Raw.IsNull() {
		resp.Diagnostics.AddWarning(
			"Resource Destruction Considerations",
			"Destroying this resource removes it from the Terraform state but does not change it in the API. To clear the workspace's settings, apply `settings = {}` before you remove the resource.",
		)
	}
	if type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	type_helpers.ReplanVolatile(ctx, req, resp, "updated_at", "sources")
}
