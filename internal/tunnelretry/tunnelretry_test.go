// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tunnelretry_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"

	"github.com/anthropics/terraform-provider-anthropic/internal/tunnelretry"
)

const (
	tunnels      = "/v1/tunnels"
	certificates = "/v1/tunnels/tnl_1/certificates"
	notFound     = `{"type":"error","error":{"type":"not_found_error","message":"Tunnel not found"}}`
)

// clock is a time that only a sleep or a test moves, so no test waits.
type clock struct {
	mu    sync.Mutex
	now   time.Time
	slept []time.Duration
	// limits are the time limits that were asked for, and timeUp ends the latest.
	limits []time.Duration
	timeUp context.CancelFunc
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	c.slept = append(c.slept, d)
	return nil
}

// Timeout gives a context that ends only when a test calls timeUp.
func (c *clock) Timeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.limits, c.timeUp = append(c.limits, d), cancel
	return ctx, cancel
}

// took returns the sleeps since the last call.
func (c *clock) took() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	slept := c.slept
	c.slept = nil
	return slept
}

// answer is one response of the script. A zero status fails the request.
type answer struct {
	status int
	body   string
}

var errDropped = errors.New("connection dropped")

// sent is a request as the API saw it.
type sent struct {
	line   string
	host   string
	header http.Header
	body   string
}

// script is a transport that gives each request the next answer and keeps what
// it was sent. Once the script runs out, every answer is a 404.
type script struct {
	mu      sync.Mutex
	answers []answer
	sent    []sent
	// onAnswer, if set, runs before each answer with how many came before it.
	onAnswer func(n int)
	// retryAfter, if set, is the Retry-After header of every 429.
	retryAfter string
	// open counts the answers whose body nobody has closed: each holds a connection.
	open atomic.Int32
}

type counted struct {
	io.Reader
	open *atomic.Int32
}

func (c counted) Close() error { c.open.Add(-1); return nil }

func (s *script) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
		_ = req.Body.Close()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.onAnswer != nil {
		s.onAnswer(len(s.sent))
	}
	s.sent = append(s.sent, sent{req.Method + " " + req.URL.EscapedPath(), req.URL.Scheme + "://" + req.URL.Host, req.Header.Clone(), string(body)})
	next := answer{http.StatusNotFound, notFound}
	if len(s.answers) > 0 {
		next, s.answers = s.answers[0], s.answers[1:]
	}
	if next.status == 0 {
		return nil, errDropped
	}
	header := http.Header{"Content-Type": {"application/json"}, "Request-Id": {fmt.Sprintf("req_%d", len(s.sent))}}
	if s.retryAfter != "" && next.status == http.StatusTooManyRequests {
		header.Set("Retry-After", s.retryAfter)
	}
	s.open.Add(1)
	return &http.Response{StatusCode: next.status, Header: header, Body: counted{strings.NewReader(next.body), &s.open}, Request: req}, nil
}

// took returns the request lines since the last call.
func (s *script) took() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var lines []string
	for _, r := range s.sent {
		lines = append(lines, r.line)
	}
	s.sent = nil
	return lines
}

// run is a transport under test, the API behind it and the clock it goes by.
type run struct {
	t         *testing.T
	transport http.RoundTripper
	api       *script
	clock     *clock
	// warnings are what the last do had to say about the object it created.
	warnings diag.Diagnostics
}

func newRun(t *testing.T, answers ...answer) *run {
	t.Helper()
	r := &run{t: t, api: &script{answers: answers}, clock: &clock{}}
	r.transport = tunnelretry.TransportWithClock(r.api, r.clock.Now, r.clock.Sleep, r.clock.Timeout)
	return r
}

// afterCreating is a run that has just created tunnel tnl_1 and read it back.
func afterCreating(t *testing.T, answers ...answer) *run {
	t.Helper()
	r := newRun(t, append([]answer{{200, `{"id":"tnl_1"}`}, {200, `{"id":"tnl_1"}`}}, answers...)...)
	r.do("POST", tunnels, `{}`)
	if got, want := r.api.took(), []string{"POST " + tunnels, "GET " + tunnels + "/tnl_1"}; !slices.Equal(got, want) {
		t.Fatalf("the create sent %q, want %q", got, want)
	}
	return r
}

func request(t *testing.T, ctx context.Context, method, path, body string) *http.Request {
	t.Helper()
	var reader io.Reader
	if body != "" {
		// http.NewRequest gives a request with this kind of body a GetBody, as
		// the API client does.
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://api.example.com"+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

// do sends one request the way a resource's create does, and returns the status
// and the whole body of the answer.
func (r *run) do(method, path, body string) (int, string) {
	r.t.Helper()
	ctx, created := tunnelretry.Track(context.Background())
	resp, err := r.transport.RoundTrip(request(r.t, ctx, method, path, body))
	if err != nil {
		r.t.Fatalf("%s %s: %v", method, path, err)
	}
	status, answer := resp.StatusCode, read(r.t, resp)
	r.warnings = created.AwaitRead(ctx)
	if open := r.api.open.Load(); open != 0 {
		r.t.Errorf("%s %s left %d answers open", method, path, open)
	}
	return status, answer
}

func read(t *testing.T, resp *http.Response) string {
	t.Helper()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func total(pauses []time.Duration) time.Duration {
	var sum time.Duration
	for _, p := range pauses {
		sum += p
	}
	return sum
}

// When the first read finds the object, a create costs that read and no wait.
// The read has to be let in like the create, so it carries the same headers to
// the same place.
func TestACreateIsFollowedByOneRead(t *testing.T) {
	for _, tc := range []struct{ name, path, created, read string }{
		{"a tunnel", tunnels, `{"type":"tunnel","id":"tnl_1","domain":"a.example.com"}`, tunnels + "/tnl_1"},
		{"a certificate", certificates, `{"type":"tunnel_certificate","id":"tcrt_1","tunnel_id":"tnl_1"}`, certificates + "/tcrt_1"},
		{"behind a base_url with a path", "/proxy/a%2Fb" + tunnels, `{"id":"tnl_1"}`, "/proxy/a%2Fb" + tunnels + "/tnl_1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRun(t, answer{201, tc.created}, answer{200, tc.created})
			ctx, created := tunnelretry.Track(context.Background())
			req := request(t, ctx, "POST", tc.path+"?beta=true", `{"display_name":"one"}`)
			for name, value := range map[string]string{
				"Authorization": "Bearer token", "Anthropic-Beta": "mcp-tunnels-2026-06-22", "Anthropic-Version": "2023-06-01",
				"Anthropic-Workspace-Id": "wrkspc_1", "Content-Type": "application/json",
			} {
				req.Header.Set(name, value)
			}
			resp, err := r.transport.RoundTrip(req)
			if err != nil {
				t.Fatal(err)
			}
			if got := read(t, resp); resp.StatusCode != 201 || got != tc.created {
				t.Errorf("the create answered %d %q, want 201 %q", resp.StatusCode, got, tc.created)
			}
			if len(r.api.sent) != 1 {
				t.Fatalf("sent %q before the create's answer was back, want the create alone", r.api.took())
			}
			if got := append(created.AwaitRead(ctx), created.AwaitRead(ctx)...); len(got) != 0 {
				t.Errorf("warned %v, want nothing", got)
			}
			if got := r.clock.took(); len(got) != 0 {
				t.Errorf("waited %v, want no wait", got)
			}
			if len(r.api.sent) != 2 {
				t.Fatalf("sent %q, want the create and one read", r.api.took())
			}
			create, readBack := r.api.sent[0], r.api.sent[1]
			if readBack.line != "GET "+tc.read || readBack.host != create.host || readBack.body != "" {
				t.Errorf("the read was %s at %s with body %q, want GET %s at %s with none", readBack.line, readBack.host, readBack.body, tc.read, create.host)
			}
			want := create.header.Clone()
			want.Del("Content-Type")
			if fmt.Sprint(readBack.header) != fmt.Sprint(want) {
				t.Errorf("the read carried %v, want %v", readBack.header, want)
			}
			if req.Method != "POST" || req.URL.EscapedPath() != tc.path || req.Header.Get("Content-Type") == "" {
				t.Errorf("the caller's request was changed: %s %s %v", req.Method, req.URL, req.Header)
			}
		})
	}
}

// The next plan or destroy is a new process, so the create returns only once
// the API can read the object.
func TestACreateWaitsUntilTheObjectCanBeRead(t *testing.T) {
	const created = `{"id":"tnl_1","domain":"a.example.com"}`
	r := newRun(t, answer{200, created}, answer{404, notFound}, answer{404, notFound}, answer{200, created})
	if status, body := r.do("POST", tunnels, `{}`); status != 200 || body != created {
		t.Errorf("the create answered %d %q, want 200 %q", status, body, created)
	}
	one := "GET " + tunnels + "/tnl_1"
	if got, want := r.api.took(), []string{"POST " + tunnels, one, one, one}; !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
	if got, want := r.clock.took(), []time.Duration{500 * time.Millisecond, time.Second}; !slices.Equal(got, want) {
		t.Errorf("waited %v, want %v", got, want)
	}
	if len(r.warnings) != 0 {
		t.Errorf("warned %v, want nothing", r.warnings)
	}
}

// The object exists whatever the read says, so the read can only delay a create.
// Nothing stands behind the read to try it again, so it goes on after any answer
// that may be different next time. A wait that ends without the object is worth a
// warning: the next run would take a 404 at its word.
func TestNoReadFailsACreate(t *testing.T) {
	const created = `{"id":"tnl_1"}`
	whole := func(a answer) []answer { return slices.Repeat([]answer{a}, 6) }
	for _, tc := range []struct {
		name  string
		reads []answer
		sends int
		waits time.Duration
		warns bool
	}{
		{"a 404 for the whole window", whole(answer{404, notFound}), 7, tunnelretry.Window, true},
		{"a rate limit for the whole window", whole(answer{429, `{}`}), 7, tunnelretry.Window, true},
		{"a server error for the whole window", whole(answer{500, `{}`}), 7, tunnelretry.Window, true},
		{"a dropped connection for the whole window", whole(answer{}), 7, tunnelretry.Window, true},
		{"a rate limit, then the object", []answer{{429, `{}`}, {200, created}}, 3, 500 * time.Millisecond, false},
		{"a server error, then the object", []answer{{503, `{}`}, {200, created}}, 3, 500 * time.Millisecond, false},
		{"a dropped connection, then the object", []answer{{}, {200, created}}, 3, 500 * time.Millisecond, false},
		{"one of each, then the object", []answer{{404, notFound}, {429, `{}`}, {500, `{}`}, {}, {200, created}}, 6, 6500 * time.Millisecond, false},
		// A credential that may create but not read gets this after every create.
		{"a refusal", []answer{{403, `{}`}}, 2, 0, false},
		{"a refusal after a 404", []answer{{404, notFound}, {403, `{}`}}, 3, 500 * time.Millisecond, false},
		{"a credential that is not accepted", []answer{{401, `{}`}}, 2, 0, false},
		{"a request that is not accepted", []answer{{400, `{}`}}, 2, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRun(t, append([]answer{{200, created}}, tc.reads...)...)
			if status, body := r.do("POST", tunnels, `{}`); status != 200 || body != created {
				t.Errorf("the create answered %d %q, want 200 %q", status, body, created)
			}
			if got := r.api.took(); len(got) != tc.sends || slices.Index(got[1:], "POST "+tunnels) >= 0 {
				t.Errorf("sent %q, want the create and %d reads", got, tc.sends-1)
			}
			if got := total(r.clock.took()); got != tc.waits {
				t.Errorf("waited %v, want %v", got, tc.waits)
			}
			if r.warnings.HasError() || (len(r.warnings) == 1) != tc.warns || len(r.warnings) > 1 {
				t.Fatalf("said %v, want one warning: %t", r.warnings, tc.warns)
			}
			if tc.warns && !strings.Contains(r.warnings[0].Detail(), "created tnl_1,") {
				t.Errorf("the warning does not name the object: %q", r.warnings[0].Detail())
			}
		})
	}
}

func TestTheReadComesNoSoonerThanARateLimitAsks(t *testing.T) {
	const created = `{"id":"tnl_1"}`
	for _, tc := range []struct {
		name, retryAfter string
		reads            []answer
		waits            []time.Duration
		warns            bool
	}{
		{"longer than the pause", "2", []answer{{429, `{}`}, {200, created}}, []time.Duration{2 * time.Second}, false},
		{"shorter than the pause", "1", []answer{{404, notFound}, {404, notFound}, {429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second}, false},
		{"a part of a second", "1.5", []answer{{429, `{}`}, {200, created}}, []time.Duration{1500 * time.Millisecond}, false},
		{"the whole window", "10", []answer{{429, `{}`}, {200, created}}, []time.Duration{tunnelretry.Window}, false},
		{"past the window", "11", []answer{{429, `{}`}}, nil, true},
		{"past what is left of the window", "10", []answer{{404, notFound}, {429, `{}`}}, []time.Duration{500 * time.Millisecond}, true},
		{"far past the window", "3600", []answer{{429, `{}`}}, nil, true},
		{"no time at all", "0", []answer{{429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond}, false},
		{"less than no time", "-5", []answer{{429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond}, false},
		{"a number too large for a time", "9223372036854775807", []answer{{429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond}, false},
		{"a number too small for one", "-9223372037", []answer{{429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond}, false},
		{"what calls itself no number", "NaN", []answer{{429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond}, false},
		{"a date", "Mon, 23 Nov 2026 21:00:00 GMT", []answer{{429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond}, false},
		{"not a number", "soon", []answer{{429, `{}`}, {200, created}}, []time.Duration{500 * time.Millisecond}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRun(t, append([]answer{{200, created}}, tc.reads...)...)
			r.api.retryAfter = tc.retryAfter
			r.do("POST", tunnels, `{}`)
			if got := r.api.took(); len(got) != 1+len(tc.reads) {
				t.Errorf("sent %q, want the create and %d reads", got, len(tc.reads))
			}
			if got := r.clock.took(); !slices.Equal(got, tc.waits) {
				t.Errorf("waited %v, want %v", got, tc.waits)
			}
			if (len(r.warnings) == 1) != tc.warns {
				t.Errorf("said %v, want a warning: %t", r.warnings, tc.warns)
			}
		})
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// The create has succeeded, so a read that stalls may only cost it what is left
// of the window and a little for the last try.
func TestAReadThatNeverAnswersDoesNotHoldUpTheCreate(t *testing.T) {
	for _, tc := range []struct {
		name         string
		later, limit time.Duration
	}{
		{"right after the create", 0, tunnelretry.Window + tunnelretry.Grace},
		{"some way into the window", 4 * time.Second, tunnelretry.Window - 4*time.Second + tunnelretry.Grace},
		{"after the window", time.Minute, tunnelretry.Grace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, reads := &clock{}, 0
			transport := tunnelretry.TransportWithClock(roundTrip(func(req *http.Request) (*http.Response, error) {
				if req.Method == "POST" {
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"id":"tnl_1"}`))}, nil
				}
				reads++
				c.timeUp()
				select {
				case <-req.Context().Done():
					return nil, req.Context().Err()
				case <-time.After(5 * time.Second):
					t.Error("the read has no time limit")
					return nil, errDropped
				}
			}), c.Now, c.Sleep, c.Timeout)

			var log bytes.Buffer
			ctx, created := tunnelretry.Track(tflogtest.RootLogger(context.Background(), &log))
			resp, err := transport.RoundTrip(request(t, ctx, "POST", tunnels, `{}`))
			if err != nil || resp.StatusCode != 200 || read(t, resp) != `{"id":"tnl_1"}` {
				t.Fatalf("the create: %v, %v", resp, err)
			}
			_ = c.Sleep(ctx, tc.later)
			c.took()
			if got := created.AwaitRead(ctx); len(got) != 1 || got.HasError() {
				t.Errorf("said %v, want one warning", got)
			}
			if !slices.Equal(c.limits, []time.Duration{tc.limit}) {
				t.Errorf("the read was given %v, want %v", c.limits, tc.limit)
			}
			if reads != 1 || len(c.took()) != 0 {
				t.Errorf("read %d times, want once and no wait after the time is up", reads)
			}
			if log.Len() != 0 {
				t.Errorf("the log speaks of a wait that does not happen: %s", log.String())
			}
			if ctx.Err() != nil {
				t.Errorf("the caller's context ended: %v", ctx.Err())
			}
		})
	}
}

func TestARequestThatNamesANewObjectIsSentAgainAfterA404(t *testing.T) {
	for _, tc := range []struct{ name, method, path, body string }{
		{"read the tunnel", "GET", tunnels + "/tnl_1", ""},
		{"archive the tunnel", "POST", tunnels + "/tnl_1/archive", ""},
		{"list its certificates", "GET", certificates, ""},
		{"read a certificate of it", "GET", certificates + "/tcrt_9", ""},
		{"archive a certificate of it", "POST", certificates + "/tcrt_9/archive", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := afterCreating(t, answer{404, notFound}, answer{404, notFound}, answer{200, `{"id":"x"}`})
			if status, body := r.do(tc.method, tc.path, tc.body); status != 200 || body != `{"id":"x"}` {
				t.Errorf("answered %d %q, want the 200", status, body)
			}
			line := tc.method + " " + tc.path
			if got, want := r.api.took(), []string{line, line, line}; !slices.Equal(got, want) {
				t.Errorf("sent %q, want %q", got, want)
			}
			if got, want := r.clock.took(), []time.Duration{500 * time.Millisecond, time.Second}; !slices.Equal(got, want) {
				t.Errorf("waited %v, want %v", got, want)
			}
		})
	}
}

// A tunnel and its certificate in one apply: the certificate's create names the
// new tunnel. Each try has to carry the whole body.
func TestACertificateForANewTunnelIsCreatedOnALaterTry(t *testing.T) {
	const pem, created = `{"ca_certificate_pem":"-----BEGIN CERTIFICATE-----"}`, `{"id":"tcrt_1","tunnel_id":"tnl_1"}`
	r := afterCreating(t, answer{404, notFound}, answer{201, created}, answer{404, notFound}, answer{200, created}, answer{404, notFound}, answer{200, `{}`})
	if status, body := r.do("POST", certificates, pem); status != 201 || body != created {
		t.Errorf("the create answered %d %q, want 201 %q", status, body, created)
	}
	for i, want := range []sent{
		{line: "POST " + certificates, body: pem},
		{line: "POST " + certificates, body: pem},
		{line: "GET " + certificates + "/tcrt_1"},
		{line: "GET " + certificates + "/tcrt_1"},
	} {
		if got := r.api.sent[i]; got.line != want.line || got.body != want.body {
			t.Errorf("request %d was %s with body %q, want %s with %q", i, got.line, got.body, want.line, want.body)
		}
	}
	if got := r.api.took(); len(got) != 4 {
		t.Errorf("sent %q, want 4 requests", got)
	}
	if status, _ := r.do("GET", tunnels+"/tnl_1", ""); status != 200 || len(r.api.took()) != 2 {
		t.Errorf("the tunnel answered %d, want the 200 of the second try: it is as new as before", status)
	}
}

// A certificate added to a tunnel from an earlier run is new even though its
// tunnel is not.
func TestANewCertificateOfAnOlderTunnel(t *testing.T) {
	r := newRun(t, answer{201, `{"id":"tcrt_1"}`}, answer{200, `{}`}, answer{404, notFound}, answer{200, `{}`}, answer{404, notFound})
	r.do("POST", certificates, `{}`)
	r.api.took()
	if status, _ := r.do("GET", certificates+"/tcrt_1", ""); status != 200 {
		t.Errorf("the new certificate answered %d, want the 200 of the second try", status)
	}
	r.api.took()
	if status, _ := r.do("GET", tunnels+"/tnl_1", ""); status != 404 || len(r.api.took()) != 1 {
		t.Errorf("the tunnel answered %d, want its 404 at once", status)
	}
}

func TestA404ThatOutlastsTheWindowComesBackUnchanged(t *testing.T) {
	r := afterCreating(t)
	resp, err := r.transport.RoundTrip(request(t, context.Background(), "GET", tunnels+"/tnl_1", ""))
	if err != nil {
		t.Fatal(err)
	}
	// The script numbers the answers it gave since the create.
	if got := resp.Header.Get("Request-Id"); resp.StatusCode != 404 || got != "req_6" {
		t.Errorf("answered %d with request id %q, want the last 404, req_6", resp.StatusCode, got)
	}
	if got := read(t, resp); got != notFound {
		t.Errorf("the body is %q, want %q", got, notFound)
	}
	if got := len(r.api.took()); got != 6 {
		t.Errorf("sent %d requests, want 6", got)
	}
	want := []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 3 * time.Second, 3500 * time.Millisecond}
	if got := r.clock.took(); !slices.Equal(got, want) || total(got) != tunnelretry.Window {
		t.Errorf("waited %v, want %v, which fills the window", got, want)
	}

	// The window belongs to the object, not to the request, so nothing waits twice.
	if status, _ := r.do("POST", certificates, `{}`); status != 404 || len(r.api.took()) != 1 || len(r.clock.took()) != 0 {
		t.Errorf("after the window a request answered %d, want its 404 at once", status)
	}
}

func TestA404IsBelievedOnceTheWindowHasPassed(t *testing.T) {
	for _, tc := range []struct {
		name  string
		later time.Duration
		sends int
	}{
		{"just inside", tunnelretry.Window - time.Millisecond, 2},
		{"at its end", tunnelretry.Window, 1},
		{"long after", time.Hour, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := afterCreating(t)
			_ = r.clock.Sleep(context.Background(), tc.later)
			if status, _ := r.do("GET", tunnels+"/tnl_1", ""); status != 404 {
				t.Errorf("answered %d, want 404", status)
			}
			if got := len(r.api.took()); got != tc.sends {
				t.Errorf("sent %d requests, want %d", got, tc.sends)
			}
		})
	}
}

// A 404 for anything this process did not create means that it is gone: a
// refresh has to drop it from state, and a destroy is done.
func TestOther404sAreBelievedAtOnce(t *testing.T) {
	for _, tc := range []struct{ name, method, path string }{
		{"another tunnel", "GET", tunnels + "/tnl_2"},
		{"an id that starts like the new one", "GET", tunnels + "/tnl_12"},
		{"archiving another tunnel", "POST", tunnels + "/tnl_2/archive"},
		{"another tunnel's certificate", "GET", tunnels + "/tnl_2/certificates/tcrt_1"},
		{"the list of tunnels", "GET", tunnels},
		{"a made-up action on the tunnel", "POST", tunnels + "/tnl_1/some_action"},
		{"a made-up action on its certificates", "POST", certificates + "/archive"},
		{"a POST to the tunnel's own path", "POST", tunnels + "/tnl_1"},
		{"a DELETE on it", "DELETE", tunnels + "/tnl_1"},
		{"a PUT on a certificate's path", "PUT", certificates + "/tcrt_9"},
		{"a read of a route that only takes a POST", "GET", tunnels + "/tnl_1/archive"},
		{"more path after the id", "GET", tunnels + "/tnl_1/certificates/tcrt_1/x"},
		{"an escaped slash in the id", "GET", tunnels + "/tnl_1%2Fcertificates"},
		{"the id under another resource", "GET", "/v1/vaults/tnl_1"},
		{"more path between the version and tunnels", "GET", "/v1/x/tunnels/tnl_1"},
		{"a made-up version", "GET", "/v9/tunnels/tnl_1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := afterCreating(t)
			if status, body := r.do(tc.method, tc.path, ""); status != 404 || body != notFound {
				t.Errorf("answered %d %q, want the 404", status, body)
			}
			if got := r.api.took(); len(got) != 1 {
				t.Errorf("sent %q, want one request", got)
			}
			if got := r.clock.took(); len(got) != 0 {
				t.Errorf("waited %v, want no wait", got)
			}
		})
	}
}

// The API client already sends its requests again after a rate limit or a
// failure, so this package leaves those answers to it.
func TestOnlyA404IsSentAgain(t *testing.T) {
	for _, status := range []int{200, 400, 401, 403, 409, 429, 500, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			body := fmt.Sprintf(`{"status":%d}`, status)
			r := afterCreating(t, answer{status, body})
			r.api.retryAfter = "1"
			resp, err := r.transport.RoundTrip(request(t, context.Background(), "GET", tunnels+"/tnl_1", ""))
			if err != nil {
				t.Fatal(err)
			}
			if got := read(t, resp); resp.StatusCode != status || got != body || resp.Header.Get("Request-Id") != "req_1" {
				t.Errorf("answered %d %q (%s), want the first answer untouched: %d %q", resp.StatusCode, got, resp.Header.Get("Request-Id"), status, body)
			}
			if status == 429 && resp.Header.Get("Retry-After") != "1" {
				t.Errorf("the answer lost its Retry-After: %v", resp.Header)
			}
			if got := r.api.took(); len(got) != 1 || len(r.clock.took()) != 0 {
				t.Errorf("sent %q, want one request and no wait", got)
			}
		})
	}
	t.Run("a dropped connection", func(t *testing.T) {
		r := afterCreating(t, answer{})
		resp, err := r.transport.RoundTrip(request(t, context.Background(), "GET", tunnels+"/tnl_1", ""))
		if resp != nil || !errors.Is(err, errDropped) || len(r.api.took()) != 1 {
			t.Errorf("RoundTrip = %v, %v; want the error at once", resp, err)
		}
	})
	t.Run("a dropped connection after a 404", func(t *testing.T) {
		r := afterCreating(t, answer{404, notFound}, answer{})
		resp, err := r.transport.RoundTrip(request(t, context.Background(), "POST", certificates, `{}`))
		// The second try may have reached the API, so its outcome is the one to report.
		if resp != nil || !errors.Is(err, errDropped) || len(r.api.took()) != 2 {
			t.Errorf("RoundTrip = %v, %v; want the error of the second try", resp, err)
		}
	})
}

func TestAnArchivedObjectIsNoLongerNew(t *testing.T) {
	t.Run("a tunnel", func(t *testing.T) {
		r := afterCreating(t, answer{200, `{"id":"tnl_1","archived_at":"2026-11-01T00:00:00Z"}`})
		r.do("POST", tunnels+"/tnl_1/archive", "")
		if got, want := r.api.took(), []string{"POST " + tunnels + "/tnl_1/archive"}; !slices.Equal(got, want) {
			t.Errorf("the archive sent %q, want %q", got, want)
		}
		if status, _ := r.do("GET", tunnels+"/tnl_1", ""); status != 404 || len(r.api.took()) != 1 {
			t.Errorf("answered %d, want the 404 at once", status)
		}
	})
	t.Run("a certificate", func(t *testing.T) {
		r := newRun(t, answer{201, `{"id":"tcrt_1"}`}, answer{200, `{}`}, answer{200, `{"id":"tcrt_1"}`})
		r.do("POST", certificates, `{}`)
		r.do("POST", certificates+"/tcrt_1/archive", "")
		r.api.took()
		if status, _ := r.do("GET", certificates+"/tcrt_1", ""); status != 404 || len(r.api.took()) != 1 {
			t.Errorf("answered %d, want the 404 at once", status)
		}
	})
	t.Run("an archive that failed", func(t *testing.T) {
		r := afterCreating(t, answer{500, `{}`}, answer{404, notFound}, answer{200, `{}`})
		r.do("POST", tunnels+"/tnl_1/archive", "")
		r.api.took()
		if status, _ := r.do("GET", tunnels+"/tnl_1", ""); status != 200 || len(r.api.took()) != 2 {
			t.Errorf("answered %d, want the 200 of the second try", status)
		}
	})
}

func TestACreateThatFailedIsNotReadBack(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 409, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			r := newRun(t, answer{status, `{"id":"tnl_1"}`})
			if got, _ := r.do("POST", tunnels, `{}`); got != status {
				t.Errorf("answered %d, want %d", got, status)
			}
			if got := r.api.took(); len(got) != 1 {
				t.Errorf("sent %q, want the create alone", got)
			}
		})
	}
	t.Run("a list is not a create", func(t *testing.T) {
		r := newRun(t, answer{200, `{"id":"tnl_1"}`})
		r.do("GET", tunnels, "")
		if got := r.api.took(); len(got) != 1 {
			t.Errorf("sent %q, want the list alone", got)
		}
	})
}

// The id goes into a URL that carries the run's credential.
func TestAnAnswerWithNoUsableIDIsPassedOnWhole(t *testing.T) {
	huge := `{"id":"tnl_1","padding":"` + strings.Repeat("x", tunnelretry.MaxBody) + `"}`
	for _, tc := range []struct{ name, path, body string }{
		{"no body", tunnels, ""},
		{"not JSON", tunnels, "<html>"},
		{"no id", tunnels, `{"type":"tunnel"}`},
		{"an id that is not a string", tunnels, `{"id":1}`},
		{"an id that leaves the path", tunnels, `{"id":"tnl_1/../../models"}`},
		{"an id with a query", tunnels, `{"id":"tnl_1?x=1"}`},
		{"an id with a line break", tunnels, `{"id":"tnl_1\n"}`},
		{"a bare prefix", tunnels, `{"id":"tnl_"}`},
		{"a certificate's id for a tunnel", tunnels, `{"id":"tcrt_1"}`},
		{"a tunnel's id for a certificate", certificates, `{"id":"tnl_1"}`},
		{"more than is read here", tunnels, huge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRun(t, answer{200, tc.body})
			if status, body := r.do("POST", tc.path, `{}`); status != 200 || body != tc.body {
				t.Errorf("answered %d and %d bytes, want 200 and the same %d bytes", status, len(body), len(tc.body))
			}
			if got := r.api.took(); len(got) != 1 {
				t.Errorf("sent %q, want the create alone", got)
			}
		})
	}
}

// breaking is a body that fails after its first bytes, once.
type breaking struct {
	start  io.Reader
	err    error
	closed bool
}

func (b *breaking) Read(p []byte) (int, error) {
	n, err := b.start.Read(p)
	if err == io.EOF {
		err, b.err = b.err, io.EOF
	}
	return n, err
}

func (b *breaking) Close() error { b.closed = true; return nil }

type fixed struct{ resp *http.Response }

func (f fixed) RoundTrip(*http.Request) (*http.Response, error) { return f.resp, nil }

// The API client retries a create whose answer was cut off, or reports it, by
// the error it gets from the body.
func TestABodyThatCannotBeReadFailsTheSameWayForTheCaller(t *testing.T) {
	body := &breaking{start: strings.NewReader(`{"id":"tn`), err: io.ErrUnexpectedEOF}
	c := &clock{}
	transport := tunnelretry.TransportWithClock(fixed{&http.Response{StatusCode: 200, Body: body}}, c.Now, c.Sleep, c.Timeout)
	resp, err := transport.RoundTrip(request(t, context.Background(), "POST", tunnels, `{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(resp.Body)
	if string(got) != `{"id":"tn` || err != io.ErrUnexpectedEOF {
		t.Errorf("read %q, %v; want what arrived and the body's own error", got, err)
	}
	if _ = resp.Body.Close(); !body.closed {
		t.Error("closing the answer's body must close the connection's")
	}
}

func TestARequestWhoseBodyIsGoneIsNotSentAgain(t *testing.T) {
	r := afterCreating(t)
	req := request(t, context.Background(), "POST", certificates, `{}`)
	req.GetBody = nil
	resp, err := r.transport.RoundTrip(req)
	if err != nil || resp.StatusCode != 404 || read(t, resp) != notFound {
		t.Fatalf("RoundTrip = %v, %v; want the 404", resp, err)
	}
	if got := r.api.took(); len(got) != 1 || len(r.clock.took()) != 0 {
		t.Errorf("sent %q, want one request and no wait", got)
	}

	req = request(t, context.Background(), "POST", certificates, `{}`)
	req.GetBody = func() (io.ReadCloser, error) { return nil, io.ErrClosedPipe }
	resp, err = r.transport.RoundTrip(req)
	if err != nil || resp.StatusCode != 404 || read(t, resp) != notFound {
		t.Fatalf("RoundTrip = %v, %v; want the 404", resp, err)
	}
	if got := r.api.took(); len(got) != 1 {
		t.Errorf("sent %q, want one request", got)
	}
}

// Terraform cancels the context when the user interrupts a run. These use the
// real clock and the real sleep, whose first pause alone is half a second.
func TestAnInterruptedRunStopsWaiting(t *testing.T) {
	promptly := func(t *testing.T, what string, do func()) {
		t.Helper()
		start := time.Now()
		do()
		if took := time.Since(start); took > 400*time.Millisecond {
			t.Errorf("%s returned after %v, want at once", what, took)
		}
	}
	// cancelAt cancels the context as the API answers its nth request.
	cancelAt := func(api *script, n int) context.Context {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		api.onAnswer = func(before int) {
			if before == n-1 {
				cancel()
			}
		}
		return ctx
	}

	// By then the resource has the create's answer, so the new id reaches the state.
	t.Run("the wait for a new object to be read", func(t *testing.T) {
		api := &script{answers: []answer{{200, `{"id":"tnl_1"}`}}}
		transport := tunnelretry.Transport(api)
		ctx, created := tunnelretry.Track(cancelAt(api, 2))
		resp, err := transport.RoundTrip(request(t, ctx, "POST", tunnels, `{}`))
		if err != nil {
			t.Fatal(err)
		}
		if got := read(t, resp); resp.StatusCode != 200 || got != `{"id":"tnl_1"}` || ctx.Err() != nil {
			t.Fatalf("the create answered %d %q with the context %v, want its answer before any wait", resp.StatusCode, got, ctx.Err())
		}
		promptly(t, "AwaitRead", func() {
			if got := created.AwaitRead(ctx); len(got) != 1 || got.HasError() {
				t.Errorf("said %v, want one warning", got)
			}
		})
		if got, want := api.took(), []string{"POST " + tunnels, "GET " + tunnels + "/tnl_1"}; !slices.Equal(got, want) {
			t.Errorf("sent %q, want nothing after the interruption: %q", got, want)
		}
	})
	t.Run("the wait to send a request again", func(t *testing.T) {
		api := &script{answers: []answer{{200, `{"id":"tnl_1"}`}}}
		transport := tunnelretry.Transport(api)
		if _, err := transport.RoundTrip(request(t, context.Background(), "POST", tunnels, `{}`)); err != nil {
			t.Fatal(err)
		}
		ctx := cancelAt(api, 2)
		promptly(t, "RoundTrip", func() {
			resp, err := transport.RoundTrip(request(t, ctx, "POST", certificates, `{}`))
			if err != nil {
				t.Fatal(err)
			}
			if got := read(t, resp); resp.StatusCode != 404 || got != notFound {
				t.Errorf("answered %d %q, want the 404 it had", resp.StatusCode, got)
			}
		})
		if got, want := api.took(), []string{"POST " + tunnels, "POST " + certificates}; !slices.Equal(got, want) {
			t.Errorf("sent %q, want nothing after the interruption: %q", got, want)
		}
	})
}

// A client with a timeout for each request ends the request's context once it
// has the answer. The wait goes by the context it was given.
func TestTheWaitOutlivesTheContextOfTheCreateRequest(t *testing.T) {
	r := newRun(t, answer{200, `{"id":"tnl_1"}`}, answer{404, notFound}, answer{200, `{}`})
	ctx, created := tunnelretry.Track(context.Background())
	requestCtx, done := context.WithCancel(ctx)
	resp, err := r.transport.RoundTrip(request(t, requestCtx, "POST", tunnels, `{}`))
	if err != nil {
		t.Fatal(err)
	}
	read(t, resp)
	done()
	created.AwaitRead(ctx)
	if got, want := r.api.took(), []string{"POST " + tunnels, "GET " + tunnels + "/tnl_1", "GET " + tunnels + "/tnl_1"}; !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
}

// Only a resource's create has a moment to wait in. The id is new all the same.
func TestACreateThatNobodyTracksIsNotReadBack(t *testing.T) {
	r := newRun(t, answer{200, `{"id":"tnl_1"}`}, answer{404, notFound}, answer{200, `{}`})
	resp, err := r.transport.RoundTrip(request(t, context.Background(), "POST", tunnels, `{}`))
	if err != nil || read(t, resp) != `{"id":"tnl_1"}` {
		t.Fatalf("RoundTrip = %v, %v", resp, err)
	}
	if got := r.api.took(); len(got) != 1 {
		t.Errorf("sent %q, want the create alone", got)
	}
	if status, _ := r.do("GET", tunnels+"/tnl_1", ""); status != 200 || len(r.api.took()) != 2 {
		t.Errorf("the new tunnel answered %d, want the 200 of the second try", status)
	}
}

// Each retry is one line at TF_LOG=DEBUG, with no header, query or base URL path in it.
func TestEachRetryIsLogged(t *testing.T) {
	var out bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &out)
	r := newRun(t, answer{200, `{"id":"tnl_1"}`}, answer{404, notFound}, answer{404, notFound}, answer{200, `{}`})
	for _, line := range []string{"POST " + tunnels, "GET " + tunnels + "/tnl_1"} {
		method, path, _ := strings.Cut(line, " ")
		req, err := http.NewRequestWithContext(ctx, method, "https://proxy.example.com/secret-prefix"+path+"?key=secret-query", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer secret-key")
		if _, err := r.transport.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Contains(out.String(), "secret") {
		t.Errorf("the log holds a secret: %s", out.String())
	}
	entries, err := tflogtest.MultilineJSONDecode(&out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("want a line for each 404 and none for the rest, got %v", entries)
	}
	for i, pause := range []string{"500ms", "1s"} {
		want := map[string]any{
			"@level":   "debug",
			"@message": "The API has no good answer yet about a tunnel or certificate that this run just created: waiting to send the request again",
			"@module":  "provider",
			"method":   "GET",
			"path":     "/…/v1/tunnels/tnl_1",
			"pause":    pause,
			"retry":    i + 1,
			"status":   404,
		}
		if fmt.Sprint(entries[i]) != fmt.Sprint(want) {
			t.Errorf("logged %v, want %v", entries[i], want)
		}
	}
}

// lagging stands in for the API's tunnel routes. What it creates answers 404
// to the first `misses` requests that name it.
type lagging struct {
	mu     sync.Mutex
	misses int
	// left holds, for each id, how many more requests get a 404.
	left   map[string]int
	bodies []string
	count  map[string]int
}

func (l *lagging) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	l.count[r.Method+" "+r.URL.Path]++
	w.Header().Set("content-type", "application/json")
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, tunnels), "/")[1:]
	id := ""
	for _, part := range parts {
		if !strings.Contains(part, "_") {
			continue
		}
		id = part
		if left, known := l.left[id]; !known || left > 0 {
			if known {
				l.left[id]--
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(notFound))
			return
		}
	}
	if r.Method == http.MethodPost && !strings.HasSuffix(r.URL.Path, "/archive") {
		id = fmt.Sprintf("tnl_%d", len(l.left)+1)
		if len(parts) > 0 {
			id = fmt.Sprintf("tcrt_%d", len(l.left)+1)
			l.bodies = append(l.bodies, string(body))
		}
		l.left[id] = l.misses
	}
	_, _ = fmt.Fprintf(w, `{"id":%q,"domain":"a.example.com","fingerprint":"ab"}`, id)
}

// The resources call the API client like this, and read the raw body.
func TestThroughTheAPIClient(t *testing.T) {
	api := &lagging{misses: 2, left: map[string]int{}, count: map[string]int{}}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	c := &clock{}
	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		option.WithBaseURL(srv.URL),
		option.WithAPIKey("test-key"),
		option.WithHTTPClient(&http.Client{Transport: tunnelretry.TransportWithClock(nil, c.Now, c.Sleep, c.Timeout)}),
	)
	ctx, created := tunnelretry.Track(context.Background())

	var raw []byte
	if _, err := client.Beta.Tunnels.New(ctx, anthropic.BetaTunnelNewParams{}, option.WithRequestBody("application/json", []byte(`{"display_name":"one"}`)), option.WithResponseBodyInto(&raw)); err != nil {
		t.Fatalf("create the tunnel: %v", err)
	}
	if want := `{"id":"tnl_1","domain":"a.example.com","fingerprint":"ab"}`; string(raw) != want {
		t.Errorf("the tunnel's create gave the resource %q, want %q", raw, want)
	}
	created.AwaitRead(ctx)
	if got := api.count["GET /v1/tunnels/tnl_1"]; got != 3 {
		t.Errorf("the tunnel was read %d times, want 3", got)
	}

	// The API can answer 404 again for the next request.
	api.mu.Lock()
	api.left["tnl_1"] = 1
	api.mu.Unlock()
	const pem = `{"ca_certificate_pem":"-----BEGIN CERTIFICATE-----"}`
	if _, err := client.Beta.Tunnels.Certificates.New(ctx, "tnl_1", anthropic.BetaTunnelCertificateNewParams{}, option.WithRequestBody("application/json", []byte(pem)), option.WithResponseBodyInto(&raw)); err != nil {
		t.Fatalf("create the certificate: %v", err)
	}
	if want := `{"id":"tcrt_2","domain":"a.example.com","fingerprint":"ab"}`; string(raw) != want {
		t.Errorf("the certificate's create gave the resource %q, want %q", raw, want)
	}
	if got := api.count["POST /v1/tunnels/tnl_1/certificates"]; got != 2 || !slices.Equal(api.bodies, []string{pem}) {
		t.Errorf("the certificate's create was sent %d times and accepted with %q, want 2 and %q once", got, api.bodies, pem)
	}
	created.AwaitRead(ctx)
	if got := api.count["GET /v1/tunnels/tnl_1/certificates/tcrt_2"]; got != 3 {
		t.Errorf("the certificate was read %d times, want 3", got)
	}

	res := new(http.Response)
	_, err := client.Beta.Tunnels.Get(ctx, "tnl_9", anthropic.BetaTunnelGetParams{}, option.WithResponseInto(&res))
	if err == nil || res.StatusCode != 404 || api.count["GET /v1/tunnels/tnl_9"] != 1 {
		t.Errorf("a tunnel from elsewhere: %v after %d requests, want its 404 at once", err, api.count["GET /v1/tunnels/tnl_9"])
	}
}

// Terraform creates and reads resources in parallel through one transport.
func TestConcurrentUse(t *testing.T) {
	api := &lagging{misses: 1, left: map[string]int{}, count: map[string]int{}}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	c := &clock{}
	transport := tunnelretry.TransportWithClock(nil, c.Now, func(context.Context, time.Duration) error { return nil }, c.Timeout)

	do := func(method, path string) (int, string) {
		ctx, created := tunnelretry.Track(context.Background())
		req, err := http.NewRequestWithContext(ctx, method, srv.URL+path, strings.NewReader(`{}`))
		if err != nil {
			t.Error(err)
			return 0, ""
		}
		resp, err := transport.RoundTrip(req)
		if err != nil {
			t.Error(err)
			return 0, ""
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		created.AwaitRead(ctx)
		_, id, _ := strings.Cut(string(body), `"id":"`)
		id, _, _ = strings.Cut(id, `"`)
		return resp.StatusCode, id
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			_, tunnel := do("POST", tunnels)
			for _, step := range []struct{ method, path string }{
				{"GET", tunnels + "/" + tunnel},
				{"POST", tunnels + "/" + tunnel + "/certificates"},
				{"POST", tunnels + "/" + tunnel + "/archive"},
			} {
				if status, _ := do(step.method, step.path); status != 200 {
					t.Errorf("%s %s answered %d, want 200", step.method, step.path, status)
				}
			}
		})
	}
	wg.Wait()
}
