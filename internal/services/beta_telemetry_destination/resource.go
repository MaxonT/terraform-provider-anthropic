// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaTelemetryDestinationResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaTelemetryDestinationResource)(nil)
var _ resource.ResourceWithImportState = (*BetaTelemetryDestinationResource)(nil)

func NewResource() resource.Resource {
	return &BetaTelemetryDestinationResource{}
}

type BetaTelemetryDestinationResource struct {
	client *anthropic.Client
}

func (r *BetaTelemetryDestinationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_telemetry_destination"
}

func (r *BetaTelemetryDestinationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaTelemetryDestinationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaTelemetryDestinationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var config *BetaTelemetryDestinationModel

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
	_, err = r.client.Beta.Organization.TelemetryDestinations.New(
		ctx,
		anthropic.BetaOrganizationTelemetryDestinationNewParams{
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

func (r *BetaTelemetryDestinationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaTelemetryDestinationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if type_helpers.EqualIgnoringVolatile(req.Plan.Raw, req.State.Raw, "betas") {
		_, err := r.client.Beta.Organization.TelemetryDestinations.Get(
			ctx,
			data.ID.ValueString(),
			anthropic.BetaOrganizationTelemetryDestinationGetParams{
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

	var state *BetaTelemetryDestinationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var config *BetaTelemetryDestinationModel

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
	dataBytes, err = withWorkspaces(dataBytes, data.Workspaces, state.Workspaces)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Beta.Organization.TelemetryDestinations.Update(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationTelemetryDestinationUpdateParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
		return
	}
	planned := *data
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)

	// These can change on their own between plan and apply: a delivery lands,
	// or someone enables the destination. Terraform fails an apply whose result
	// differs from a known planned value, so the planned value is stored and
	// the next refresh picks up the current one.
	if !planned.HeaderNames.IsUnknown() {
		data.HeaderNames = planned.HeaderNames
	}
	if !planned.DeliveryHealth.IsUnknown() {
		data.DeliveryHealth = planned.DeliveryHealth
	}
	if !planned.State.IsUnknown() {
		data.State = planned.State
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaTelemetryDestinationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaTelemetryDestinationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Organization.TelemetryDestinations.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationTelemetryDestinationGetParams{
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
	resp.Diagnostics.Append(r.readWorkspaceIDs(ctx, data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	apijson.ResolveUnknowns(ctx, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// readWorkspaceIDs fills workspace_ids from the destination's list, because the
// API returns only the type of workspaces with a destination. Terraform also
// reads after an import, which is how an imported destination gets its list.
// It changes workspace_ids only once it has the whole list.
func (r *BetaTelemetryDestinationResource) readWorkspaceIDs(ctx context.Context, data *BetaTelemetryDestinationModel) diag.Diagnostics {
	_, list := data.Workspaces.scope()
	if list == nil {
		return nil
	}

	pager := r.client.Beta.Organization.TelemetryDestinations.Workspaces.ListAutoPaging(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationTelemetryDestinationWorkspaceListParams{
			Limit: anthropic.Int(1000),
			Betas: customfield.Strings(data.Betas),
		},
	)
	ids := []attr.Value{}
	for pager.Next() {
		ids = append(ids, types.StringValue(pager.Current().WorkspaceID))
	}
	if err := pager.Err(); err != nil {
		return explainList(err)
	}

	// workspace_ids is optional: an empty list must not read as a change from
	// a configuration that leaves it out.
	if len(ids) == 0 && list.IsNull() {
		return nil
	}
	read, diags := customfield.NewSet[types.String](ctx, ids)
	*list = read
	return diags
}

func (r *BetaTelemetryDestinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaTelemetryDestinationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Organization.TelemetryDestinations.Delete(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationTelemetryDestinationDeleteParams{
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

func (r *BetaTelemetryDestinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaTelemetryDestinationModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<destination_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)

	var bytes []byte
	_, err := r.client.Beta.Organization.TelemetryDestinations.Get(
		ctx,
		path,
		anthropic.BetaOrganizationTelemetryDestinationGetParams{},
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

func (r *BetaTelemetryDestinationResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{})
	if type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	// An update leaves state and delivery_health as they are, and changes
	// header_names only when it sends headers_wo or moves to another host.
	rewritten := []string{"updated_at"}
	if moves, ok := movesHost(ctx, req); !ok || moves {
		rewritten = append(rewritten, "header_names")
	}
	type_helpers.ReplanVolatile(ctx, req, resp, rewritten...)
	warnHeadersRemoved(ctx, req, resp)
}

// movesHost reports whether an update that does not send headers_wo moves
// endpoint_url to another host. ok is false when the update sends headers_wo,
// or when either host cannot be worked out from the plan.
func movesHost(ctx context.Context, req resource.ModifyPlanRequest) (moves, ok bool) {
	var plannedURL, priorURL types.String
	var plannedVersion, priorVersion types.Int64
	var diags diag.Diagnostics
	diags.Append(req.Plan.GetAttribute(ctx, path.Root("endpoint_url"), &plannedURL)...)
	diags.Append(req.State.GetAttribute(ctx, path.Root("endpoint_url"), &priorURL)...)
	diags.Append(req.Plan.GetAttribute(ctx, path.Root("headers_wo_version"), &plannedVersion)...)
	diags.Append(req.State.GetAttribute(ctx, path.Root("headers_wo_version"), &priorVersion)...)
	if diags.HasError() || plannedURL.IsUnknown() || !plannedVersion.Equal(priorVersion) {
		return false, false
	}
	planned, plannedOK := hostKey(plannedURL.ValueString())
	prior, priorOK := hostKey(priorURL.ValueString())
	return planned != prior, plannedOK && priorOK
}

// warnHeadersRemoved warns about an in-place update that moves endpoint_url to
// another host without sending headers_wo. The API drops a destination's
// headers whenever its host changes, and with write-only headers nothing else
// in the plan shows that.
//
// A replacement sends the configured headers in its create, but ModifyPlan is
// not told about one that Terraform forces, so the warning's text covers it.
//
// The message quotes no value: Terraform prints it as it is, and a provider
// cannot tell which values the configuration marks as sensitive.
func warnHeadersRemoved(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var headerNames customfield.List[types.String]
	diags := req.State.GetAttribute(ctx, path.Root("header_names"), &headerNames)
	// A warning that cannot be worked out is dropped: this check must never
	// fail a plan.
	if diags.HasError() || len(headerNames.Elements()) == 0 {
		return
	}
	if moves, ok := movesHost(ctx, req); !ok || !moves {
		return
	}
	resp.Diagnostics.AddAttributeWarning(
		path.Root("endpoint_url"),
		"Changing the host of endpoint_url removes the destination's headers",
		"To keep the headers, set them in headers_wo and change headers_wo_version in the same apply. "+
			"If this plan replaces the destination, ignore this warning.",
	)
}

func hostKey(endpointURL string) (key string, ok bool) {
	u, err := url.Parse(endpointURL)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return "", false
	}
	port := 443
	if u.Scheme == "http" {
		port = 80
	}
	if p := u.Port(); p != "" {
		if port, err = strconv.Atoi(p); err != nil || port <= 0 {
			return "", false
		}
	}
	return u.Scheme + "://" + net.JoinHostPort(strings.ToLower(u.Hostname()), strconv.Itoa(port)), true
}
