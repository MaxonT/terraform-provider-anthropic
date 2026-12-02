// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule

import (
	"context"
	"net/http"
	"slices"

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
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*FederationRuleResource)(nil)
var _ resource.ResourceWithModifyPlan = (*FederationRuleResource)(nil)
var _ resource.ResourceWithImportState = (*FederationRuleResource)(nil)

var protection = deletionprotection.Kind{
	Noun: "federation rule",
	Verb: "archive",
	Loss: "Archiving a federation rule cannot be undone, and token exchange through it stops immediately. A new rule has a new id, so whatever authenticates with this rule has to be pointed at the new id.",
}

func NewResource() resource.Resource {
	return &FederationRuleResource{}
}

type FederationRuleResource struct {
	client *anthropic.Client
}

func (r *FederationRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_federation_rule"
}

func (r *FederationRuleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *FederationRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *FederationRuleModel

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
	_, err = r.client.Organization.Federation.Rules.New(
		ctx,
		anthropic.OrganizationFederationRuleNewParams{},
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

func (r *FederationRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *FederationRuleModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw) {
		// Nothing goes to the API here, and state may not hold an unknown value.
		data.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(data.DeletionProtection))
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	var state *FederationRuleModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	moved := r.moveWorkspace(ctx, data, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if moved {
		// Recorded now, so that if the update fails, changing workspace_id again disables this workspace.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), data.WorkspaceID)...)
		left := slices.DeleteFunc(customfield.Strings(state.WorkspaceIDs), func(id string) bool { return id == state.WorkspaceID.ValueString() })
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_ids"), append(left, data.WorkspaceID.ValueString()))...)
	}

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Organization.Federation.Rules.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.OrganizationFederationRuleUpdateParams{},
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

// moveWorkspace brings the rule to the planned workspace_id when the update
// itself cannot. The planned workspace is enabled, and the one the configuration
// named before is disabled, as the API does for a rule with a single workspace.
// The rule's other workspaces are left alone. moved reports a finished move to a
// workspace the rule was not already enabled in. One it was enabled in may belong
// to an anthropic_federation_rule_workspace, so going back must not disable it.
func (r *FederationRuleResource) moveWorkspace(ctx context.Context, plan, state *FederationRuleModel, diags *diag.Diagnostics) (moved bool) {
	if plan.WorkspaceID.IsNull() || plan.sendsWorkspaceID(*state) {
		return false
	}
	enabled := customfield.Strings(state.WorkspaceIDs)
	planned, prior := plan.WorkspaceID.ValueString(), state.WorkspaceID.ValueString()
	workspaces := &r.client.Organization.Federation.Rules.Workspaces
	// The rule may have changed since the list was read, and enabling a workspace
	// twice is harmless, so a move never counts on the list to skip this.
	if prior != planned || !slices.Contains(enabled, planned) {
		params := anthropic.OrganizationFederationRuleWorkspaceAddParams{WorkspaceID: planned}
		if _, err := workspaces.Add(ctx, plan.ID.ValueString(), params); err != nil {
			diags.Append(apierror.Explain(err, nil)...)
			return false
		}
	}
	if prior != planned && slices.Contains(enabled, prior) {
		params := anthropic.OrganizationFederationRuleWorkspaceRemoveParams{FederationRuleID: plan.ID.ValueString()}
		if _, err := workspaces.Remove(ctx, prior, params); err != nil {
			diags.Append(apierror.Explain(err, nil)...)
			// State holds one workspace_id, so no plan can show the other.
			diags.AddWarning("The rule may be enabled in both workspaces", "Apply again to finish the move, even if you want to go back. Changing workspace_id back now leaves the rule enabled in the new workspace, and plans won't show it.")
			return false
		}
	}
	return !slices.Contains(enabled, planned)
}

func (r *FederationRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *FederationRuleModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Organization.Federation.Rules.Get(
		ctx,
		data.ID.ValueString(),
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
	data.WorkspaceID = refreshedWorkspaceID(data.WorkspaceID, customfield.Strings(data.WorkspaceIDs))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FederationRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *FederationRuleModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.IsProtected(data.DeletionProtection) {
		resp.Diagnostics.AddError(protection.Summary(), protection.DeleteRefused())
		return
	}

	res := new(http.Response)
	_, err := r.client.Organization.Federation.Rules.Archive(
		ctx,
		data.ID.ValueString(),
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

func (r *FederationRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(FederationRuleModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<federation_rule_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)
	data.DeletionProtection = types.BoolValue(deletionprotection.Default)

	var bytes []byte
	_, err := r.client.Organization.Federation.Rules.Get(
		ctx,
		path,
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

func (r *FederationRuleResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	protection.CheckPlan(ctx, req, resp, path.Root("issuer_id"))
	// Keep every prior nested value for now: a change to deletion_protection alone sends nothing to the API, so the server rewrites nothing.
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Identity: []string{"target.service_account.service_account_id"}})
	if deletionprotection.NothingElseChanged(resp.Plan.Raw, req.State.Raw) {
		return
	}
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Volatile: []string{"target.service_account.service_account_name"}, Identity: []string{"target.service_account.service_account_id"}})
	type_helpers.ReplanVolatile(ctx, req, resp, "issuer_name", "updated_at", "updated_by_actor_id", "workspace_ids")
}
