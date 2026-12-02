// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/anthropics/terraform-provider-anthropic/internal/deletionprotection"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/anthropics/terraform-provider-anthropic/internal/ratelimit"
	"github.com/anthropics/terraform-provider-anthropic/internal/tunnelretry"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// providerTypeName is the prefix of every type name in the served table.
const providerTypeName = "anthropic"

// stampKey is the private state key that records where a resource lives.
// Private state stays out of the schema, so no plan shows it and a configuration
// cannot change it. A resource with no stamp is first-party, in a workspace that
// nobody recorded, so state written before stamps existed needs no upgrade.
const stampKey = "platform"

// stamp says where a resource lives. A block pointed anywhere else would read it
// as missing, drop it from state and create it again.
type stamp struct {
	Platform     Platform `json:"platform"`
	AWSAccountID string   `json:"aws_account_id,omitempty"`
	Location     string   `json:"location,omitempty"`
	WorkspaceID  string   `json:"workspace_id,omitempty"`
}

// privateData is the part of the framework's private state the guards use.
type privateData interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

func readStamp(ctx context.Context, private privateData) (stamp, diag.Diagnostics) {
	raw, diags := private.GetKey(ctx, stampKey)
	if diags.HasError() || len(raw) == 0 {
		return stamp{Platform: FirstParty}, diags
	}
	var s stamp
	if err := json.Unmarshal(raw, &s); err != nil || s.Platform == "" {
		diags.AddError("Unreadable record in state", fmt.Sprintf("The record of where this resource lives could not be read (%q).", raw))
	}
	return s, diags
}

// GuardResource wraps a resource constructor so that the wrapped resource only
// ever acts on the platform that owns it. Every check runs before the resource
// does: a Read of a foreign object would see a 404 and drop it from state.
func GuardResource(newResource func() resource.Resource) func() resource.Resource {
	return func() resource.Resource { return &guardedResource{Resource: newResource()} }
}

type guardedResource struct {
	resource.Resource
	data *ProviderData
}

var (
	_ resource.ResourceWithConfigure        = (*guardedResource)(nil)
	_ resource.ResourceWithConfigValidators = (*guardedResource)(nil)
	_ resource.ResourceWithImportState      = (*guardedResource)(nil)
	_ resource.ResourceWithModifyPlan       = (*guardedResource)(nil)
	_ resource.ResourceWithMoveState        = (*guardedResource)(nil)
	_ resource.ResourceWithUpgradeState     = (*guardedResource)(nil)
	_ resource.ResourceWithValidateConfig   = (*guardedResource)(nil)
)

func (g *guardedResource) typeName(ctx context.Context) string {
	var resp resource.MetadataResponse
	g.Resource.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: providerTypeName}, &resp)
	return resp.TypeName
}

func (g *guardedResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	data := providerdata.As[ProviderData](req.ProviderData, &resp.Diagnostics)
	if data == nil {
		return
	}
	g.data = data
	if aware, ok := g.Resource.(Aware); ok {
		aware.UsePlatform(data.Platform)
	}
	if inner, ok := g.Resource.(resource.ResourceWithConfigure); ok {
		req.ProviderData = data.Client
		inner.Configure(ctx, req, resp)
	}
}

// checkServed refuses a type the configured platform does not serve.
func (g *guardedResource) checkServed(ctx context.Context) diag.Diagnostics {
	var diags diag.Diagnostics
	if g.data != nil && !g.data.Platform.Serves(g.typeName(ctx)) {
		diags.AddError("Resource not available on this platform", unservedDetail(g.data.Platform, g.typeName(ctx)))
	}
	return diags
}

// checkOwner refuses to touch a resource that lives somewhere else.
func (g *guardedResource) checkOwner(ctx context.Context, private privateData) diag.Diagnostics {
	if g.data == nil {
		return nil
	}
	owner, diags := readStamp(ctx, private)
	if diags.HasError() {
		return diags
	}
	typeName := g.typeName(ctx)
	if owner.Platform != g.data.Platform {
		diags.AddError("Resource belongs to another endpoint", fmt.Sprintf("This %s belongs to %s, but this block uses %s. Point the block at %s, or run `terraform state rm`, then create or import it through %s.", typeName, owner.Platform.Title(), g.data.Platform.Title(), owner.Platform.Title(), g.data.Platform.Title()))
		return diags
	}
	if differs(owner.AWSAccountID, g.data.AWSAccountID) {
		diags.Append(movedDiagnostic(typeName, "AWS account", owner.AWSAccountID, g.data.AWSAccountID))
	}
	if differs(owner.Location, g.data.Location) {
		diags.Append(movedDiagnostic(typeName, "location", owner.Location, g.data.Location))
	}
	if workspaceLevel[typeName] && differs(owner.WorkspaceID, g.data.workspaceFor(typeName)) {
		if g.data.Platform == FirstParty {
			// The credentials choose the workspace here, whatever the block says.
			diags.AddError("Resource belongs to another workspace", fmt.Sprintf("This %s is in workspace %s, but the credentials are for %s. Use credentials for %s, or run `terraform state rm`, then create or import it in %s.", typeName, owner.WorkspaceID, g.data.WorkspaceID, owner.WorkspaceID, g.data.WorkspaceID))
		} else {
			diags.Append(movedDiagnostic(typeName, "workspace", owner.WorkspaceID, g.data.WorkspaceID))
		}
	}
	return diags
}

// differs reports whether two values are both known and not the same. A block
// with aws_account_id = "unchecked" knows no account, and first-party
// credentials that act in no workspace know no workspace.
func differs(a, b string) bool { return a != "" && b != "" && a != b }

func movedDiagnostic(typeName, what, was, now string) diag.Diagnostic {
	return diag.NewErrorDiagnostic("Resource belongs to another "+what, fmt.Sprintf("This %s belongs to %s %s, but this block uses %s %s. Point the block at %s, or run `terraform state rm`, then create or import it in %s.", typeName, what, was, what, now, was, now))
}

// writeStamp records where a resource lives. On the first-party API that is its
// workspace, so a run that knows none, or a type that lives in none, writes
// nothing and keeps whatever state holds.
func (g *guardedResource) writeStamp(ctx context.Context, private interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}) diag.Diagnostics {
	if g.data == nil {
		return nil
	}
	if g.data.Platform == FirstParty && (g.data.workspaceFor(g.typeName(ctx)) == "" || !workspaceLevel[g.typeName(ctx)]) {
		return nil
	}
	raw, err := json.Marshal(stamp{Platform: g.data.Platform, AWSAccountID: g.data.AWSAccountID, Location: g.data.Location, WorkspaceID: g.data.WorkspaceID})
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Cannot record where this resource lives", err.Error())
		return diags
	}
	return private.SetKey(ctx, stampKey, raw)
}

// explainWaits runs one operation and then, whether or not it failed, warns if
// it spent its time waiting on a rate limit.
func explainWaits(ctx context.Context, diags *diag.Diagnostics, operation func(context.Context)) {
	ctx, waits := ratelimit.Track(ctx)
	operation(ctx)
	diags.Append(waits.Diagnostics()...)
}

func (g *guardedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if resp.Diagnostics.Append(g.checkServed(ctx)...); resp.Diagnostics.HasError() {
		return
	}
	ctx, finish := g.data.watchRefusals(ctx, g.typeName(ctx), &resp.Diagnostics)
	explainWaits(ctx, &resp.Diagnostics, func(ctx context.Context) {
		// The next run would believe the 404 that the API can answer for a new tunnel.
		ctx, created := tunnelretry.Track(ctx)
		retryLag(ctx, g.typeName(ctx), &resp.Diagnostics, func(ctx context.Context) { g.Resource.Create(ctx, req, resp) }, func(status int) bool {
			return parentNotFound(g.typeName(ctx), status, resp.Diagnostics)
		})
		resp.Diagnostics.Append(created.AwaitRead(ctx)...)
	})
	finish()
	// A failed Create can still have saved state, which needs its owner too.
	resp.Diagnostics.Append(g.writeStamp(ctx, resp.Private)...)
}

// Read checks the owner first: of the two refusals, only its advice is right for
// an object that another platform owns.
func (g *guardedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if resp.Diagnostics.Append(g.checkOwner(ctx, req.Private)...); resp.Diagnostics.HasError() {
		return
	}
	if resp.Diagnostics.Append(g.checkServed(ctx)...); resp.Diagnostics.HasError() {
		return
	}
	ctx, finish := g.data.watchRefusals(ctx, g.typeName(ctx), &resp.Diagnostics)
	explainWaits(ctx, &resp.Diagnostics, func(ctx context.Context) { g.readPastLag(ctx, req, resp) })
	finish()
}

// readPastLag keeps an object in state unless the API's answer shows it is gone,
// and keeps the values in state when the answer is older than they are.
func (g *guardedResource) readPastLag(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	typeName, prior, before := g.typeName(ctx), resp.State.Raw, len(resp.Diagnostics)
	isNew := recentlyCreated(ctx, typeName, req.State)
	status := retryLag(ctx, typeName, &resp.Diagnostics, func(ctx context.Context) {
		resp.State.Raw = prior
		g.Resource.Read(ctx, req, resp)
	}, func(status int) bool {
		// A list without the row also looks like a removal outside Terraform, so
		// it is believed once the tries run out.
		unlisted := typeName == ruleWorkspace && status == http.StatusOK
		return isNew && resp.State.Raw.IsNull() && (status == http.StatusNotFound || unlisted)
	})
	if !resp.State.Raw.IsNull() {
		if wentBack(ctx, typeName, req.State, resp.State) {
			resp.State.Raw = prior
		}
	} else if doubt := g.data.notGone(ctx, typeName, status, isNew); doubt != nil {
		resp.State.Raw = prior
		resp.Diagnostics = append(resp.Diagnostics[:before], doubt)
	}
}

func (g *guardedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if resp.Diagnostics.Append(g.checkOwner(ctx, req.Private)...); resp.Diagnostics.HasError() {
		return
	}
	ctx, finish := g.data.watchRefusals(ctx, g.typeName(ctx), &resp.Diagnostics)
	explainWaits(ctx, &resp.Diagnostics, func(ctx context.Context) {
		isNew := recentlyCreated(ctx, g.typeName(ctx), req.State)
		retryLag(ctx, g.typeName(ctx), &resp.Diagnostics, func(ctx context.Context) { g.Resource.Update(ctx, req, resp) }, func(status int) bool {
			return status == http.StatusNotFound && isNew
		})
	})
	finish()
	// First-party state from before stamps gains one here. Not in Read, where
	// `terraform plan -refresh-only -detailed-exitcode` would report it as a change,
	// and not when only deletion_protection changed, which sends nothing and so
	// works from any workspace. Rewriting a gateway stamp could erase its account.
	if g.data != nil && g.data.Platform == FirstParty && !resp.Diagnostics.HasError() && !deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw) {
		resp.Diagnostics.Append(g.writeStamp(ctx, resp.Private)...)
	}
}

func (g *guardedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if resp.Diagnostics.Append(g.checkOwner(ctx, req.Private)...); resp.Diagnostics.HasError() {
		return
	}
	ctx, finish := g.data.watchRefusals(ctx, g.typeName(ctx), &resp.Diagnostics)
	explainWaits(ctx, &resp.Diagnostics, func(ctx context.Context) {
		isNew := recentlyCreated(ctx, g.typeName(ctx), req.State)
		status := retryLag(ctx, g.typeName(ctx), &resp.Diagnostics, func(ctx context.Context) { g.Resource.Delete(ctx, req, resp) }, func(status int) bool {
			return status == http.StatusNotFound && isNew
		})
		if resp.Diagnostics.HasError() {
			return
		}
		if doubt := g.data.notGone(ctx, g.typeName(ctx), status, isNew); doubt != nil {
			resp.Diagnostics.Append(doubt)
		}
	})
	finish()
}

// ModifyPlan repeats the checks because `-refresh=false` plans without a Read.
// A tainted object is the exception: Terraform plans it as a create, so nothing
// here sees whose it is, and only the refresh before the plan can refuse it.
func (g *guardedResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() {
		// That create's plan also reaches the Delete of the tainted object, which
		// without a stamp here would read as another platform's.
		resp.Diagnostics.Append(g.writeStamp(ctx, resp.Private)...)
	} else if resp.Diagnostics.Append(g.checkOwner(ctx, req.Private)...); resp.Diagnostics.HasError() {
		return
	}
	if resp.Diagnostics.Append(g.checkServed(ctx)...); resp.Diagnostics.HasError() {
		return
	}
	if inner, ok := g.Resource.(resource.ResourceWithModifyPlan); ok {
		inner.ModifyPlan(ctx, req, resp)
	}
	if g.data != nil {
		// resp.Plan, because the resource's own ModifyPlan may have settled what
		// the framework marked unknown.
		if name := replacedOnChange[g.data.Platform][g.typeName(ctx)]; name != "" && attributeChanged(req.State, resp.Plan, name) {
			resp.RequiresReplace = append(resp.RequiresReplace, path.Root(name))
		}
	}
}

// attributeChanged reports whether a top-level attribute differs between a
// resource's state and its plan. A resource being created or destroyed has
// nothing to compare.
func attributeChanged(state tfsdk.State, plan tfsdk.Plan, name string) bool {
	if state.Raw.IsNull() || plan.Raw.IsNull() {
		return false
	}
	var before, after map[string]tftypes.Value
	if state.Raw.As(&before) != nil || plan.Raw.As(&after) != nil {
		return false
	}
	return !before[name].Equal(after[name])
}

func (g *guardedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if resp.Diagnostics.Append(g.checkServed(ctx)...); resp.Diagnostics.HasError() {
		return
	}
	inner, ok := g.Resource.(resource.ResourceWithImportState)
	if !ok {
		resp.Diagnostics.AddError("Import is not supported", g.typeName(ctx)+" cannot be imported.")
		return
	}
	ctx, finish := g.data.watchRefusals(ctx, g.typeName(ctx), &resp.Diagnostics)
	explainWaits(ctx, &resp.Diagnostics, func(ctx context.Context) { inner.ImportState(ctx, req, resp) })
	finish()
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(g.writeStamp(ctx, resp.Private)...)
	}
}

func (g *guardedResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	if inner, ok := g.Resource.(resource.ResourceWithConfigValidators); ok {
		return inner.ConfigValidators(ctx)
	}
	return nil
}

func (g *guardedResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if inner, ok := g.Resource.(resource.ResourceWithValidateConfig); ok {
		inner.ValidateConfig(ctx, req, resp)
	}
}

func (g *guardedResource) MoveState(ctx context.Context) []resource.StateMover {
	if inner, ok := g.Resource.(resource.ResourceWithMoveState); ok {
		return inner.MoveState(ctx)
	}
	return nil
}

func (g *guardedResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	if inner, ok := g.Resource.(resource.ResourceWithUpgradeState); ok {
		return inner.UpgradeState(ctx)
	}
	return nil
}

// GuardDataSource wraps a data source constructor so that it fails with a clear
// message on a platform that does not serve it, instead of a raw 404.
func GuardDataSource(newDataSource func() datasource.DataSource) func() datasource.DataSource {
	return func() datasource.DataSource { return &guardedDataSource{DataSource: newDataSource()} }
}

type guardedDataSource struct {
	datasource.DataSource
	data *ProviderData
}

var (
	_ datasource.DataSourceWithConfigure        = (*guardedDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*guardedDataSource)(nil)
	_ datasource.DataSourceWithValidateConfig   = (*guardedDataSource)(nil)
)

func (g *guardedDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	data := providerdata.As[ProviderData](req.ProviderData, &resp.Diagnostics)
	if data == nil {
		return
	}
	g.data = data
	if inner, ok := g.DataSource.(datasource.DataSourceWithConfigure); ok {
		req.ProviderData = data.Client
		inner.Configure(ctx, req, resp)
	}
}

func (g *guardedDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var metadata datasource.MetadataResponse
	g.DataSource.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: providerTypeName}, &metadata)
	if g.data != nil && !g.data.Platform.Serves(metadata.TypeName) {
		resp.Diagnostics.AddError("Data source not available on this platform", unservedDetail(g.data.Platform, metadata.TypeName))
		return
	}
	ctx, finish := g.data.watchRefusals(ctx, metadata.TypeName, &resp.Diagnostics)
	explainWaits(ctx, &resp.Diagnostics, func(ctx context.Context) {
		// A data source has no state to tell the object's age from.
		retryLag(ctx, metadata.TypeName, &resp.Diagnostics, func(ctx context.Context) { g.DataSource.Read(ctx, req, resp) }, func(status int) bool {
			return status == http.StatusNotFound
		})
	})
	finish()
}

func (g *guardedDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	if inner, ok := g.DataSource.(datasource.DataSourceWithConfigValidators); ok {
		return inner.ConfigValidators(ctx)
	}
	return nil
}

func (g *guardedDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	if inner, ok := g.DataSource.(datasource.DataSourceWithValidateConfig); ok {
		inner.ValidateConfig(ctx, req, resp)
	}
}
