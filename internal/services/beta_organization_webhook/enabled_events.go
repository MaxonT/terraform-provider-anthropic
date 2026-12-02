// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_organization_webhook

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithValidateConfig = (*BetaOrganizationWebhookResource)(nil)

// ValidateConfig warns about `enabled_events = []`. A warning, because an error
// would also block a destroy, which validates the configuration first.
func (r *BetaOrganizationWebhookResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var events types.Set
	diags := req.Config.GetAttribute(ctx, path.Root("enabled_events"), &events)
	// An unknown set may turn out to hold events, and a missing one is the schema's error.
	if diags.HasError() || events.IsNull() || events.IsUnknown() || len(events.Elements()) > 0 {
		return
	}
	resp.Diagnostics.AddAttributeWarning(
		path.Root("enabled_events"),
		"enabled_events lists no event types",
		"With an empty list, creating the endpoint fails, and an existing endpoint keeps its event types.\n\n"+
			"To stop deliveries, disable the endpoint with the API or destroy it.",
	)
}
