// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package tunnelretry gets a run past the 404 that the API can answer for a
// tunnel or a tunnel certificate for a moment after creating it.
//
// Terraform takes that 404 at its word. A certificate for a new tunnel fails to
// create, a refresh drops the new object from state, and a destroy counts it as
// gone and leaves it live. So this package remembers the ids a run creates. For
// a few seconds after a create, a request that names the new id and gets a 404
// is sent again. A resource's create also ends only once the API can read the
// new object, because the next plan or destroy is another process, which
// remembers nothing.
package tunnelretry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// window is how long after a create a 404 for the new object is not believed.
// After it, a 404 means what it says.
const window = 10 * time.Second

// grace is how long past the window the read after a create may run, for its
// last try to be answered. A read that stalls must not hold up a create that has
// succeeded.
const grace = 5 * time.Second

// pauses are the waits before each new try. The tries are few because each one
// counts towards the organization's rate limit. The last pause is cut short, so
// the last try comes as the window ends.
var pauses = []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 3 * time.Second, 4 * time.Second}

// maxBody bounds how much of a response is read here. A tunnel or a certificate
// is well under a kilobyte.
const maxBody = 1 << 20

// named matches, by method, the paths whose 404 may be too early, and captures
// the tunnel's id and the certificate's. Sending any of these requests again
// after a 404 is safe: a 404 to one of them means that nothing was changed. A
// base_url can put a prefix in front of the path.
var named = map[string]*regexp.Regexp{
	http.MethodGet:  regexp.MustCompile(`/v1/tunnels/(tnl_\w+)(?:/certificates(?:/(tcrt_\w+))?)?$`),
	http.MethodPost: regexp.MustCompile(`/v1/tunnels/(tnl_\w+)(?:/certificates|(?:/certificates/(tcrt_\w+))?/archive)$`),
}

// creates pairs each path where a POST creates an object with the shape of the
// new object's id.
var creates = []struct{ path, id *regexp.Regexp }{
	{regexp.MustCompile(`/v1/tunnels$`), regexp.MustCompile(`^tnl_\w+$`)},
	{regexp.MustCompile(`/v1/tunnels/tnl_\w+/certificates$`), regexp.MustCompile(`^tcrt_\w+$`)},
}

// Transport wraps the transport of the API client. It belongs outside the
// transports that log, count and label requests, so that those see every try.
// Requests for anything but tunnels and their certificates pass through
// untouched.
func Transport(base http.RoundTripper) http.RoundTripper {
	return newTransport(base, clock{time.Now, sleep, context.WithTimeout})
}

// clock is the time a transport goes by. A test that cannot sit through a wait
// has its own.
type clock struct {
	now     func() time.Time
	sleep   func(context.Context, time.Duration) error
	timeout func(context.Context, time.Duration) (context.Context, context.CancelFunc)
}

func newTransport(base http.RoundTripper, clock clock) *transport {
	if base == nil {
		base = http.DefaultTransport
	}
	return &transport{base: base, clock: clock, newUntil: map[string]time.Time{}}
}

type transport struct {
	base http.RoundTripper
	clock

	mu sync.Mutex
	// newUntil holds, for each id this process created, when its window ends.
	newUntil map[string]time.Time
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	path := req.URL.EscapedPath()
	var tunnel, certificate string
	if paths, ok := named[req.Method]; ok {
		if m := paths.FindStringSubmatch(path); m != nil {
			tunnel, certificate = m[1], m[2]
		}
	}

	resp, err := t.send(req, notFound, tunnel, certificate)
	if err != nil || req.Method != http.MethodPost || resp.StatusCode < 200 || resp.StatusCode > 299 {
		return resp, err
	}
	switch {
	case tunnel == "" || !strings.HasSuffix(path, "/archive"):
	case certificate != "":
		t.forget(certificate)
	default:
		t.forget(tunnel)
	}
	for _, create := range creates {
		if !create.path.MatchString(path) {
			continue
		}
		if id := createdID(resp, create.id); id != "" {
			t.remember(id)
			t.readLater(req, id)
		}
	}
	return resp, nil
}

// notFound says which answers to a request of the API client call for another
// try. Rate limits and failures are the client's own to try again.
func notFound(resp *http.Response, err error) bool {
	return err == nil && resp.StatusCode == http.StatusNotFound
}

// unread says which answers to the read after a create call for another try: the
// ones that may be different next time. No API client stands behind that read. A
// refusal is not one of them: a credential that may create but not read is
// refused every time.
func unread(resp *http.Response, err error) bool {
	return err != nil || resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
}

// send makes a request, and makes it again for as long as the answer calls for
// that and one of ids is new. It returns the last answer whole.
func (t *transport) send(req *http.Request, again func(*http.Response, error) bool, ids ...string) (*http.Response, error) {
	ctx := req.Context()
	resp, err := t.base.RoundTrip(req)
	for retry, pause := range pauses {
		if !again(resp, err) || ctx.Err() != nil || !repeatable(req) {
			break
		}
		left, asked := t.left(ids), retryAfter(resp)
		if left <= 0 || asked > left {
			break
		}
		pause = min(max(pause, asked), left)
		// The status is 0 when the request got no answer.
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		tflog.Debug(ctx, "The API has no good answer yet about a tunnel or certificate that this run just created: waiting to send the request again", map[string]any{
			"method": req.Method,
			"path":   logging.RedactedPath(req.URL),
			"status": status,
			"retry":  retry + 1,
			"pause":  pause.String(),
		})
		if t.sleep(ctx, pause) != nil {
			break
		}
		next := req.Clone(ctx)
		if req.GetBody != nil {
			body, unreadable := req.GetBody()
			if unreadable != nil {
				break
			}
			next.Body = body
		}
		discard(resp)
		resp, err = t.base.RoundTrip(next)
	}
	return resp, err
}

// retryAfter is how long an answer asks to be left alone, or 0.
func retryAfter(resp *http.Response) time.Duration {
	if resp == nil {
		return 0
	}
	// The header counts in seconds. Anything else in it comes out as 0.
	asked, _ := time.ParseDuration(resp.Header.Get("Retry-After") + "s")
	return asked
}

// repeatable reports whether a request that was sent can be sent again: the
// first send used its body up.
func repeatable(req *http.Request) bool {
	return req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
}

// readLater leaves a read of the object that create made with whoever tracks
// the create.
func (t *transport) readLater(create *http.Request, id string) {
	created, ok := create.Context().Value(createdKey{}).(*Created)
	if !ok {
		return
	}
	// The clone carries the create's credential and API version headers.
	read := create.Clone(create.Context())
	read.Method = http.MethodGet
	read.URL.Path += "/" + id
	if read.URL.RawPath != "" {
		read.URL.RawPath += "/" + id
	}
	read.Body, read.GetBody, read.ContentLength = nil, nil, 0
	read.Header.Del("Content-Type")
	read.Header.Del("Content-Length")

	created.mu.Lock()
	defer created.mu.Unlock()
	created.reads = append(created.reads, func(ctx context.Context) diag.Diagnostics {
		ctx, cancel := t.timeout(ctx, max(t.left([]string{id}), 0)+grace)
		defer cancel()
		resp, err := t.send(read.WithContext(ctx), unread, id)
		discard(resp)
		if !unread(resp, err) {
			return nil
		}
		return diag.Diagnostics{diag.NewWarningDiagnostic(
			"The new object could not be read back",
			fmt.Sprintf("The API created %s, so wait before the next run: until it appears, a destroy silently leaves it live, and applying a plan creates a second one.", id),
		)}
	})
}

type createdKey struct{}

// Created is what one resource's create made and nobody has read yet.
type Created struct {
	mu    sync.Mutex
	reads []func(context.Context) diag.Diagnostics
}

// Track returns the context to run a resource's create with, and what to call
// AwaitRead on afterwards.
func Track(ctx context.Context) (context.Context, *Created) {
	c := &Created{}
	return context.WithValue(ctx, createdKey{}, c), c
}

// AwaitRead reads each new object until the API returns it or refuses, or the
// object's window ends. The object exists whatever the answer, so no answer is a
// failure. A wait that ends with neither is a warning, because the next run would
// believe a 404.
//
// It runs after the create and not as a part of its request. A run that is
// interrupted loses the answer to a request in progress, and with it the id of
// an object that exists.
func (c *Created) AwaitRead(ctx context.Context) diag.Diagnostics {
	c.mu.Lock()
	reads := c.reads
	c.reads = nil
	c.mu.Unlock()
	var warnings diag.Diagnostics
	for _, read := range reads {
		warnings.Append(read(ctx)...)
	}
	return warnings
}

// createdID returns the id in the answer to a create, or "" if it holds none of
// the right shape. The id goes into a URL, so nothing else is accepted. The
// caller of the transport still reads the same body, and the same error if
// reading it fails.
func createdID(resp *http.Response, shape *regexp.Regexp) string {
	if resp.Body == nil {
		return ""
	}
	head, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	rest := io.Reader(resp.Body)
	if err != nil {
		rest = failed{err}
	}
	resp.Body = replayed{io.MultiReader(bytes.NewReader(head), rest), resp.Body}
	var object struct {
		ID string `json:"id"`
	}
	if err != nil || json.Unmarshal(head, &object) != nil || !shape.MatchString(object.ID) {
		return ""
	}
	return object.ID
}

// replayed is a body whose start was read already.
type replayed struct {
	io.Reader
	io.Closer
}

type failed struct{ err error }

func (f failed) Read([]byte) (int, error) { return 0, f.err }

// discard frees the connection of a response that nobody reads.
func discard(resp *http.Response) {
	if resp == nil || resp.Body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBody))
	_ = resp.Body.Close()
}

func (t *transport) remember(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.newUntil[id] = t.now().Add(window)
}

// forget ends the window of an id that this process archived: nothing is left
// to wait for.
func (t *transport) forget(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.newUntil, id)
}

// left is how much of its window the newest of ids has left. It is zero or less
// when this process created none of them, or did so too long ago.
func (t *transport) left(ids []string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	var until time.Time
	for _, id := range ids {
		if end, ok := t.newUntil[id]; ok && end.After(until) {
			until = end
		}
	}
	if until.IsZero() {
		return 0
	}
	return until.Sub(t.now())
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
