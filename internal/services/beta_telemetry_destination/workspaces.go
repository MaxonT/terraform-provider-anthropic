// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"errors"
	"net/http"
	"slices"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/sjson"
)

// scope returns the API's name for the arm that is set, and that arm's list.
// `all` has no list. With no arm set there is neither.
func (m *BetaTelemetryDestinationWorkspacesModel) scope() (kind string, ids *customfield.Set[types.String]) {
	switch {
	case m == nil:
	case m.All != nil:
		return "all", nil
	case m.Include != nil:
		return "include", &m.Include.WorkspaceIDs
	case m.Exclude != nil:
		return "exclude", &m.Exclude.WorkspaceIDs
	}
	return "", nil
}

// explainList is apierror.Explain for the request that lists a destination's
// workspaces.
//
// A 403 is a warning. A credential can be allowed to read a destination and not
// its list, and a plan, a destroy or an import with such a credential needs the
// rest of the refresh to go through.
func explainList(err error) diag.Diagnostics {
	var diags diag.Diagnostics
	var apiErr *anthropic.Error
	refused := errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusForbidden
	for _, explained := range apierror.Explain(err, nil) {
		if refused {
			diags.AddWarning(
				"Could not list the destination's workspaces",
				"workspace_ids was not refreshed, so a plan misses changes made outside Terraform.\n\n"+
					"Let the credential list a telemetry destination's workspaces. The API answered:\n"+
					explained.Detail(),
			)
			continue
		}
		diags.AddError(
			explained.Summary(),
			"The provider could not list the destination's workspaces, so it left Terraform state unchanged.\n\n"+explained.Detail(),
		)
	}
	return diags
}

// withWorkspaces returns the body of an update with `workspaces` set from the
// plan when the plan changes it, and left out when it does not.
//
// A list can hold more workspaces than the API takes in one request, so an
// update that leaves such a list alone can only go through without it.
func withWorkspaces(body []byte, planned, prior *BetaTelemetryDestinationWorkspacesModel) ([]byte, error) {
	body, err := sjson.DeleteBytes(body, "workspaces")
	if err != nil {
		return nil, err
	}
	kind, ids := planned.scope()
	priorKind, priorIDs := prior.scope()
	kept := kind == priorKind && (ids == nil || ids.Equal(*priorIDs))
	if kind == "" || kept {
		return body, nil
	}
	workspaces := map[string]any{"type": kind}
	if ids != nil {
		// Always a list, even an empty one: the API refuses a null list, and
		// keeps the list it has when an update of the same type leaves it out.
		list := []string{}
		for _, id := range ids.Elements() {
			list = append(list, id.(types.String).ValueString())
		}
		slices.Sort(list)
		workspaces["workspace_ids"] = list
	}
	return sjson.SetBytes(body, "workspaces", workspaces)
}
