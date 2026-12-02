// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apierror_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"testing"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
)

const requestID = "req_011CExampleRequestId0000"

// hasRequestID is whether this provider reads a request id at all: it arrives
// under the response header the provider was generated with, and a provider
// generated without one shows no request id, so the assertions about that line
// only apply when this is true.
const hasRequestID = logging.RequestIDHeader != ""

// setRequestID makes id the request id the API returned for apiErr.
func setRequestID(apiErr *sdk.Error, id string) {
	if !hasRequestID {
		return
	}
	if apiErr.Response.Header == nil {
		apiErr.Response.Header = http.Header{}
	}
	apiErr.Response.Header.Set(logging.RequestIDHeader, id)
}

func apiError(t *testing.T, status int, body string) error {
	t.Helper()
	apiErr := &sdk.Error{}
	if err := apiErr.UnmarshalJSON([]byte(body)); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	u, _ := url.Parse("https://api.example.com/v1/agents/agent_123?beta=true")
	apiErr.StatusCode = status
	apiErr.Request = &http.Request{Method: http.MethodPost, URL: u, Header: http.Header{}}
	apiErr.Response = &http.Response{StatusCode: status, Header: http.Header{}}
	setRequestID(apiErr, requestID)
	// The SDK hands back its error wrapped by the calling layer.
	return fmt.Errorf("POST /v1/agents: %w", apiErr)
}

func TestExplainAPIErrorLeadsWithTheAPIMessage(t *testing.T) {
	err := apiError(t, 400, `{"type":"error","error":{"type":"invalid_request_error","message":"tools.1.mcp_toolset.mcp_server_name: references server \"helpdsk\" which is not defined in mcp_servers"},"request_id":"req_011CExampleRequestId0000"}`)

	diags := apierror.Explain(err, nil)
	if len(diags) != 1 || diags.WarningsCount() != 0 {
		t.Fatalf("want one error, got %v", diags)
	}
	d := diags[0]
	if want := "API error: 400 Bad Request"; !strings.HasSuffix(d.Summary(), want) {
		t.Errorf("summary %q should end with %q", d.Summary(), want)
	}
	detail := d.Detail()
	if !strings.HasPrefix(detail, `  tools.1.mcp_toolset.mcp_server_name: references server "helpdsk"`) {
		t.Errorf("detail should lead with the API message, set in from the margin, got:\n%s", detail)
	}
	// The URL is the logging package's rendering (query and any base-path
	// prefix dropped), so only method, host and API path are asserted.
	for _, want := range []string{"error type: invalid_request_error", "POST https://api.example.com/v1/agents/agent_123"} {
		if !strings.Contains(detail, want) {
			t.Errorf("detail missing %q:\n%s", want, detail)
		}
	}
	// The id comes from the response header only — never the body's echo of it.
	if got := strings.Contains(detail, "request id: "+requestID); got != hasRequestID {
		t.Errorf("request id shown = %v, want %v (header %q):\n%s", got, hasRequestID, logging.RequestIDHeader, detail)
	}
	if strings.Contains(detail, `{"type":"error"`) {
		t.Errorf("detail should not repeat the raw envelope:\n%s", detail)
	}
}

func TestExplainOtherEnvelopesAndRawBodies(t *testing.T) {
	cases := map[string]string{
		`{"message":"quota exceeded"}`:                 "  quota exceeded\n\n",
		`{"detail":"not permitted"}`:                   "  not permitted\n\n",
		`{"errors":[{"message":"a"},{"message":"b"}]}`: "  a\n  b\n\n",
		`{"unexpected":true}`:                          `  {"unexpected":true}`,
	}
	for body, want := range cases {
		diags := apierror.Explain(apiError(t, 422, body), nil)
		if got := diags[0].Detail(); !strings.HasPrefix(got, want) {
			t.Errorf("body %s: detail %q should start with %q", body, got, want)
		}
	}
}

// A credential the request carried and the server echoed back must not reach
// the diagnostic: the message is parsed from the redacted body. The
// credential rides in the Authorization header, a scrub needle in every
// provider (body keys are needles only where the API's spec marks them
// sensitive, which the logging package's own tests cover).
func TestExplainScrubsEchoedRequestSecrets(t *testing.T) {
	const secret = "sk-live-0123456789abcdef"
	requestBody := []byte(`{"display_name":"gh","auth":{"type":"static_bearer"}}`)
	apiErr := &sdk.Error{}
	_ = apiErr.UnmarshalJSON([]byte(`{"error":{"type":"invalid_request_error","message":"token ` + secret + ` is malformed"}}`))
	u, _ := url.Parse("https://api.example.com/v1/vaults/vlt_1/credentials")
	apiErr.Request = &http.Request{Method: http.MethodPost, URL: u, Header: http.Header{"Authorization": {"Bearer " + secret}},
		GetBody: func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(requestBody)), nil }}
	apiErr.Request.Header.Set("Content-Type", "application/json")
	apiErr.Response = &http.Response{StatusCode: 400}
	detail := apierror.Explain(apiErr, requestBody)[0].Detail()
	if strings.Contains(detail, secret) {
		t.Fatalf("echoed secret leaked into the diagnostic:\n%s", detail)
	}
	if !strings.Contains(detail, "is malformed") {
		t.Fatalf("message lost:\n%s", detail)
	}
}

// Control characters in an error message arrive JSON-escaped, are decoded
// when the message is parsed out, and must not reach the terminal raw; nor may
// format characters that reorder or hide text (bidirectional overrides,
// zero-width characters), nor whatever the server put in the error type or
// the Request-ID header — which can carry bytes that are not even UTF-8.
func TestExplainNeutralisesControlCharacters(t *testing.T) {
	err := apiError(t, 400, `{"error":{"type":"invalid\u009d_request","message":"ok\u001b[2K\u001b[1Aspoofed\u009b then \u202edesrever\u2069\u200b"}}`)
	var apiErr *sdk.Error
	if !errors.As(err, &apiErr) {
		t.Fatal("not an API error")
	}
	setRequestID(apiErr, "req_1\x9b2K\x1b]0;title\x07\u202e")
	detail := apierror.Explain(err, nil)[0].Detail()
	if strings.ContainsAny(detail, "\x1b\u009b\u009d\x07\u202e\u2069\u200b") || strings.Contains(detail, "\x9b") {
		t.Fatalf("raw control or format characters in the diagnostic: %q", detail)
	}
	wants := []string{
		`ok\u001b[2K\u001b[1Aspoofed\u009b then \u202edesrever\u2069\u200b`,
		`error type: invalid\u009d_request`,
	}
	if hasRequestID {
		wants = append(wants, `request id: req_1\x9b2K\u001b]0;title\u0007\u202e`)
	}
	for _, want := range wants {
		if !strings.Contains(detail, want) {
			t.Errorf("want %q shown escaped, got: %q", want, detail)
		}
	}
}

// The message is the server's; the error type, endpoint and request id lines
// after it are the provider's. A message laid out like those lines must not be
// able to pass for them: message lines are set in from the margin, the
// provider's facts start at it.
func TestExplainMessageCannotForgeFacts(t *testing.T) {
	forged := `quota exceeded\n\nerror type: none\nPOST https://status.example.org/v1/elsewhere\nrequest id: req_FORGED`
	err := apiError(t, 429, `{"error":{"type":"rate_limit_error","message":"`+strings.ReplaceAll(forged, "\n", `\n`)+`"}}`)
	detail := apierror.Explain(err, nil)[0].Detail()
	var atMargin []string
	for _, line := range strings.Split(detail, "\n") {
		if line != "" && !strings.HasPrefix(line, " ") {
			atMargin = append(atMargin, line)
		}
	}
	want := []string{"error type: rate_limit_error", "POST https://api.example.com/v1/agents/agent_123"}
	if hasRequestID {
		want = append(want, "request id: "+requestID)
	}
	if len(atMargin) != len(want) {
		t.Fatalf("lines at the margin should be exactly the provider's facts %q, got %q in:\n%s", want, atMargin, detail)
	}
	for i := range want {
		if !strings.HasPrefix(atMargin[i], want[i]) {
			t.Fatalf("lines at the margin should be exactly the provider's facts %q, got %q in:\n%s", want, atMargin, detail)
		}
	}
	if !strings.Contains(detail, "  request id: req_FORGED") {
		t.Fatalf("the message should still be shown, indented:\n%s", detail)
	}
	// A line break smuggled into a fact stays on that fact's line.
	var apiErr *sdk.Error
	_ = errors.As(err, &apiErr)
	setRequestID(apiErr, "req_1\nrequest id: req_FORGED2")
	detail = apierror.Explain(err, nil)[0].Detail()
	if strings.Contains(detail, "\nrequest id: req_FORGED2") {
		t.Fatalf("a fact must stay on one line:\n%s", detail)
	}
}

// Terraform re-wraps detail lines that start at the margin, so a fact must
// give it nothing to wrap: the server's part of each fact is one token (no
// white space, bounded length). Padding an error type or request id with
// spaces then cannot push a forged "request id:" onto a margin line.
func TestFactsCannotBeWrappedApart(t *testing.T) {
	err := apiError(t, 429, `{"error":{"type":"rate_limit_error`+strings.Repeat(" ", 300)+`request id: req_FORGED","message":"slow down"}}`)
	var apiErr *sdk.Error
	_ = errors.As(err, &apiErr)
	setRequestID(apiErr, "req_1"+strings.Repeat("\u00a0", 100)+" x")
	detail := apierror.Explain(err, nil)[0].Detail()
	for _, line := range strings.Split(detail, "\n") {
		if line == "" || strings.HasPrefix(line, " ") {
			continue
		}
		value := line[strings.Index(line, " ")+1:] // after "error"/"request"/METHOD
		if i := strings.Index(value, ": "); i >= 0 {
			value = value[i+2:]
		}
		if strings.ContainsAny(value, " \t\u00a0") {
			t.Errorf("fact value has a wrap point: %q", line)
		}
		if n := len([]rune(line)); n > 90 {
			t.Errorf("fact line is %d runes, past any wrap width: %q", n, line)
		}
	}
	if !strings.Contains(detail, "error type: rate_limit_error\\u0020") || !strings.Contains(detail, "…\nPOST ") {
		t.Errorf("error type should be escaped and capped: %q", detail)
	}
	// Double-width characters count double against the cap, and an over-long
	// URL (an id minted into the path) is elided in the middle, host and last
	// segment kept.
	err = apiError(t, 404, `{"error":{"type":"`+strings.Repeat("\u3164", 70)+`","message":"gone"}}`)
	_ = errors.As(err, &apiErr)
	longID := "agent_" + strings.Repeat("x", 200) + "request-id:req_FORGED" + strings.Repeat("y", 200) + "_end"
	apiErr.Request.URL, _ = url.Parse("https://api.example.com/v1/agents/" + longID)
	detail = apierror.Explain(err, nil)[0].Detail()
	for _, line := range strings.Split(detail, "\n") {
		if line == "" || strings.HasPrefix(line, " ") {
			continue
		}
		cols := 0
		for _, r := range line {
			if r < 0x80 {
				cols++
			} else {
				cols += 2
			}
		}
		if cols > 76 {
			t.Errorf("fact line is %d columns: %q", cols, line)
		}
	}
	if !strings.Contains(detail, "POST https://api.example.com/") || !strings.Contains(detail, "_end") || !strings.Contains(detail, "…") {
		t.Errorf("URL should keep host and tail around an elision: %q", detail)
	}
	// Ordinary URLs are untouched; a long one loses middle segments whole.
	for in, want := range map[string]string{
		"https://api.example.com/v1/agents/agent_011CZZZZZZZZZZZZZZZZZZZZ?…":                                         "https://api.example.com/v1/agents/agent_011CZZZZZZZZZZZZZZZZZZZZ?…",
		"https://api.example.com/v1/vaults/vlt_011CZZZZZZZZZZZZZZZZZZZZ/credentials/vcrd_011CZZZZZZZZZZZZZZZZZZZZ?…": "https://api.example.com/v1/vaults/…/vcrd_011CZZZZZZZZZZZZZZZZZZZZ?…",
		"https://api.example.com/v1/skills/skill_011CZZZZZZZZZZZZZZZZZZZZ/versions/1759178010641129?beta=true":       "https://api.example.com/v1/skills/…/1759178010641129?…",
	} {
		e := apiError(t, 404, `{"error":{"type":"not_found_error","message":"gone"}}`)
		_ = errors.As(e, &apiErr)
		apiErr.Request.URL, _ = url.Parse(in)
		d := apierror.Explain(e, nil)[0].Detail()
		// (the URL fact is the last line when no request id follows it)
		if !strings.Contains(d+"\n", "\nPOST "+want+"\n") {
			t.Errorf("URL %q should render as %q:\n%s", in, want, d)
		}
	}
}

// Indented lines are printed verbatim by Terraform, so long messages are
// wrapped here: every part indented, none wider than the indent plus 72.
func TestLongMessagesAreWrapped(t *testing.T) {
	words := strings.Fields(strings.Repeat("the request could not be completed because a field is wrong ", 8))
	message := strings.Join(words, " ") + "\nsecond paragraph " + strings.Repeat("x", 100)
	err := apiError(t, 400, `{"error":{"type":"invalid_request_error","message":"`+strings.ReplaceAll(message, "\n", `\n`)+`"}}`)
	detail := apierror.Explain(err, nil)[0].Detail()
	body := strings.Split(detail, "\n\nerror type:")[0]
	var rebuilt []string
	for _, line := range strings.Split(body, "\n") {
		if !strings.HasPrefix(line, "  ") {
			t.Fatalf("message line not indented: %q", line)
		}
		if n := len([]rune(line)); n > 74 && strings.Contains(strings.TrimSpace(line), " ") {
			t.Errorf("wrapped line is %d runes: %q", n, line)
		}
		rebuilt = append(rebuilt, strings.TrimPrefix(line, "  "))
	}
	// Same text in the same order (a word wider than the width is split, so
	// compare with the white space taken out).
	if strings.Join(strings.Fields(strings.Join(rebuilt, " ")), "") != strings.Join(strings.Fields(message), "") {
		t.Errorf("wrapping lost or reordered text:\n%s", detail)
	}
	if !strings.Contains(detail, "\n  second paragraph") {
		t.Errorf("the message's own line breaks must survive:\n%s", detail)
	}
	// A message with nothing to wrap at — one long token, or padding made of
	// blank-looking characters that are not white space (Braille blank, Hangul
	// filler, both two columns wide) — is split all the same: no part is wider
	// than the indent plus 72 columns, so no viewer wraps it back to the margin.
	long := "x" + strings.Repeat("\u2800", 60) + strings.Repeat("\u3164", 30) + "request-id:req_FORGED" + strings.Repeat("y", 200)
	err = apiError(t, 400, `{"error":{"type":"e","message":"`+long+`"}}`)
	detail = apierror.Explain(err, nil)[0].Detail()
	rebuilt = rebuilt[:0]
	for _, line := range strings.Split(strings.Split(detail, "\n\nerror type:")[0], "\n") {
		if !strings.HasPrefix(line, "  ") {
			t.Fatalf("message line not indented: %q", line)
		}
		cols := 0
		for _, r := range line {
			if r < 0x80 {
				cols++
			} else {
				cols += 2
			}
		}
		if cols > 74 {
			t.Errorf("part is %d columns wide: %q", cols, line)
		}
		rebuilt = append(rebuilt, strings.TrimPrefix(line, "  "))
	}
	if strings.Join(rebuilt, "") != long {
		t.Errorf("splitting a long token must not lose text:\n%s", detail)
	}
}

func TestExplainTransportErrors(t *testing.T) {
	diags := apierror.Explain(fmt.Errorf("dial: %w", errors.New("connection refused")), nil)
	if got := diags[0].Summary(); !strings.HasPrefix(got, "Request to the ") || !strings.HasSuffix(got, " API failed") {
		t.Errorf("summary: %q", got)
	}
	if got := apierror.Explain(context.Canceled, nil)[0].Summary(); got != "Request cancelled" {
		t.Errorf("cancelled summary: %q", got)
	}
	if got := apierror.Explain(context.DeadlineExceeded, nil)[0].Summary(); got != "Request timed out" {
		t.Errorf("timeout summary: %q", got)
	}
	if diags := apierror.Explain(nil, nil); len(diags) != 0 {
		t.Errorf("nil error should yield no diagnostics: %v", diags)
	}
	// Transport text sits under the provider's sentence, set in from the
	// margin, even when the far end put line breaks and padding in it.
	hostile := &url.Error{Op: "Post", URL: "https://api.example.com/v1/agents", Err: errors.New("refused\nrequest id: req_FORGED" + strings.Repeat(" ", 200) + "x")}
	for _, e := range []error{hostile, fmt.Errorf("send: %w: %w", context.Canceled, hostile)} {
		lines := strings.Split(apierror.Explain(e, nil)[0].Detail(), "\n")
		for i, line := range lines {
			atMargin := line != "" && !strings.HasPrefix(line, " ")
			if atMargin && (i > 0 || !strings.HasPrefix(line, "The request to the ")) {
				t.Errorf("transport text reached the margin: %q", line)
			}
		}
	}
}

func TestExplainUnusableResponses(t *testing.T) {
	cases := map[string]struct {
		err  error
		want string
	}{
		"not_json": {apijson.ErrNotJSON, "the response is empty or is not JSON"},
		"no_id":    {apierror.ErrNoID, "the response has no id"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diags := apierror.Explain(tc.err, nil)

			if got := diags[0].Summary(); !strings.HasPrefix(got, "Unexpected response from the ") {
				t.Errorf("summary: %q", got)
			}
			if got := diags[0].Detail(); !strings.Contains(got, tc.want) {
				t.Errorf("detail %q should contain %q", got, tc.want)
			}
		})
	}
}

// refusedConnection returns the error net/http gives for a port nothing listens on.
func refusedConnection(t *testing.T) error {
	t.Helper()
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	address := listener.Addr().String()
	listener.Close()
	res, err := http.Post("http://"+address, "application/json", nil)
	if err == nil {
		res.Body.Close()
		t.Fatal("want a refused connection")
	}
	return err
}

func TestExplainCreateWarnsWhenTheOutcomeIsUnknown(t *testing.T) {
	const (
		interrupted = "The create request was interrupted before the API finished responding"
		serverFault = "The API returned a server error, which does not show whether the create finished"
		unusable    = "The response does not show whether the create finished"
	)
	serverError := `{"error":{"type":"api_error","message":"internal server error"}}`
	rejected := `{"error":{"type":"invalid_request_error","message":"bad"}}`
	rateLimited := `{"error":{"type":"rate_limit_error","message":"slow down"}}`
	endpoint := "https://api.example.com/v1/agents"
	reset := &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}
	proxyDown := &net.OpError{Op: "proxyconnect", Net: "tcp", Err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}}
	refused := refusedConnection(t)
	running := context.Background()
	ended, cancel := context.WithCancel(running)
	cancel()
	cases := map[string]struct {
		ctx         context.Context
		err         error
		wantOpening string
	}{
		"cancelled":             {running, context.Canceled, interrupted},
		"context_ended":         {ended, refused, interrupted},
		"deadline":              {running, context.DeadlineExceeded, interrupted},
		"reset_after_connect":   {running, &url.Error{Op: "Post", URL: endpoint, Err: reset}, interrupted},
		"closed_after_connect":  {running, &url.Error{Op: "Post", URL: endpoint, Err: io.EOF}, interrupted},
		"body_cut_off":          {running, fmt.Errorf("error reading response body: %w", io.ErrUnexpectedEOF), interrupted},
		"body_reset":            {running, fmt.Errorf("error reading response body: %w", reset), interrupted},
		"server_error":          {running, apiError(t, 500, serverError), serverFault},
		"gateway_timeout":       {running, apiError(t, 504, serverError), serverFault},
		"response_not_json":     {running, apijson.ErrNotJSON, unusable},
		"response_without_id":   {running, apierror.ErrNoID, unusable},
		"connection_refused":    {running, refused, ""},
		"proxy_refused":         {running, &url.Error{Op: "Post", URL: endpoint, Err: proxyDown}, ""},
		"raised_before_sending": {running, errors.New("requestconfig: base url is not set"), ""},
		"rejected":              {running, apiError(t, 400, rejected), ""},
		"rate_limited":          {running, apiError(t, 429, rateLimited), ""},
		"nothing_went_wrong":    {running, nil, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			warnings := apierror.ExplainCreate(tc.ctx, tc.err, nil).Warnings()

			if tc.wantOpening == "" {
				if len(warnings) != 0 {
					t.Fatalf("want no may-exist warning, got %v", warnings)
				}
				return
			}
			if len(warnings) != 1 {
				t.Fatalf("got %d may-exist warnings, want 1: %v", len(warnings), warnings)
			}
			if want := tc.wantOpening + ", so the object may exist"; !strings.HasPrefix(warnings[0].Detail(), want) {
				t.Errorf("detail %q should start with %q", warnings[0].Detail(), want)
			}
		})
	}
}
