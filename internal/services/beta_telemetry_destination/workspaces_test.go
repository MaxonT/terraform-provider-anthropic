// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// idSet is a workspace_ids value. Nil ids are a null one.
func idSet(ids []string) customfield.Set[types.String] {
	ctx := context.Background()
	if ids == nil {
		return customfield.NullSet[types.String](ctx)
	}
	values := make([]attr.Value, len(ids))
	for i, id := range ids {
		values[i] = types.StringValue(id)
	}
	return customfield.NewSetMust[types.String](ctx, values)
}

func allOf() *BetaTelemetryDestinationWorkspacesModel {
	return &BetaTelemetryDestinationWorkspacesModel{All: &BetaTelemetryDestinationWorkspacesModelAll{}}
}

func including(ids []string) *BetaTelemetryDestinationWorkspacesModel {
	return &BetaTelemetryDestinationWorkspacesModel{
		Include: &BetaTelemetryDestinationWorkspacesModelInclude{WorkspaceIDs: idSet(ids)},
	}
}

func excluding(ids []string) *BetaTelemetryDestinationWorkspacesModel {
	return &BetaTelemetryDestinationWorkspacesModel{
		Exclude: &BetaTelemetryDestinationWorkspacesModelExclude{WorkspaceIDs: idSet(ids)},
	}
}

// The body may or may not come with a `workspaces` of its own, and the result
// must not depend on which.
func TestWithWorkspaces(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		body           string
		planned, prior *BetaTelemetryDestinationWorkspacesModel
		want           string
	}{
		"kept, and not in the body": {
			body:    `{"display_name":"new"}`,
			planned: including([]string{"wrkspc_a"}),
			prior:   including([]string{"wrkspc_a"}),
			want:    `{"display_name":"new"}`,
		},
		"kept, and in the body": {
			body:    `{"workspaces":{"type":"include","workspace_ids":["wrkspc_a"]},"display_name":"new"}`,
			planned: including([]string{"wrkspc_a"}),
			prior:   including([]string{"wrkspc_a"}),
			want:    `{"display_name":"new"}`,
		},
		"kept, and in the body with a null list": {
			body:    `{"display_name":"new","workspaces":{"type":"exclude","workspace_ids":null}}`,
			planned: excluding(nil),
			prior:   excluding(nil),
			want:    `{"display_name":"new"}`,
		},
		"kept, and in the body as all": {
			body:    `{"workspaces":{"type":"all"}}`,
			planned: allOf(),
			prior:   allOf(),
			want:    `{}`,
		},
		"changed, and not in the body": {
			body:    `{"display_name":"new"}`,
			planned: including([]string{"wrkspc_b", "wrkspc_a"}),
			prior:   including([]string{"wrkspc_a"}),
			want:    `{"display_name":"new","workspaces":{"type":"include","workspace_ids":["wrkspc_a","wrkspc_b"]}}`,
		},
		"changed, and in the body": {
			body:    `{"workspaces":{"type":"include","workspace_ids":["wrkspc_b","wrkspc_a"]},"display_name":"new"}`,
			planned: including([]string{"wrkspc_b", "wrkspc_a"}),
			prior:   including([]string{"wrkspc_a"}),
			want:    `{"display_name":"new","workspaces":{"type":"include","workspace_ids":["wrkspc_a","wrkspc_b"]}}`,
		},
		"changed, and in the body with a null list": {
			body:    `{"workspaces":{"type":"include","workspace_ids":null},"display_name":"new"}`,
			planned: including(nil),
			prior:   including([]string{"wrkspc_a"}),
			want:    `{"display_name":"new","workspaces":{"type":"include","workspace_ids":[]}}`,
		},
		"changed, and in the body with the type alone": {
			body:    `{"workspaces":{"type":"exclude"},"display_name":"new"}`,
			planned: excluding(nil),
			prior:   allOf(),
			want:    `{"display_name":"new","workspaces":{"type":"exclude","workspace_ids":[]}}`,
		},
		"changed from no list to an empty one": {
			body:    `{"display_name":"new"}`,
			planned: including([]string{}),
			prior:   including(nil),
			want:    `{"display_name":"new","workspaces":{"type":"include","workspace_ids":[]}}`,
		},
		"changed from an empty list to none": {
			body:    `{"display_name":"new"}`,
			planned: excluding(nil),
			prior:   excluding([]string{}),
			want:    `{"display_name":"new","workspaces":{"type":"exclude","workspace_ids":[]}}`,
		},
		"changed to all": {
			body:    `{"workspaces":{"type":"all"},"display_name":"new"}`,
			planned: allOf(),
			prior:   excluding([]string{"wrkspc_a"}),
			want:    `{"display_name":"new","workspaces":{"type":"all"}}`,
		},
		"the same list under another type": {
			body:    `{}`,
			planned: excluding([]string{"wrkspc_a"}),
			prior:   including([]string{"wrkspc_a"}),
			want:    `{"workspaces":{"type":"exclude","workspace_ids":["wrkspc_a"]}}`,
		},
		"no prior value": {
			body:    `{}`,
			planned: including([]string{"wrkspc_a"}),
			want:    `{"workspaces":{"type":"include","workspace_ids":["wrkspc_a"]}}`,
		},
		"no planned value": {
			body:  `{"display_name":"new"}`,
			prior: allOf(),
			want:  `{"display_name":"new"}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := withWorkspaces([]byte(tc.body), tc.planned, tc.prior)

			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
