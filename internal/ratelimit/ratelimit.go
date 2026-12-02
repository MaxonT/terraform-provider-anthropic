// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package ratelimit says when a run waited on an API rate limit.
//
// A request the API answers with 429 is sent again after the wait the API asks
// for, which can be a minute. Terraform shows what a provider has to say only
// when an operation ends, so during the wait the run looks stuck. This package
// changes nothing about the retries. It logs each 429 at TF_LOG=WARN, and adds
// up the waits of one operation so that the operation can end with a warning.
package ratelimit

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// worthSaying is the shortest total wait that gets a warning. Anything shorter
// is lost among the seconds an operation takes anyway.
const worthSaying = 5 * time.Second

// Transport wraps the transport of the API client. Requests and responses pass
// through untouched. A nil now is the real clock; a test that cannot sit through
// a wait passes its own.
func Transport(base http.RoundTripper, now func() time.Time) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	if now == nil {
		now = time.Now
	}
	return transport{base: base, now: now}
}

type transport struct {
	base http.RoundTripper
	now  func() time.Time
}

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	tracker, _ := ctx.Value(trackerKey{}).(*Tracker)
	// A retry repeats the method and the URL, so they tell it from the
	// operation's next request.
	request := req.Method + " " + req.URL.String()
	tracker.sending(request, t.now())
	resp, err := t.base.RoundTrip(req)
	if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
		// Whatever answered can send the request's own credential back in the header.
		secrets := append(logging.HeaderSecrets(req.Header), logging.URLSecrets(req.URL)...)
		tflog.Warn(ctx, "The API rate-limited a request (HTTP 429)", map[string]any{
			"method":      req.Method,
			"path":        logging.RedactedPath(req.URL),
			"retry_after": logging.RedactedToken(resp.Header.Get("retry-after"), secrets, 40),
		})
		tracker.limited(request, t.now())
	}
	return resp, err
}

type trackerKey struct{}

// Tracker adds up the time one operation spent waiting on rate limits.
type Tracker struct {
	mu sync.Mutex
	// since holds, for each rate-limited request, when the API refused it. A
	// request that is never sent again stays here and counts for nothing: the
	// operation fails with that 429 as its error.
	since   map[string]time.Time
	waited  time.Duration
	retries int
}

// Track returns a context whose requests count towards the returned Tracker.
func Track(ctx context.Context) (context.Context, *Tracker) {
	t := &Tracker{since: map[string]time.Time{}}
	return context.WithValue(ctx, trackerKey{}, t), t
}

func (t *Tracker) limited(request string, at time.Time) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.since[request] = at
}

func (t *Tracker) sending(request string, at time.Time) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if since, ok := t.since[request]; ok {
		delete(t.since, request)
		t.waited += at.Sub(since)
		t.retries++
	}
}

// Diagnostics is one warning when the operation waited long enough to notice,
// and nothing otherwise. It holds for an operation that failed in the end too.
func (t *Tracker) Diagnostics() diag.Diagnostics {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.waited < worthSaying {
		return nil
	}
	return diag.Diagnostics{diag.NewWarningDiagnostic(
		"Waited on an API rate limit",
		fmt.Sprintf("The API rate-limited this operation, so the provider waited %s and tried again (%s). If this happens often, lower `-parallelism`, or run fewer plans and applies against the organization at once.",
			count(int(t.waited.Round(time.Second)/time.Second), "second", "seconds"), count(t.retries, "retry", "retries")),
	)}
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
