// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// limitedAPI is the Admin API's organization endpoint. It answers the next
// `limit` requests with a 429 that asks for a wait of a millisecond.
type limitedAPI struct {
	*httptest.Server
	mu    sync.Mutex
	limit int
	paths []string
}

func newLimitedAPI(t *testing.T) *limitedAPI {
	t.Helper()
	f := &limitedAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.paths = append(f.paths, r.URL.Path)
		w.Header().Set("content-type", "application/json")
		if f.limit > 0 {
			f.limit--
			w.Header().Set("retry-after-ms", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}`))
			return
		}
		w.Header().Set("anthropic-organization-id", testOrg)
		_, _ = w.Write([]byte(`{"id":"` + testOrg + `","name":"Acme","type":"organization"}`))
	}))
	t.Cleanup(f.Close)
	return f
}

// limitNext makes the API refuse the next n requests, and forgets earlier ones.
func (f *limitedAPI) limitNext(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.limit, f.paths = n, nil
}

func (f *limitedAPI) requests() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.paths, " ")
}

func warningDetails(diags []*tfprotov6.Diagnostic, summary string) []string {
	var out []string
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityWarning && d.Summary == summary {
			out = append(out, d.Detail)
		}
	}
	return out
}

// steppingProvider is the real provider and a provider block with attrs set.
// Each reading of the provider's clock is step later than the one before, so
// that is how long every wait seems to take.
func steppingProvider(t *testing.T, step time.Duration, attrs map[string]string) (tfprotov6.ProviderServer, *tfprotov6.DynamicValue) {
	t.Helper()
	ctx := context.Background()
	var mu sync.Mutex
	var now time.Time
	srv := providerserver.NewProtocol6(internal.NewProviderWithClock("test", stubRoutes, func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		now = now.Add(step)
		return now
	}))()
	vals := map[string]tftypes.Value{}
	for name, v := range attrs {
		vals[name] = tftypes.NewValue(tftypes.String, v)
	}
	return srv, with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, vals)
}

// block points steppingProvider at the API with an Admin API key.
func (f *limitedAPI) block(t *testing.T, step time.Duration) (tfprotov6.ProviderServer, *tfprotov6.DynamicValue) {
	t.Helper()
	return steppingProvider(t, step, map[string]string{"organization_id": testOrg, "base_url": f.URL, "api_key": "sk-ant-admin01-test"})
}

func TestARunThatWaitedOnARateLimitSaysSo(t *testing.T) {
	const summary = "Waited on an API rate limit"
	for _, tc := range []struct {
		name string
		step time.Duration
		want string
	}{
		{"a long wait", 10 * time.Second, "waited 10 seconds and tried again (1 retry)."},
		{"a short wait", time.Second, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateEnv(t)
			ctx := context.Background()
			api := newLimitedAPI(t)
			srv, config := api.block(t, tc.step)
			check := func(what string, diags []*tfprotov6.Diagnostic, want string) {
				t.Helper()
				if errs := protoErrors(diags); len(errs) != 0 {
					t.Fatalf("%s: %v", what, errs)
				}
				got := warningDetails(diags, summary)
				if want == "" && len(got) != 0 {
					t.Errorf("%s: want no warning about a wait, got %q", what, got)
				}
				if want != "" && (len(got) != 1 || !strings.Contains(got[0], want)) {
					t.Errorf("%s: want one warning with %q, got %q", what, want, got)
				}
			}

			api.limitNext(1)
			configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: config})
			if err != nil {
				t.Fatal(err)
			}
			check("configure", configured.Diagnostics, tc.want)
			if got := warningDetails(configured.Diagnostics, "Anthropic organization"); len(got) != 1 {
				t.Errorf("configure: the run must still report its organization, got %q", got)
			}
			if got := api.requests(); got != "/v1/organizations/me /v1/organizations/me" {
				t.Errorf("configure: requests = %q", got)
			}

			schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
			if err != nil {
				t.Fatal(err)
			}
			read := func() []*tfprotov6.Diagnostic {
				t.Helper()
				resp, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{
					TypeName: "anthropic_organization",
					Config:   with(t, schemas.DataSourceSchemas["anthropic_organization"].ValueType(), nil, nil),
				})
				if err != nil {
					t.Fatal(err)
				}
				return resp.Diagnostics
			}
			api.limitNext(1)
			check("a rate-limited read", read(), tc.want)
			if got := api.requests(); got != "/v1/organizations/me /v1/organizations/me" {
				t.Errorf("a rate-limited read: requests = %q", got)
			}
			api.limitNext(0)
			check("the next read", read(), "")
		})
	}
}

// A run the API refuses until the client gives up fails as before, and the
// warning explains the time it took.
func TestARunThatFailsOnARateLimitStillExplainsTheWait(t *testing.T) {
	isolateEnv(t)
	api := newLimitedAPI(t)
	srv, config := api.block(t, 10*time.Second)
	api.limitNext(3)
	resp, err := srv.ConfigureProvider(context.Background(), &tfprotov6.ConfigureProviderRequest{Config: config})
	if err != nil {
		t.Fatal(err)
	}
	if errs := protoErrors(resp.Diagnostics); len(errs) != 1 || errs[0] != "Organization check failed" {
		t.Fatalf("want the organization check to fail, got %v", errs)
	}
	if got := warningDetails(resp.Diagnostics, "Waited on an API rate limit"); len(got) != 1 || !strings.Contains(got[0], "waited 20 seconds and tried again (2 retries).") {
		t.Errorf("want the two waits explained, got %q", got)
	}
	if got := api.requests(); got != "/v1/organizations/me /v1/organizations/me /v1/organizations/me" {
		t.Errorf("requests = %q", got)
	}
}

// A gateway block checks its workspace at the start of a run, and a wait there
// is explained too.
func TestAGatewayRunThatWaitedOnARateLimitSaysSo(t *testing.T) {
	isolateEnv(t)
	api := newLimitedAPI(t)
	routeGatewayTo(t, api.URL)
	srv, config := steppingProvider(t, 10*time.Second, map[string]string{
		"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked",
		"workspace_id": testWorkspace, "api_key": "gateway-key",
	})
	api.limitNext(1)
	resp, err := srv.ConfigureProvider(context.Background(), &tfprotov6.ConfigureProviderRequest{Config: config})
	if err != nil {
		t.Fatal(err)
	}
	if errs := protoErrors(resp.Diagnostics); len(errs) != 0 {
		t.Fatalf("configure: %v", errs)
	}
	if got := warningDetails(resp.Diagnostics, "Waited on an API rate limit"); len(got) != 1 || !strings.Contains(got[0], "waited 10 seconds and tried again (1 retry).") {
		t.Errorf("want the wait explained, got %q", got)
	}
	if got := api.requests(); got != "/v1/models /v1/models" {
		t.Errorf("requests = %q", got)
	}
}
