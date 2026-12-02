// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

// RequiresReplaceIfPresenceChanged replaces the resource when an object
// attribute is added to or removed from its configuration. An update cannot
// set or clear such an object, but edits to its children are still planned in
// place.
func RequiresReplaceIfPresenceChanged() planmodifier.Object {
	const description = "Adding or removing this object replaces the resource."
	return objectplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
			// An unknown value may resolve either way; the plan is revisited
			// once it is known.
			if req.PlanValue.IsUnknown() || req.StateValue.IsUnknown() {
				return
			}
			resp.RequiresReplace = req.PlanValue.IsNull() != req.StateValue.IsNull()
		},
		description,
		description,
	)
}
