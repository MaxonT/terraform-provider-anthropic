// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package ratelimit_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"

	"github.com/anthropics/terraform-provider-anthropic/internal/ratelimit"
)

// clock is a time that only a test moves.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// answers is a transport that answers each request with the next status.
type answers struct {
	mu       sync.Mutex
	statuses []int
}

func (a *answers) RoundTrip(*http.Request) (*http.Response, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	status := a.statuses[0]
	a.statuses = a.statuses[1:]
	header := http.Header{}
	if status == http.StatusTooManyRequests {
		header.Set("retry-after", "47")
	}
	return &http.Response{StatusCode: status, Header: header, Body: http.NoBody}, nil
}

// send makes one request for path through transport.
func send(t *testing.T, ctx context.Context, transport http.RoundTripper, method, path string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, method, "https://api.example.com"+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := transport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestAWaitIsReported(t *testing.T) {
	c := &clock{}
	transport := ratelimit.Transport(&answers{statuses: []int{429, 200}}, c.Now)
	ctx, waits := ratelimit.Track(context.Background())

	send(t, ctx, transport, "GET", "/v1/organizations/workspaces")
	c.Advance(47*time.Second + 300*time.Millisecond)
	send(t, ctx, transport, "GET", "/v1/organizations/workspaces")

	diags := waits.Diagnostics()
	if len(diags) != 1 || diags.HasError() || diags[0].Summary() != "Waited on an API rate limit" {
		t.Fatalf("want one warning, got %v", diags)
	}
	if detail := diags[0].Detail(); !strings.Contains(detail, "waited 47 seconds and tried again (1 retry).") {
		t.Errorf("the warning must say how long the wait was and how many retries it took, got %q", detail)
	}
}

func TestWaitsAddUp(t *testing.T) {
	c := &clock{}
	transport := ratelimit.Transport(&answers{statuses: []int{429, 429, 200, 200, 429, 200}}, c.Now)
	ctx, waits := ratelimit.Track(context.Background())

	send(t, ctx, transport, "POST", "/v1/organizations/workspaces")
	c.Advance(40 * time.Second)
	send(t, ctx, transport, "POST", "/v1/organizations/workspaces")
	c.Advance(20 * time.Second)
	send(t, ctx, transport, "POST", "/v1/organizations/workspaces")
	// Time between requests that were not rate-limited is not a wait.
	c.Advance(time.Hour)
	send(t, ctx, transport, "GET", "/v1/organizations/workspaces/a")
	c.Advance(time.Hour)
	send(t, ctx, transport, "GET", "/v1/organizations/workspaces/b")
	c.Advance(3 * time.Second)
	send(t, ctx, transport, "GET", "/v1/organizations/workspaces/b")

	diags := waits.Diagnostics()
	if len(diags) != 1 || !strings.Contains(diags[0].Detail(), "waited 63 seconds and tried again (3 retries).") {
		t.Fatalf("want the three waits added up, got %v", diags)
	}
}

func TestAShortWaitSaysNothing(t *testing.T) {
	c := &clock{}
	transport := ratelimit.Transport(&answers{statuses: []int{429, 200, 429, 200}}, c.Now)
	ctx, waits := ratelimit.Track(context.Background())

	send(t, ctx, transport, "GET", "/v1/models")
	c.Advance(4999 * time.Millisecond)
	send(t, ctx, transport, "GET", "/v1/models")
	if diags := waits.Diagnostics(); len(diags) != 0 {
		t.Fatalf("a wait under five seconds must say nothing, got %v", diags)
	}

	send(t, ctx, transport, "GET", "/v1/models")
	c.Advance(time.Millisecond)
	send(t, ctx, transport, "GET", "/v1/models")
	if diags := waits.Diagnostics(); len(diags) != 1 || !strings.Contains(diags[0].Detail(), "waited 5 seconds and tried again (2 retries).") {
		t.Fatalf("five seconds in all must be reported, got %v", diags)
	}
}

// A 429 that nothing follows is the operation's error, and so is one that only
// a different request follows.
func TestARateLimitThatIsNotRetriedAddsNothing(t *testing.T) {
	c := &clock{}
	transport := ratelimit.Transport(&answers{statuses: []int{429, 200}}, c.Now)
	ctx, waits := ratelimit.Track(context.Background())

	send(t, ctx, transport, "POST", "/v1/organizations/workspaces")
	c.Advance(time.Minute)
	if diags := waits.Diagnostics(); len(diags) != 0 {
		t.Fatalf("a 429 that was not retried must add nothing, got %v", diags)
	}
	send(t, ctx, transport, "GET", "/v1/organizations/workspaces")
	if diags := waits.Diagnostics(); len(diags) != 0 {
		t.Fatalf("another request is not a retry, got %v", diags)
	}
}

func TestOperationsAreCountedApart(t *testing.T) {
	c := &clock{}
	transport := ratelimit.Transport(&answers{statuses: []int{429, 200, 200}}, c.Now)
	limited, limitedWaits := ratelimit.Track(context.Background())
	other, otherWaits := ratelimit.Track(context.Background())

	send(t, limited, transport, "GET", "/v1/models")
	c.Advance(time.Minute)
	send(t, other, transport, "GET", "/v1/models")
	send(t, limited, transport, "GET", "/v1/models")

	if diags := otherWaits.Diagnostics(); len(diags) != 0 {
		t.Errorf("an operation that was not rate-limited must say nothing, got %v", diags)
	}
	if diags := limitedWaits.Diagnostics(); len(diags) != 1 {
		t.Errorf("the rate-limited operation must be reported, got %v", diags)
	}
}

func TestNoTrackerSaysNothing(t *testing.T) {
	var none *ratelimit.Tracker
	if diags := none.Diagnostics(); len(diags) != 0 {
		t.Errorf("want nothing, got %v", diags)
	}
}

func TestARequestNobodyTracksPassesThrough(t *testing.T) {
	transport := ratelimit.Transport(&answers{statuses: []int{429, 200}}, nil)
	for _, want := range []int{429, 200} {
		if resp := send(t, context.Background(), transport, "GET", "/v1/models"); resp.StatusCode != want {
			t.Errorf("status = %d, want %d", resp.StatusCode, want)
		}
	}
}

type failing struct{}

func (failing) RoundTrip(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF }

func TestATransportErrorPassesThrough(t *testing.T) {
	ctx, waits := ratelimit.Track(context.Background())
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.example.com/v1/models", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := ratelimit.Transport(failing{}, nil).RoundTrip(req); resp != nil || err != io.ErrUnexpectedEOF {
		t.Fatalf("RoundTrip = %v, %v; want the transport's own error", resp, err)
	}
	if diags := waits.Diagnostics(); len(diags) != 0 {
		t.Errorf("want nothing, got %v", diags)
	}
}

// Each 429 is one line at TF_LOG=WARN, with no header, query or base URL path in it.
func TestEachRateLimitIsLogged(t *testing.T) {
	var out bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &out)
	transport := ratelimit.Transport(&answers{statuses: []int{429, 200}}, nil)
	for range 2 {
		req, err := http.NewRequestWithContext(ctx, "GET", "https://proxy.example.com/secret-prefix/v1/organizations/workspaces?limit=secret-query", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer secret-key")
		if _, err := transport.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := tflogtest.MultilineJSONDecode(&out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("want one line for the 429 and none for the 200, got %v", entries)
	}
	want := map[string]any{
		"@level":      "warn",
		"@message":    "The API rate-limited a request (HTTP 429)",
		"@module":     "provider",
		"method":      "GET",
		"path":        "/…/v1/organizations/workspaces",
		"retry_after": "47",
	}
	if fmt.Sprint(entries[0]) != fmt.Sprint(want) {
		t.Errorf("logged %v, want %v", entries[0], want)
	}
}

// echo answers 429 with a retry-after header made from the request.
type echo func(*http.Request) string

func (e echo) RoundTrip(req *http.Request) (*http.Response, error) {
	header := http.Header{}
	header.Set("retry-after", e(req))
	return &http.Response{StatusCode: http.StatusTooManyRequests, Header: header, Body: http.NoBody}, nil
}

// A proxy or a broken server can send a request's credential back in any header.
func TestACredentialEchoedInRetryAfterIsHidden(t *testing.T) {
	token := func(r *http.Request) string { return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") }
	for _, test := range []struct {
		name string
		echo echo
	}{
		{name: "the Authorization header", echo: func(r *http.Request) string { return r.Header.Get("Authorization") }},
		{name: "the bearer token", echo: token},
		{name: "the bearer token after a number", echo: func(r *http.Request) string { return "47 " + token(r) }},
		{name: "a query value", echo: func(r *http.Request) string { return r.URL.Query().Get("key") }},
		{name: "the base URL path", echo: func(r *http.Request) string { return strings.Split(r.URL.Path, "/")[1] }},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			ctx := tflogtest.RootLogger(context.Background(), &out)
			req, err := http.NewRequestWithContext(ctx, "GET", "https://proxy.example.com/fixture-path-0123456789abcdefghij/v1/organizations/workspaces?key=fixture-query-0123456789abcdefghij", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer fixture-token-0123456789abcdefghij")
			if _, err := ratelimit.Transport(test.echo, nil).RoundTrip(req); err != nil {
				t.Fatal(err)
			}
			// The credentials share a head and a tail, so a piece of one is caught too.
			for _, piece := range []string{"fixture-", "0123456789", "abcdefghij"} {
				if logged := out.String(); strings.Contains(logged, piece) {
					t.Errorf("the log holds %q, a piece of a credential: %s", piece, logged)
				}
			}
			entries, err := tflogtest.MultilineJSONDecode(&out)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || !strings.Contains(fmt.Sprint(entries[0]["retry_after"]), "[REDACTED]") {
				t.Errorf("want one line that shows the value was hidden, got %v", entries)
			}
		})
	}
}

func TestConcurrentUse(t *testing.T) {
	c := &clock{}
	const workers = 16
	statuses := make([]int, 0, 2*workers)
	for range workers {
		statuses = append(statuses, 429)
	}
	for range workers {
		statuses = append(statuses, 200)
	}
	transport := ratelimit.Transport(&answers{statuses: statuses}, c.Now)
	ctx, waits := ratelimit.Track(context.Background())

	sendAll := func() {
		var wg sync.WaitGroup
		for i := range workers {
			wg.Go(func() {
				req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://api.example.com/v1/organizations/workspaces/%d", i), nil)
				if err == nil {
					_, err = transport.RoundTrip(req)
				}
				if err != nil {
					t.Error(err)
				}
				waits.Diagnostics()
			})
		}
		wg.Wait()
	}
	sendAll()
	c.Advance(time.Second)
	sendAll()

	if diags := waits.Diagnostics(); len(diags) != 1 || !strings.Contains(diags[0].Detail(), "waited 16 seconds and tried again (16 retries).") {
		t.Fatalf("want every wait counted once, got %v", diags)
	}
}

// The API client retries a 429 by itself, through this transport and with the
// caller's context, so its waits are the ones counted.
func TestTheClientsOwnRetriesAreCounted(t *testing.T) {
	for _, test := range []struct {
		name     string
		limited  int
		requests int
		fails    bool
		want     string
	}{
		{name: "the retry succeeds", limited: 1, requests: 2, want: "waited 42 seconds and tried again (1 retry)."},
		{name: "the client gives up", limited: 3, requests: 3, fails: true, want: "waited 84 seconds and tried again (2 retries)."},
	} {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("content-type", "application/json")
				if int(requests.Add(1)) <= test.limited {
					w.Header().Set("retry-after-ms", "1")
					w.WriteHeader(http.StatusTooManyRequests)
					_, _ = w.Write([]byte(`{"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}`))
					return
				}
				_, _ = w.Write([]byte(`{"id":"x"}`))
			}))
			t.Cleanup(api.Close)
			c := &clock{}
			client := anthropic.NewClient(
				option.WithoutEnvironmentDefaults(),
				option.WithBaseURL(api.URL),
				option.WithAPIKey("test-key"),
				option.WithHTTPClient(&http.Client{Transport: ratelimit.Transport(nil, c.Now)}),
				// The client waits a millisecond; the clock says it was 42 seconds.
				option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
					resp, err := next(r)
					if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
						c.Advance(42 * time.Second)
					}
					return resp, err
				}),
			)
			ctx, waits := ratelimit.Track(context.Background())
			var out any
			if err := client.Get(ctx, "v1/organizations/me", nil, &out); (err != nil) != test.fails {
				t.Fatalf("Get = %v, want failure %v", err, test.fails)
			}
			if got := int(requests.Load()); got != test.requests {
				t.Errorf("the client sent %d requests, want %d", got, test.requests)
			}
			if diags := waits.Diagnostics(); len(diags) != 1 || !strings.Contains(diags[0].Detail(), test.want) {
				t.Errorf("want %q, got %v", test.want, diags)
			}
		})
	}
}
