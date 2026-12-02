// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const tunnelType = "anthropic_beta_tunnel"

// newTunnelAPI is an API with one tunnel, in workspaceA. "admin-a" and "admin-b" are
// `org:admin` federation tokens, each for its own workspace. The probe refuses
// them with a 403, the Admin API accepts them, and the tunnel answers 404 from
// any workspace but its own.
func newTunnelAPI(t *testing.T) *workspaceAPI {
	t.Helper()
	const tunnel = `{"id":"tnl_1","type":"tunnel","display_name":"one","domain":"one.example.com","created_at":"2026-01-01T00:00:00Z","archived_at":null}`
	f := &workspaceAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.paths = append(f.paths, r.Method+" "+r.URL.Path)
		f.mu.Unlock()
		workspace := map[string]string{"Bearer admin-a": workspaceA, "Bearer admin-b": workspaceB}[r.Header.Get("Authorization")]
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		w.Header().Set("anthropic-workspace-id", workspace)
		switch {
		case r.URL.Path == "/v1/models":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"permission_error","message":"OAuth token does not meet scope requirement"}}`))
		case r.URL.Path == "/v1/organizations/me":
			_, _ = w.Write([]byte(`{"id":"` + testOrg + `","type":"organization"}`))
		case strings.HasPrefix(r.URL.Path, "/v1/tunnels") && workspace == workspaceA:
			_, _ = w.Write([]byte(tunnel))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"not_found_error","message":"not found"}}`))
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// From another workspace a live tunnel answers 404, as a deleted one does. A run
// that believed it would plan a second tunnel, or destroy nothing and report success.
func TestATunnelIsNotDroppedFromStateByAnOrganizationTokenForAnotherWorkspace(t *testing.T) {
	isolateEnv(t)
	api := newTunnelAPI(t)
	ctx := context.Background()

	home := api.blockWith(t, "auth_token", "admin-a", "")
	typ := resourceType(t, home, tunnelType)
	config := with(t, typ, nil, map[string]tftypes.Value{
		"display_name":        tftypes.NewValue(tftypes.String, "one"),
		"deletion_protection": tftypes.NewValue(tftypes.Bool, false),
	})
	proposed := with(t, typ, config, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"domain":      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"created_at":  tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"archived_at": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})
	planned, err := home.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: tunnelType, PriorState: null(t, typ), ProposedNewState: proposed, Config: config})
	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
		t.Fatalf("plan: %v %v", err, protoErrors(planned.Diagnostics))
	}
	created, err := home.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: tunnelType, PriorState: null(t, typ), PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
	if err != nil || len(protoErrors(created.Diagnostics)) != 0 {
		t.Fatalf("create: %v %v", err, protoErrors(created.Diagnostics))
	}
	state, private := created.NewState, created.Private

	read, err := api.blockWith(t, "auth_token", "admin-a", "").ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: tunnelType, CurrentState: state, Private: private})
	if err != nil || len(protoErrors(read.Diagnostics)) != 0 {
		t.Fatalf("read from the tunnel's own workspace: %v %v", err, protoErrors(read.Diagnostics))
	}

	elsewhere := api.blockWith(t, "auth_token", "admin-b", "")
	api.take()
	want := []string{"Resource belongs to another workspace"}
	read, err = elsewhere.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: tunnelType, CurrentState: state, Private: private})
	if err != nil {
		t.Fatal(err)
	}
	if errs := protoErrors(read.Diagnostics); !slices.Equal(errs, want) {
		t.Fatalf("read: errors = %v", errs)
	}
	if detail := read.Diagnostics[0].Detail; !strings.Contains(detail, workspaceA) || !strings.Contains(detail, workspaceB) || !strings.Contains(detail, "terraform state rm") {
		t.Errorf("the error must name both workspaces and the way out: %s", detail)
	}
	destroyPlan, err := elsewhere.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: tunnelType, PriorState: state, ProposedNewState: null(t, typ), Config: null(t, typ), PriorPrivate: private})
	if err != nil {
		t.Fatal(err)
	}
	if errs := protoErrors(destroyPlan.Diagnostics); !slices.Equal(errs, want) {
		t.Errorf("plan to destroy: errors = %v", errs)
	}
	destroyed, err := elsewhere.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: tunnelType, PriorState: state, PlannedState: null(t, typ), Config: null(t, typ), PlannedPrivate: private})
	if err != nil {
		t.Fatal(err)
	}
	if errs := protoErrors(destroyed.Diagnostics); !slices.Equal(errs, want) {
		t.Errorf("destroy: errors = %v", errs)
	}
	if got := api.take(); len(got) != 0 {
		t.Errorf("each refusal must come before any request, made %v", got)
	}
}
