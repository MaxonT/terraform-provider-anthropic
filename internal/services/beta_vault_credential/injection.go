// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// planLocationsLeftOut plans a location as false when injection_location turns
// on only the other one. The API does that on create, but an update keeps the
// stored value of a location it leaves out, so `{ header = true }` would not
// turn body substitution off on an existing credential. It is not a schema
// default, because a default would also apply when the whole object is left
// out, and would leave `{ body = false }` with no location on.
//
// It must run after prior values are carried into the plan, which would make a
// location known again.
func planLocationsLeftOut(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	location := path.Root("auth").AtName("environment_variable").AtName("injection_location")
	// Both read as null on a destroy, and wherever the configuration has no
	// injection_location or doesn't know it yet.
	var header, body types.Bool
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, location.AtName("header"), &header)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, location.AtName("body"), &body)...)
	for _, l := range []struct {
		name        string
		this, other types.Bool
	}{{"header", header, body}, {"body", body, header}} {
		switch {
		case !l.this.IsNull():
		case l.other.IsUnknown():
			// Whether this one is turned off or stays as it is depends on what
			// the other turns out to be. Terraform fails the apply if a value
			// the plan showed as known is another one by then.
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, location.AtName(l.name), types.BoolUnknown())...)
		case l.other.ValueBool():
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, location.AtName(l.name), types.BoolValue(false))...)
		}
	}
}
