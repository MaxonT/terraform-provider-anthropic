// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/ratelimit"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// rateLimited makes the requests of an operation whose one request the API
// refuses with a 429 and accepts after wait.
func rateLimited(t *testing.T, wait time.Duration) func(context.Context) {
	return func(ctx context.Context) {
		var now time.Time
		status := http.StatusTooManyRequests
		transport := ratelimit.Transport(roundTrip(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Header: http.Header{}, Body: http.NoBody}, nil
		}), func() time.Time { return now })
		for range 2 {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/v1/toys/x", nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := transport.RoundTrip(req); err != nil {
				t.Fatal(err)
			}
			now, status = now.Add(wait), http.StatusOK
		}
	}
}

// waitWarnings returns the details of the warnings about a rate limit.
func waitWarnings(diags []*tfprotov6.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityWarning && d.Summary == "Waited on an API rate limit" {
			out = append(out, d.Detail)
		}
	}
	return out
}

func TestAnOperationThatWaitedOnARateLimitSaysSo(t *testing.T) {
	operations := map[string]func(*server) []*tfprotov6.Diagnostic{
		"create":           func(s *server) []*tfprotov6.Diagnostic { return s.create(servedType).Diagnostics },
		"read":             func(s *server) []*tfprotov6.Diagnostic { return s.read(nil).Diagnostics },
		"update":           func(s *server) []*tfprotov6.Diagnostic { return s.update(nil).Diagnostics },
		"delete":           func(s *server) []*tfprotov6.Diagnostic { return s.destroy(nil).Diagnostics },
		"import":           func(s *server) []*tfprotov6.Diagnostic { return s.importResource(servedType).Diagnostics },
		"read data source": func(s *server) []*tfprotov6.Diagnostic { return s.readData("anthropic_workspaces") },
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			diags := operation(newServerFor(t, &toyProvider{platform: platform.FirstParty, send: rateLimited(t, 47*time.Second)}))
			failOn(t, diags)
			if got := waitWarnings(diags); len(got) != 1 || !strings.Contains(got[0], "waited 47 seconds and tried again (1 retry).") {
				t.Errorf("want one warning that names the wait, got %q", got)
			}

			diags = operation(newServerFor(t, &toyProvider{platform: platform.FirstParty, send: rateLimited(t, time.Second)}))
			failOn(t, diags)
			if got := waitWarnings(diags); len(got) != 0 {
				t.Errorf("a short wait must say nothing, got %q", got)
			}

			diags = operation(newServer(t, platform.FirstParty))
			failOn(t, diags)
			if got := waitWarnings(diags); len(got) != 0 {
				t.Errorf("an operation that was not rate-limited must say nothing, got %q", got)
			}
		})
	}
}

func TestAnOperationThatFailedAfterAWaitStillSaysSo(t *testing.T) {
	diags := newServerFor(t, &toyProvider{platform: platform.FirstParty, gone: true, send: rateLimited(t, 47*time.Second)}).update(nil).Diagnostics
	refused(t, diags, "not found")
	if got := waitWarnings(diags); len(got) != 1 {
		t.Errorf("want the warning next to the error, got %q", got)
	}
}
