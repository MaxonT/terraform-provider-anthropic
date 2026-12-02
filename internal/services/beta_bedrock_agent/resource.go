// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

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
	"github.com/anthropics/terraform-provider-anthropic/internal/mcpwiring"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaBedrockAgentResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaBedrockAgentResource)(nil)
var _ resource.ResourceWithImportState = (*BetaBedrockAgentResource)(nil)

var protection = deletionprotection.Kind{
	Noun: "agent",
	Verb: "archive",
	Loss: "Archiving an agent cannot be undone. A new agent has a new id. New sessions of this agent, or of an agent that lists this one as a subagent, are refused.",
}

func NewResource() resource.Resource {
	return &BetaBedrockAgentResource{}
}

type BetaBedrockAgentResource struct {
	client *anthropic.Client
}

func (r *BetaBedrockAgentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_bedrock_agent"
}

func (r *BetaBedrockAgentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaBedrockAgentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaBedrockAgentModel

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
	_, err = r.client.Beta.Bedrock.Agents.New(
		ctx,
		anthropic.BetaBedrockAgentNewParams{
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

func (r *BetaBedrockAgentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaBedrockAgentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw, "betas") {
		if !deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw) {
			_, err := r.client.Beta.Bedrock.Agents.Get(
				ctx,
				data.ID.ValueString(),
				anthropic.BetaBedrockAgentGetParams{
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

	var state *BetaBedrockAgentModel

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
	_, err = r.client.Beta.Bedrock.Agents.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaBedrockAgentUpdateParams{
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

func (r *BetaBedrockAgentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaBedrockAgentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Bedrock.Agents.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaBedrockAgentGetParams{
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

func (r *BetaBedrockAgentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaBedrockAgentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.IsProtected(data.DeletionProtection) {
		resp.Diagnostics.AddError(protection.Summary(), protection.DeleteRefused())
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Bedrock.Agents.Archive(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaBedrockAgentArchiveParams{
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

func (r *BetaBedrockAgentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaBedrockAgentModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<agent_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)
	data.DeletionProtection = types.BoolValue(deletionprotection.Default)

	var bytes []byte
	_, err := r.client.Beta.Bedrock.Agents.Get(
		ctx,
		path,
		anthropic.BetaBedrockAgentGetParams{},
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

func (r *BetaBedrockAgentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	protection.CheckPlan(ctx, req, resp, path.Root("execution_identity"))
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Identity: []string{"execution_identity.aws_role.role_arn", "model.id", "mcp_servers.aws_agentcore_gateway.gateway_arn", "mcp_servers.aws_agentcore_gateway.name", "multiagent.coordinator.agents.agent.id", "skills.sandbox_path.path", "skills.s3_mount.mount_path", "skills.s3_mount.region", "skills.s3_mount.s3_uri", "tools.agent_toolset_20260401.configs.web_fetch.url_sources.client_tool_results.only.tools.name", "tools.agent_toolset_20260401.configs.web_fetch.url_sources.client_tool_results.except.tools.name", "tools.agent_toolset_20260401.configs.web_fetch.url_sources.server_tool_results.only.tools.name", "tools.agent_toolset_20260401.configs.web_fetch.url_sources.server_tool_results.except.tools.name", "tools.mcp_toolset.mcp_server_name", "tools.mcp_toolset.configs.name", "tools.custom.description", "tools.custom.name", "tools.memory_toolset_20261030.configs.name"}})
	if deletionprotection.NothingElseChanged(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	type_helpers.ReplanVolatile(ctx, req, resp, "updated_at", "version")
	// The planned values are what the apply sends, so `ignore_changes` on
	// `mcp_servers` or `tools` is honoured. A plan to destroy holds no agent,
	// so there is nothing in it to check.
	resp.Diagnostics.Append(mcpwiring.Check(resp.Plan.Raw)...)
}
