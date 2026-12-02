// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// The provider reads a tunnel back after creating it. That read is a request
// like any other: it says which provider sent it, carries what the create
// carried, and a rate limit on it is logged. It cannot fail the create, or cost
// an interrupted run the id of a tunnel that exists. If the tunnel could not be
// read, the create says so.
func TestANewTunnelIsReadBackLikeAnyOtherRequest(t *testing.T) {
	const tunnelType = "anthropic_beta_tunnel"
	for _, tc := range []struct {
		name      string
		status    int
		interrupt bool
		logged    int
		warnings  []string
	}{
		{"the API can read it", http.StatusOK, false, 0, nil},
		{"the API refuses the read", http.StatusForbidden, false, 0, nil},
		{"the API rate-limits the read for longer than the wait", http.StatusTooManyRequests, false, 1, []string{"The new object could not be read back"}},
		{"the run is interrupted while the API cannot read it", http.StatusNotFound, true, 0, []string{"The new object could not be read back"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateEnv(t)
			var log bytes.Buffer
			var interrupt context.CancelFunc
			ctx, interrupt := context.WithCancel(tflogtest.RootLogger(context.Background(), writerFunc(func(line []byte) (int, error) {
				// The provider logs this once it has the 404, before it waits.
				if tc.interrupt && bytes.Contains(line, []byte("waiting to send the request again")) {
					interrupt()
				}
				return log.Write(line)
			})))
			defer interrupt()
			var mu sync.Mutex
			var lines []string
			headers := map[string]http.Header{}
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				line := r.Method + " " + r.URL.Path
				mu.Lock()
				lines = append(lines, line)
				headers[line] = r.Header.Clone()
				mu.Unlock()
				w.Header().Set("content-type", "application/json")
				w.Header().Set("anthropic-organization-id", testOrg)
				w.Header().Set("anthropic-workspace-id", testWorkspace)
				switch line {
				case "GET /v1/models":
					_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
					return
				case "GET /v1/tunnels/tnl_1":
					if tc.status == http.StatusTooManyRequests {
						// A wait this long would fail the test by its timeout.
						w.Header().Set("retry-after", "3600")
					}
					w.WriteHeader(tc.status)
				}
				_, _ = w.Write([]byte(`{"type":"tunnel","id":"tnl_1","display_name":"one","domain":"a.example.com","created_at":"2026-11-01T00:00:00Z","archived_at":null}`))
			}))
			t.Cleanup(api.Close)

			srv := providerserver.NewProtocol6(internal.NewProvider("1.2.3")())()
			configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
				Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, map[string]tftypes.Value{
					"organization_id": tftypes.NewValue(tftypes.String, testOrg),
					"base_url":        tftypes.NewValue(tftypes.String, api.URL),
					"auth_token":      tftypes.NewValue(tftypes.String, "token"),
					"betas":           tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "another-beta")}),
				}),
			})
			if err != nil || len(protoErrors(configured.Diagnostics)) != 0 {
				t.Fatalf("configure: %v %v", err, protoErrors(configured.Diagnostics))
			}

			typ := resourceType(t, srv, tunnelType)
			config := with(t, typ, nil, map[string]tftypes.Value{"display_name": tftypes.NewValue(tftypes.String, "one")})
			planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: tunnelType, PriorState: null(t, typ), ProposedNewState: config, Config: config})
			if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
				t.Fatalf("plan: %v %v", err, protoErrors(planned.Diagnostics))
			}
			created, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: tunnelType, PriorState: null(t, typ), PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
			if err != nil {
				t.Fatal(err)
			}
			if interrupted := ctx.Err() != nil; interrupted != tc.interrupt {
				t.Errorf("the run was interrupted: %t, want %t", interrupted, tc.interrupt)
			}
			var warnings []string
			for _, d := range created.Diagnostics {
				if d.Severity != tfprotov6.DiagnosticSeverityWarning {
					t.Errorf("the create failed: %s: %s", d.Summary, d.Detail)
				}
				warnings = append(warnings, d.Summary)
			}
			if !slices.Equal(warnings, tc.warnings) {
				t.Errorf("the create warned %q, want %q", warnings, tc.warnings)
			}
			state, err := created.NewState.Unmarshal(typ)
			if err != nil {
				t.Fatal(err)
			}
			var attributes map[string]tftypes.Value
			if err := state.As(&attributes); err != nil {
				t.Fatal(err)
			}
			if want := tftypes.NewValue(tftypes.String, "tnl_1"); !attributes["id"].Equal(want) {
				t.Errorf("the state holds id = %s, want %s", attributes["id"], want)
			}

			mu.Lock()
			defer mu.Unlock()
			if want := []string{"GET /v1/models", "POST /v1/tunnels", "GET /v1/tunnels/tnl_1"}; !slices.Equal(lines, want) {
				t.Fatalf("requests = %q, want %q", lines, want)
			}
			create, read := headers["POST /v1/tunnels"], headers["GET /v1/tunnels/tnl_1"]
			for _, name := range []string{"Authorization", "Anthropic-Beta", "Anthropic-Version", "User-Agent", "X-Stainless-Lang"} {
				if create.Get(name) == "" || !slices.Equal(read.Values(name), create.Values(name)) {
					t.Errorf("the read carried %s = %q, want the create's %q", name, read.Values(name), create.Values(name))
				}
			}
			if got := read.Get("User-Agent"); !strings.HasPrefix(got, "terraform-provider-anthropic/1.2.3") {
				t.Errorf("the read's User-Agent is %q, want it to name the provider once", got)
			}
			if got := strings.Count(read.Get("User-Agent"), "terraform-provider-anthropic/"); got != 1 {
				t.Errorf("the read's User-Agent names the provider %d times: %q", got, read.Get("User-Agent"))
			}
			if got := strings.Join(read.Values("Anthropic-Beta"), ","); !strings.Contains(got, "another-beta") || !strings.Contains(got, "mcp-tunnels-") {
				t.Errorf("the read's anthropic-beta is %q, want the tunnels beta and the provider block's", got)
			}
			if got := strings.Count(log.String(), "The API rate-limited a request (HTTP 429)"); got != tc.logged {
				t.Errorf("the log mentions a rate limit %d times, want %d: %s", got, tc.logged, log.String())
			}
		})
	}
}
