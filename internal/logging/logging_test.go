// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
)

// The generated values reflect one API's spec, which can mark a key these tests
// expect to see logged, so the tests start empty and add only the keys they need.
func init() {
	clear(sensitiveKeys)
	clear(authHeaders)
	docsLinkPrefixes = nil
	for _, k := range []string{"token", "client_secret", "secret_value"} {
		sensitiveKeys[k] = true
	}
	authHeaders["x-api-key"] = true
	authHeaders["authorization"] = true
}

// flat undoes ErrorDetail's line wrapping for substring assertions.
func flat(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestRedactHeaderValue(t *testing.T) {
	cases := map[string]bool{ // header -> expect redacted
		// the API's security schemes (added to authHeaders by init)
		"X-Api-Key":     true,
		"x-api-key":     true,
		"Authorization": true,
		// protocol-level credential carriers
		"Proxy-Authorization":  true,
		"Cookie":               true,
		"Set-Cookie":           true,
		"X-Amz-Security-Token": true,
		// everything else is logged as sent — no name guessing
		"Content-Type":            false,
		"User-Agent":              false,
		"Idempotency-Key":         false,
		"X-Stainless-Retry-Count": false,
		"Anthropic-Version":       false,
		"X-Client-Secret":         false,
	}
	for name, wantRedacted := range cases {
		got := RedactHeaderValue(name, "value-"+name)
		if wantRedacted && got != redacted {
			t.Errorf("%s: got %q, want redacted", name, got)
		}
		if !wantRedacted && got == redacted {
			t.Errorf("%s: unexpectedly redacted", name)
		}
	}
}

// Body redaction covers keys marked x-stainless-sensitive (generated into
// sensitiveKeys), those in protocolCredentialKeys, and nothing else.
func TestIsSensitiveKey(t *testing.T) {
	for _, k := range []string{"token", "assertion", "access_token", "refresh_token", "client_secret", "secret_value"} {
		if !IsSensitiveKey(k) {
			t.Errorf("%q holds a credential and must be redacted", k)
		}
	}
	for _, k := range []string{"definitely_not_secret", "another_plain_field"} {
		if IsSensitiveKey(k) {
			t.Errorf("%q is not marked sensitive and must be logged", k)
		}
	}
}

func TestRedactBody_VaultCredentialShapes(t *testing.T) {
	body := []byte(`{
		"display_name": "docs-mcp",
		"auth": {
			"type": "mcp_oauth",
			"endpoint": "https://docs.example.com/mcp",
			"access_token": "at-SECRET",
			"expires_at": "2026-01-01T00:00:00Z",
			"refresh": {
				"refresh_token": "rt-SECRET",
				"client_id": "public-client-id",
				"callback": "https://idp.example.com/token",
				"token_endpoint_auth": {"type": "client_secret_post", "client_secret": "cs-SECRET"}
			}
		},
		"variants": [
			{"type": "static_bearer", "token": "tok-SECRET"},
			{"type": "environment_variable", "secret_name": "GH_TOKEN", "secret_value": "sv-SECRET"}
		],
		"metadata": {"team": "platform"}
	}`)
	out := RedactBody(body, "application/json")
	if strings.Contains(out, "SECRET") {
		t.Fatalf("secret value survived redaction:\n%s", out)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("redacted body is not valid JSON: %v\n%s", err, out)
	}
	// Non-secret structure is preserved for debugging; endpoint URLs keep only
	// scheme and host (path/query/userinfo can carry credentials).
	for _, keep := range []string{"docs-mcp", "https://…#", "public-client-id", "client_secret_post", "platform", "2026-01-01T00:00:00Z"} {
		if !strings.Contains(out, keep) {
			t.Errorf("expected %q to be preserved in:\n%s", keep, out)
		}
	}
	for _, gone := range []string{"docs.example.com", "idp.example.com"} {
		if strings.Contains(out, gone) {
			t.Errorf("URL path %q must not be logged:\n%s", gone, out)
		}
	}
}

func TestRedactBody_NonJSONAndEdgeCases(t *testing.T) {
	if got := RedactBody(nil, "application/json"); got != "" {
		t.Errorf("empty body: got %q", got)
	}
	// Non-JSON bodies are summarized, never echoed.
	if got := RedactBody([]byte("plain text"), "text/plain"); !strings.HasPrefix(got, "[non-JSON body omitted: 10 bytes") {
		t.Errorf("plain text: got %q", got)
	}
	// Sniffed as JSON without a content type.
	if got := RedactBody([]byte(`{"token":"x"}`), ""); strings.Contains(got, `"x"`) {
		t.Errorf("sniffed JSON not redacted: %q", got)
	}
	// Malformed JSON is never echoed, whether it claims to be JSON or was sniffed.
	if got := RedactBody([]byte(`{"token":"x"`), "application/json"); !strings.HasPrefix(got, "[unparseable JSON body omitted") {
		t.Errorf("malformed JSON: got %q", got)
	}
	if got := RedactBody([]byte(`{"token":"x"`), ""); !strings.HasPrefix(got, "[unparseable JSON body omitted") {
		t.Errorf("malformed sniffed JSON: got %q", got)
	}
	// Explicit null under a secret key stays null (nothing to hide, and it
	// distinguishes "cleared" from "set" when reading a debug log).
	if got := RedactBody([]byte(`{"token":null,"a":1}`), "application/json"); got != `{"a":1,"token":null}` {
		t.Errorf("null secret: got %q", got)
	}
	// Numbers keep their precision.
	if got := RedactBody([]byte(`{"n":12345678901234567890}`), "application/json"); got != `{"n":12345678901234567890}` {
		t.Errorf("number precision: got %q", got)
	}
}

func TestRedactBody_Truncates(t *testing.T) {
	big := `{"content":"` + strings.Repeat("a", maxLoggedBody+100) + `"}`
	out := RedactBody([]byte(big), "application/json")
	if !strings.Contains(out, "[truncated:") {
		t.Fatalf("expected truncation marker, got %d bytes", len(out))
	}
	if len(out) > maxLoggedBody+200 {
		t.Errorf("truncated output still too large: %d", len(out))
	}
}

func TestMultipartIsNeverBuffered(t *testing.T) {
	h := http.Header{}
	h.Set("Content-Type", "multipart/form-data; boundary=xyz")
	if !isMultipart(h) {
		t.Fatal("multipart content type not detected")
	}
	if got := multipartSummary(2048); got != "[multipart body omitted: 2048 bytes]" {
		t.Errorf("summary: %q", got)
	}
	h.Set("Content-Type", "application/json")
	if isMultipart(h) {
		t.Fatal("json misdetected as multipart")
	}
}

func TestHeaderLinesAreSortedAndRedacted(t *testing.T) {
	h := http.Header{}
	h.Set("X-Api-Key", "fixture-api-key-verysecret") // not key-shaped: keeps secret scanners quiet
	h.Set("Authorization", "Bearer also-secret")
	h.Set("Content-Type", "application/json")
	lines := headerLines("> ", h, nil)
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "verysecret") || strings.Contains(joined, "also-secret") {
		t.Fatalf("credential leaked in header lines:\n%s", joined)
	}
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "> authorization: ") || !strings.HasPrefix(lines[2], "> x-api-key: ") {
		t.Errorf("unexpected order/content: %q", lines)
	}
}

func TestCustomHeadersAreRedactedAndScrubbed(t *testing.T) {
	defer func(old map[string]bool) { customHeaders = old }(customHeaders)
	customHeaders = customHeaderNames("X-Gateway-Key: gw-SECRET-123")
	h := http.Header{}
	h.Set("X-Gateway-Key", "gw-SECRET-123")
	h.Set("X-Other", "visible")

	joined := strings.Join(headerLines("> ", h, nil), "\n")
	needles := HeaderSecrets(h)

	if strings.Contains(joined, "SECRET") || !strings.Contains(joined, "visible") {
		t.Fatalf("custom header value logged, or another header hidden:\n%s", joined)
	}
	if len(needles) != 1 || needles[0] != "gw-SECRET-123" {
		t.Fatalf("HeaderSecrets should return only the custom header's value, got %q", needles)
	}
}

func TestComputeDebugEnabled(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{}, false},
		{map[string]string{"TF_LOG": "DEBUG"}, true},
		{map[string]string{"TF_LOG": "trace"}, true},
		{map[string]string{"TF_LOG": "JSON"}, true},
		{map[string]string{"TF_LOG": "INFO"}, false},
		{map[string]string{"TF_LOG": "ERROR", "TF_LOG_PROVIDER": "DEBUG"}, true},
		{map[string]string{"TF_LOG": "off"}, false},
		{map[string]string{"TF_LOG_PROVIDER_" + strings.ToUpper(providerEnvName): "debug"}, true},
		{map[string]string{"TF_LOG": "verbose-please"}, true}, // unrecognized counts as on
	}
	for _, c := range cases {
		got := computeDebugEnabled(func(k string) string { return c.env[k] })
		if got != c.want {
			t.Errorf("env %v: got %v, want %v", c.env, got, c.want)
		}
	}
}

type flakyBody struct {
	data []byte
	off  int
}

func (f *flakyBody) Read(p []byte) (int, error) {
	if f.off >= len(f.data) {
		return 0, errors.New("connection reset by peer")
	}
	n := copy(p, f.data[f.off:])
	f.off += n
	return n, nil
}
func (f *flakyBody) Close() error { return nil }

// A body that fails mid-read while being logged must not turn a received
// response into (nil, err): the SDK would treat that as a lost connection and
// replay a non-idempotent POST. The consumer still sees the bytes and the error.
func TestTransportNeverAltersTheRoundTrip(t *testing.T) {
	debugEnabled = true
	defer func() { debugEnabled = computeDebugEnabled(func(string) string { return "" }) }()

	sent := errors.New("transport says hi")
	resp := &http.Response{
		Proto: "HTTP/1.1", Status: "200 OK", StatusCode: 200,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   &flakyBody{data: []byte(`{"id":"agent_1","token":"SECRET"}`)},
	}
	req, _ := http.NewRequest("POST", "https://api.example.test/v1/agents", strings.NewReader(`{"name":"x"}`))
	rt := Transport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		// the request body must still be intact for the real transport
		b, _ := io.ReadAll(r.Body)
		if string(b) != `{"name":"x"}` {
			t.Fatalf("request body not restored: %q", b)
		}
		return resp, sent
	}))
	gotResp, gotErr := rt.RoundTrip(req)
	if gotResp != resp || gotErr != sent {
		t.Fatalf("transport altered the outcome: resp=%v err=%v", gotResp, gotErr)
	}
	b, err := io.ReadAll(gotResp.Body)
	if string(b) != `{"id":"agent_1","token":"SECRET"}` {
		t.Fatalf("consumer lost body bytes: %q", b)
	}
	if err == nil || !strings.Contains(err.Error(), "connection reset") {
		t.Fatalf("consumer must still see the read error, got %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A server that quotes a submitted credential back inside an ordinary string
// (an error message) must not get it into the log: the request's own secret
// values are scrubbed from every string in the response body.
func TestResponseEchoOfRequestSecretIsScrubbed(t *testing.T) {
	req := []byte(`{"display_name":"docs","auth":{"type":"mcp_oauth","access_token":"at-SECRET-123456","refresh":{"refresh_token":"rt-SECRET-654321","client_id":"pub"}}}`)
	secrets := SecretValues(req, "application/json")
	if len(secrets) != 2 {
		t.Fatalf("expected both request secrets collected, got %q", secrets)
	}
	resp := []byte(`{"type":"error","error":{"type":"invalid_request_error","message":"invalid refresh_token 'rt-SECRET-654321': token revoked","details":["access token at-SECRET-123456 rejected"]}}`)
	out := RedactBody(resp, "application/json", secrets...)
	if strings.Contains(out, "SECRET") {
		t.Fatalf("echoed credential survived:\n%s", out)
	}
	if !strings.Contains(out, "token revoked") || !strings.Contains(out, "invalid_request_error") {
		t.Fatalf("non-secret error text must survive:\n%s", out)
	}
	// Too-short values are not used as needles (they would blank unrelated text).
	if got := RedactBody([]byte(`{"message":"abc is fine"}`), "application/json", "abc"); !strings.Contains(got, "abc is fine") {
		t.Fatalf("short value scrubbed: %q", got)
	}
}

// End to end through the transport: the secret sent in the request is scrubbed
// from the logged response even though it sits under a non-sensitive key.
func TestTransportScrubsEchoedSecretFromResponseLog(t *testing.T) {
	debugEnabled = true
	defer func() { debugEnabled = computeDebugEnabled(func(string) string { return "" }) }()
	var buf bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &buf)
	resp := &http.Response{
		Proto: "HTTP/1.1", Status: "400 Bad Request", StatusCode: 400,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   io.NopCloser(strings.NewReader(`{"error":{"message":"bad token tok-SECRET-999999"}}`)),
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.example.test/v1/vaults/v/credentials", strings.NewReader(`{"auth":{"type":"static_bearer","token":"tok-SECRET-999999"}}`))
	req.Header.Set("Content-Type", "application/json")
	rt := Transport(roundTripFunc(func(r *http.Request) (*http.Response, error) { return resp, nil }))
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatal(err)
	}
	joined := buf.String()
	if strings.Contains(joined, "SECRET") {
		t.Fatalf("secret reached the log:\n%s", joined)
	}
	if !strings.Contains(joined, "bad token") {
		t.Fatalf("response body was not logged at all:\n%s", joined)
	}
}

func TestTransportRedactsTokenExchange(t *testing.T) {
	debugEnabled = true
	defer func() { debugEnabled = computeDebugEnabled(func(string) string { return "" }) }()
	cases := map[string]struct {
		status     int
		body       string
		wantLogged string
	}{
		"granted":  {200, `{"access_token":"at-SECRET-123456","refresh_token":"rt-SECRET-654321","token_type":"bearer"}`, "token_type"},
		"rejected": {400, `{"error":"invalid_grant","error_description":"rejected jwt-SECRET-abcdef"}`, "invalid_grant"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			ctx := tflogtest.RootLogger(context.Background(), &buf)
			resp := &http.Response{
				Proto: "HTTP/1.1", StatusCode: tc.status,
				Header: http.Header{"Content-Type": {"application/json"}},
				Body:   io.NopCloser(strings.NewReader(tc.body)),
			}
			req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.example.test/v1/oauth/token", strings.NewReader(`{"grant_type":"urn:ietf:params:oauth:grant-type:jwt-bearer","assertion":"jwt-SECRET-abcdef","federation_rule_id":"fdrl_01"}`))
			req.Header.Set("Content-Type", "application/json")
			rt := Transport(roundTripFunc(func(r *http.Request) (*http.Response, error) { return resp, nil }))

			if _, err := rt.RoundTrip(req); err != nil {
				t.Fatal(err)
			}

			joined := buf.String()
			if strings.Contains(joined, "SECRET") {
				t.Fatalf("secret reached the log:\n%s", joined)
			}
			if !strings.Contains(joined, "fdrl_01") || !strings.Contains(joined, tc.wantLogged) {
				t.Fatalf("request or response body was not logged:\n%s", joined)
			}
		})
	}
}

// Header-carried credentials and structured sensitive values are needles too.
func TestSecretNeedlesCoverHeadersAndStructuredValues(t *testing.T) {
	h := http.Header{}
	h.Set("X-Api-Key", "sk-ant-api03-SECRETKEY")
	h.Set("Authorization", "Bearer oauth-SECRET-token")
	h.Set("Content-Type", "application/json")
	got := HeaderSecrets(h)
	want := map[string]bool{"sk-ant-api03-SECRETKEY": true, "Bearer oauth-SECRET-token": true, "oauth-SECRET-token": true}
	for _, s := range got {
		delete(want, s)
	}
	if len(want) != 0 {
		t.Fatalf("missing header needles %v in %q", want, got)
	}
	// A sensitive key whose value is structured (custom auth headers map, token list).
	body := []byte(`{"auth":{"type":"custom","token":{"primary":"tok-PRIMARY-1","fallbacks":["tok-FALLBACK-2"]}}}`)
	vals := SecretValues(body, "application/json")
	if len(vals) != 2 {
		t.Fatalf("structured sensitive values not collected: %q", vals)
	}
	out := RedactBody([]byte(`{"error":{"message":"rejected tok-FALLBACK-2 and key sk-ant-api03-SECRETKEY"}}`), "application/json", append(vals, got...)...)
	if strings.Contains(out, "FALLBACK") || strings.Contains(out, "SECRETKEY") {
		t.Fatalf("needles not scrubbed:\n%s", out)
	}
}

// Diagnostics are always shown, so an API error (which embeds the raw response
// body) must be rendered with the same redaction as the debug log.
func TestErrorDetailRedactsAPIErrorBody(t *testing.T) {
	reqBody := `{"auth":{"type":"static_bearer","token":"tok-SECRET-999999","mcp_server_url":"https://x"}}`
	req, _ := http.NewRequest("POST", "https://api.example.test/v1/vaults/v/credentials?beta=true", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", "sk-ant-api03-SECRETKEY")
	respBody := `{"type":"error","error":{"type":"invalid_request_error","message":"token tok-SECRET-999999 rejected for key sk-ant-api03-SECRETKEY"},"access_token":"leaky"}`
	apiErr := &sdk.Error{StatusCode: 400, Request: req, Response: &http.Response{StatusCode: 400, Header: http.Header{}}}
	if RequestIDHeader != "" {
		apiErr.Response.Header.Set(RequestIDHeader, "req_123")
	}
	if err := apiErr.UnmarshalJSON([]byte(respBody)); err != nil {
		t.Fatal(err)
	}
	// Body known at the call site (create/update):
	got := flat(ErrorDetail(apiErr, []byte(reqBody)))
	for _, leaked := range []string{"tok-SECRET-999999", "SECRETKEY", "leaky"} {
		if strings.Contains(got, leaked) {
			t.Fatalf("%q survived in diagnostic: %s", leaked, got)
		}
	}
	for _, kept := range []string{"400 Bad Request", "invalid_request_error", "rejected", "/v1/vaults/v/credentials"} {
		if !strings.Contains(got, kept) {
			t.Fatalf("diagnostic lost %q: %s", kept, got)
		}
	}
	// The request id is read from the configured response header; a provider
	// generated without one shows none.
	if shown, want := strings.Contains(flat(got), "(Request-ID: req_123)"), RequestIDHeader != ""; shown != want {
		t.Fatalf("request id shown = %v, want %v (header %q): %s", shown, want, RequestIDHeader, got)
	}
	// Body not passed (read/delete): replayed from the request's GetBody.
	if got := ErrorDetail(apiErr, nil); strings.Contains(got, "tok-SECRET-999999") {
		t.Fatalf("secret survived without explicit request body: %s", got)
	}
	// A wrapped API error is still recognised; a plain error is value-scrubbed.
	if got := ErrorDetail(fmt.Errorf("create failed: %w", apiErr), []byte(reqBody)); strings.Contains(got, "SECRET") {
		t.Fatalf("wrapped: %s", got)
	}
	if got := ErrorDetail(errors.New("dial tcp: echo tok-SECRET-999999"), []byte(reqBody)); strings.Contains(got, "SECRET") {
		t.Fatalf("plain error not scrubbed: %s", got)
	}
	if ErrorDetail(nil, nil) != "" {
		t.Fatal("nil error must render empty")
	}
}

// Printable leaves ordinary text alone and re-escapes what a terminal would
// act on: control characters (C0, DEL, C1), format characters (bidirectional
// overrides, zero-width), line/paragraph separators and non-UTF-8 bytes.
// PrintableLine escapes line breaks as well.
func TestPrintable(t *testing.T) {
	plain := "tools.0.name: unknown tool \"x\" — für 名前\n\tsecond line"
	if got := Printable(plain); got != plain {
		t.Fatalf("printable text changed: %q", got)
	}
	cases := map[string]string{
		"a\x1b[2Kb":       `a\u001b[2Kb`,     // ESC (C0)
		"a\x7fb":          `a\u007fb`,        // DEL
		"a\u009b31mb":     `a\u009b31mb`,     // CSI (C1, UTF-8 encoded)
		"a\x9bb":          `a\x9bb`,          // CSI as a bare byte: not UTF-8
		"a\rb":            `a\u000db`,        // CR would overprint the line
		"a\u202eb\u2066c": `a\u202eb\u2066c`, // bidi override / isolate (Cf)
		"a\u200bb\ufeff":  `a\u200bb\ufeff`,  // zero-width (Cf)
		"a\u2028b\u2029":  `a\u2028b\u2029`,  // line / paragraph separator
		"a\U000e0041b":    `a\U000e0041b`,    // tag character (Cf beyond the BMP)
	}
	for in, want := range cases {
		if got := Printable(in); got != want {
			t.Errorf("Printable(%q) = %q, want %q", in, got, want)
		}
		if got := Printable(Printable(in)); got != want {
			t.Errorf("Printable is not idempotent on %q: %q", in, got)
		}
	}
	if got := PrintableLine("a\nb\tc"); got != `a\u000ab`+"\tc" {
		t.Fatalf("PrintableLine: %q", got)
	}
	// The CR of a CRLF pair is dropped where line breaks are kept, escaped
	// where they are not; a lone CR is always escaped (it returns the cursor
	// to the margin).
	if got := Printable("a\r\nb\rc"); got != "a\nb"+`\u000dc` {
		t.Fatalf("Printable CRLF: %q", got)
	}
	if got := PrintableLine("a\r\nb"); got != `a\u000d\u000ab` {
		t.Fatalf("PrintableLine CRLF: %q", got)
	}
	// A token additionally has no white space to wrap at, no "[" to open
	// colour markup, and a bounded width — counted in display columns, so
	// double-width characters cannot stretch it past the cap.
	if got := PrintableToken("a b\tc[red]d\u00a0e\u3000f", 64); got != `a\u0020b\u0009c\u005bred]d\u00a0e\u3000f` {
		t.Fatalf("PrintableToken: %q", got)
	}
	if got := PrintableToken(strings.Repeat("x", 70), 64); got != strings.Repeat("x", 62)+"…" {
		t.Fatalf("PrintableToken cap: %q", got)
	}
	if got := PrintableToken(strings.Repeat("\u6f22", 70), 64); got != strings.Repeat("\u6f22", 31)+"…" {
		t.Fatalf("PrintableToken must cap wide characters by column: %q", got)
	}
	if got := PrintableToken("abc"+strings.Repeat(" ", 20), 12); got != `abc\u0020…` {
		t.Fatalf("the cap must not cut an escape in two: %q", got)
	}
	if got := PrintableToken("req_011CExampleRequestId0000", 64); got != "req_011CExampleRequestId0000" {
		t.Fatalf("a plain token must pass unchanged: %q", got)
	}
}

// IndentBlock sets every line in from the margin and keeps each within the
// block width by display columns: tabs count expanded, long leading space does
// not excuse the first word, space-free runs are split.
func TestIndentBlock(t *testing.T) {
	cols := func(s string) int {
		n := 0
		for _, r := range s {
			if r < 0x80 {
				n++
			} else {
				n += 2
			}
		}
		return n
	}
	cases := map[string]string{
		"tabs":         "a\tb\tc\td\te\tf\tg\th\ti\tj request id: req_FORGED",
		"long lead":    strings.Repeat(" ", 60) + strings.Repeat("x", 70),
		"wide run":     "x" + strings.Repeat("\u2800", 60) + strings.Repeat("\u3164", 30) + "tail",
		"plain":        "short line",
		"two lines":    "first\nsecond " + strings.Repeat("word ", 40),
		"crlf":         "a\r\nb",
		"control text": "x\x1b[2Ky",
	}
	for label, in := range cases {
		out := IndentBlock(in)
		for _, line := range strings.Split(out, "\n") {
			if line == "" {
				continue
			}
			if !strings.HasPrefix(line, "  ") {
				t.Errorf("%s: line not indented: %q", label, line)
			}
			if strings.ContainsAny(line, "\t\r\x1b") {
				t.Errorf("%s: raw tab/CR/ESC survives: %q", label, line)
			}
			if n := cols(line); n > 2+72 {
				t.Errorf("%s: line is %d columns: %q", label, n, line)
			}
		}
		if strings.Join(strings.Fields(out), "") != strings.Join(strings.Fields(Printable(strings.ReplaceAll(in, "\t", " "))), "") {
			t.Errorf("%s: text lost or reordered:\n%s", label, out)
		}
	}
	if IndentBlock("short line") != "  short line" || IndentBlock("a\n\nb") != "  a\n\n  b" {
		t.Fatalf("unexpected layout: %q / %q", IndentBlock("short line"), IndentBlock("a\n\nb"))
	}
}

// The two links are the ones in the API's hints about a new workspace's
// encryption key.
func TestIndentBlockSplitsAWideWordUnlessItIsADocsLink(t *testing.T) {
	useDocsLinkPrefixes(t, "https://platform.claude.com/docs/")
	const link73 = "https://platform.claude.com/docs/en/manage-claude/cmek-aws-kms-workspaces"
	const link88 = link73 + "#compartment-id"
	otherURL100 := "https://gw.example.net/" + strings.Repeat("x", 77)
	cases := map[string]struct{ text, wantLine string }{
		"docs_link_of_73_columns": {
			"If the key policy limits which workspaces can use the key, create the " +
				"workspace without the key, add its compartment ID to the key policy, and then " +
				"attach the key: " + link73,
			"  " + link73,
		},
		"docs_link_of_88_columns": {
			"Once the workspace exists, you can limit that key to it: " + link88,
			"  " + link88,
		},
		"docs_link_before_a_comma": {
			"See " + link88 + ", then retry.",
			"  " + link88 + ",",
		},
		"other_url_of_100_columns": {
			"See " + otherURL100 + ", then retry.",
			"  " + otherURL100[:72],
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := IndentBlock(c.text)

			if !slices.Contains(strings.Split(got, "\n"), c.wantLine) {
				t.Errorf("no line is %q:\n%s", c.wantLine, got)
			}
		})
	}
}

// Whatever answers the request chooses much of an error's text — the body,
// the Request-ID header, a transport error's message — and none of it may
// reach the terminal able to drive it.
func TestErrorDetailIsPrintable(t *testing.T) {
	req, _ := http.NewRequest("GET", "https://api.example.test/v1/agents/a", nil)
	apiErr := &sdk.Error{StatusCode: 502, Request: req, Response: &http.Response{StatusCode: 502, Header: http.Header{}}}
	if RequestIDHeader != "" {
		apiErr.Response.Header.Set(RequestIDHeader, "req\x9b2J\u202e\nsecond")
	}
	// U+009B survives JSON re-encoding as a raw character; \u001b would not.
	if err := apiErr.UnmarshalJSON([]byte("{\"error\":{\"type\":\"e\",\"message\":\"bad\u009bgateway\"}}")); err != nil {
		t.Fatal(err)
	}
	transport := &url.Error{Op: "Get", URL: "https://api.example.test/v1/agents/a", Err: errors.New("proxy said\x1b]0;pwned\x07 no")}
	for name, err := range map[string]error{"api": apiErr, "transport": transport, "plain": errors.New("x\x1b[1Ay")} {
		got := ErrorDetail(err, nil)
		if strings.ContainsAny(got, "\x1b\x07\u009b\u202e") || strings.Contains(got, "\x9b") {
			t.Errorf("%s: raw control characters in %q", name, got)
		}
	}
	// The id is read off the configured response header; a provider generated
	// without one shows none.
	if got := flat(ErrorDetail(apiErr, nil)); RequestIDHeader != "" && !strings.Contains(got, `(Request-ID: req\x9b2J\u202e\u000asecond)`) {
		t.Errorf("request id should be shown escaped as one token: %q", got)
	}
	// Whatever branch renders it, the detail is an indented block: text the
	// far end chose — line breaks, space padding a renderer would re-wrap at
	// — can never start a line at the margin of the diagnostic.
	multi := &url.Error{Op: "Post", URL: "https://api.example.test/v1/agents", Err: errors.New("proxy refused\nrequest id: req_FORGED" + strings.Repeat(" ", 300) + "POST https://elsewhere.example/v1/x")}
	for name, err := range map[string]error{"api": apiErr, "transport": multi, "plain": errors.New("a\nrequest id: req_FORGED")} {
		for _, line := range strings.Split(ErrorDetail(err, nil), "\n") {
			if line != "" && !strings.HasPrefix(line, "  ") {
				t.Errorf("%s: detail line at the margin: %q", name, line)
			}
			if len([]rune(line)) > 2+72 {
				t.Errorf("%s: detail line wider than the block: %q", name, line)
			}
		}
	}
	// A server value shown inside provider text is scrubbed and tokenized;
	// the secret is replaced after escaping, so the marker this package writes
	// keeps its bracket while a server that sends the marker's text does not,
	// and whatever is glued to a replaced secret goes with it.
	if got := RedactedToken("x [REDACTED] [red]", nil, 64); got != `x\u0020\u005bREDACTED]\u0020\u005bred]` {
		t.Errorf("RedactedToken must escape a server-sent marker: %q", got)
	}
	if got := RedactedToken("v2 tok-SECRET-424242XYZ tail", []string{"tok-SECRET-424242"}, 64); got != `v2\u0020[REDACTED]\u0020tail` {
		t.Errorf("RedactedToken must replace the secret and swallow its glued tail: %q", got)
	}
	// URL-shaped content never prints past its scheme, as in a body — a
	// bracketed IPv6 host under a custom scheme included.
	for _, in := range []string{
		"req_1 via https://user:hunter2-PW@gw.example.test/x?api_key=qk-SECRET-123456",
		"req_1 via mcp://[::1]/hunter2-PW/x?api_key=qk-SECRET-123456#frag",
		`wss:\\gw.example.test\hunter2-PW?k=qk-SECRET-123456`,
	} {
		if got := RedactedToken(in, nil, 80); strings.Contains(got, "hunter2") || strings.Contains(got, "SECRET") || strings.Contains(got, "gw.example") || strings.Contains(got, "::1") || !strings.Contains(got, `://…#`) && !strings.Contains(got, `:\\…#`) {
			t.Errorf("RedactedToken must reduce %q to its scheme and tag: %q", in, got)
		}
	}
	// Needles are matched on the raw value, so a secret that runs into a
	// server-sent copy of the marker text is still caught; and a URL whose host
	// begins with something that gets escaped is still reduced to its scheme.
	if got := RedactedToken("abcdef-SECRET-[REDACTED] x", []string{"abcdef-SECRET-[REDACT"}, 80); strings.Contains(got, "SECRET") {
		t.Errorf("RedactedToken must match needles before any rewriting: %q", got)
	}
	if got := RedactedToken("foo://\u200bgw.example.test/hunter2-PW", nil, 80); strings.Contains(got, "hunter2") || strings.Contains(got, "gw.example") {
		t.Errorf("RedactedToken must reduce a URL with an odd first host character: %q", got)
	}
	// A value that is URL-shaped as a whole is tagged whole, raw space and all,
	// and a glued tail runs through an NBSP as it does in a body string.
	if got := RedactedToken("https://gw.example.test/auth?key=pa rt2ofSecret", nil, 80); got == "" || strings.Contains(got, "rt2ofSecret") || strings.Contains(got, "gw.example") {
		t.Errorf("RedactedToken must tag a URL-shaped value whole: %q", got)
	}
	if got := RedactedToken("v tok-SECRET-424242\u00a0continuation next", []string{"tok-SECRET-424242"}, 80); got != `v\u0020[REDACTED]\u0020next` {
		t.Errorf("RedactedToken glued tail must run through an NBSP: %q", got)
	}
	// A needle that opens a scheme-shaped value takes its glued continuation
	// with it, in a token and in a body string alike.
	if got := RedactedToken("tok-SECRET-424242-def456xyz://x", []string{"tok-SECRET-424242"}, 80); strings.Contains(got, "def456") {
		t.Errorf("RedactedToken must swallow the tail glued to a needle in a scheme: %q", got)
	}
	if got := RedactBody([]byte(`{"u":"tok-SECRET-424242-def456xyz://x"}`), "application/json", "tok-SECRET-424242"); strings.Contains(got, "def456") {
		t.Errorf("RedactBody must swallow the tail glued to a needle in a scheme: %s", got)
	}
	// The same on the URL renderings: a needle that heads a longer token in
	// the failed request's path takes its continuation with it.
	uerr := &url.Error{Op: "Get", URL: "https://api.example.test/v1/skills/tok-SECRET-424242-def456xyz/versions", Err: errors.New("boom")}
	if got := ErrorDetail(fmt.Errorf("w: %w", uerr), []byte(`{"access_token":"tok-SECRET-424242"}`)); strings.Contains(got, "def456") {
		t.Errorf("transport URL must lose the tail glued to a needle: %s", got)
	}
	greq, _ := http.NewRequest("GET", "https://api.example.test/v1/skills/tok-SECRET-424242-def456xyz/versions", nil)
	if got := RedactedErrorURL(&sdk.Error{Request: greq, StatusCode: 404}, []string{"tok-SECRET-424242"}); strings.Contains(got, "def456") {
		t.Errorf("API error URL must lose the tail glued to a needle: %s", got)
	}
	// Blank-looking glyphs cannot pass for spacing inside a token.
	if got := PrintableToken("rate\u2800request\u3164id\ufe0f:", 64); got != `rate\u2800request\u3164id\ufe0f:` {
		t.Errorf("PrintableToken must escape blank glyphs: %q", got)
	}
	// The cap counts columns and never cuts a marker in two.
	if got := RedactedToken(strings.Repeat("z", 56)+"tok-SECRET-424242", []string{"tok-SECRET-424242"}, 60); got != strings.Repeat("z", 56)+"…" {
		t.Errorf("RedactedToken cap inside marker: %q", got)
	}
}

// Keys are a string position too: a secret used as an object key (free-form
// bag, error body keyed by the rejected credential) is scrubbed like a value.
func TestSecretsInKeyPositionAreScrubbed(t *testing.T) {
	secrets := []string{"tok-SECRET-424242"}
	out := RedactBody([]byte(`{"errors":{"tok-SECRET-424242":"revoked"},"metadata":{"tok-SECRET-424242":"x","team":"platform"}}`), "application/json", secrets...)
	if strings.Contains(out, "SECRET") {
		t.Fatalf("secret in key position survived:\n%s", out)
	}
	if !strings.Contains(out, `"team":"platform"`) || !strings.Contains(out, "revoked") {
		t.Fatalf("unrelated keys/values must survive:\n%s", out)
	}
}

func multipartFixture(t *testing.T) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("display_title", "docs skill")
	_ = w.WriteField("auth.token", "tok-SECRET-mp-111111") // nested field, sensitive leaf
	_ = w.WriteField("headers[access_token]", "at-SECRET-mp-222222")
	fw, _ := w.CreateFormFile("files[]", "SKILL.md")
	_, _ = fw.Write([]byte("# skill\ntoken: not-a-needle-because-file-part"))
	_ = w.Close()
	return buf.Bytes(), w.FormDataContentType()
}

// Multipart request bodies (file uploads) yield needles too: non-file form
// fields whose leaf name is sensitive, by declared content type or by sniffing.
func TestMultipartBodiesYieldNeedles(t *testing.T) {
	body, ct := multipartFixture(t)
	for _, contentType := range []string{ct, ""} {
		got := SecretValues(body, contentType)
		want := map[string]bool{"tok-SECRET-mp-111111": true, "at-SECRET-mp-222222": true}
		for _, s := range got {
			delete(want, s)
		}
		if len(want) != 0 || len(got) != 2 {
			t.Fatalf("content-type %q: needles %q, missing %v", contentType, got, want)
		}
	}
	for in, want := range map[string]string{"auth.token": "token", "auth[token]": "token", "tokens.0": "tokens", "tokens[]": "tokens", "a.b.client_secret": "client_secret", "plain": "plain"} {
		if got := leafFieldName(in); got != want {
			t.Errorf("leafFieldName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Through the transport: a multipart upload is summarized (never printed), its
// secrets still scrub the response; through ErrorDetail: the failed request's
// own multipart body supplies the needles.
func TestMultipartSecretsScrubResponseLogAndDiagnostics(t *testing.T) {
	body, ct := multipartFixture(t)
	echo := `{"error":{"message":"rejected tok-SECRET-mp-111111 / at-SECRET-mp-222222"}}`

	debugEnabled = true
	defer func() { debugEnabled = computeDebugEnabled(func(string) string { return "" }) }()
	var buf bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &buf)
	resp := &http.Response{Proto: "HTTP/1.1", Status: "400 Bad Request", StatusCode: 400, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(echo))}
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.example.test/v1/skills", bytes.NewReader(body))
	req.Header.Set("Content-Type", ct)
	if _, err := Transport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if b, _ := io.ReadAll(r.Body); !bytes.Equal(b, body) {
			t.Fatalf("multipart body not replayed intact")
		}
		return resp, nil
	})).RoundTrip(req); err != nil {
		t.Fatal(err)
	}
	logged := buf.String()
	if strings.Contains(logged, "SECRET") || !strings.Contains(logged, "[multipart body omitted") || !strings.Contains(logged, "rejected") {
		t.Fatalf("unexpected log:\n%s", logged)
	}

	req2, _ := http.NewRequest("POST", "https://api.example.test/v1/skills", bytes.NewReader(body))
	req2.Header.Set("Content-Type", ct)
	apiErr := &sdk.Error{StatusCode: 400, Request: req2, Response: &http.Response{StatusCode: 400}}
	if err := apiErr.UnmarshalJSON([]byte(echo)); err != nil {
		t.Fatal(err)
	}
	// Call-site bytes are the encoded multipart body (no content type in hand).
	if got := ErrorDetail(apiErr, body); strings.Contains(got, "SECRET") || !strings.Contains(got, "rejected") {
		t.Fatalf("diagnostic: %s", got)
	}
	if got := ErrorDetail(apiErr, nil); strings.Contains(got, "SECRET") {
		t.Fatalf("diagnostic via GetBody: %s", got)
	}
}

// The provider's own request URL keeps scheme/host/path but never prints
// userinfo, fragment, or any query value (the base URL is user-configured and
// may carry a gateway key under any name); all of those become needles.
func TestURLCredentialsAreRedactedAndScrubbed(t *testing.T) {
	u, _ := url.Parse("https://user:pw-SECRET-000000@api.example.test/v1/agents?gw_key=qk-SECRET-123456&limit=5&access_token=at-SECRET-777777#tok-SECRET-frag")
	got := RedactURL(u)
	if got != "https://api.example.test/v1/agents?…" {
		t.Fatalf("RedactURL: %s", got)
	}
	needles := " " + strings.Join(URLSecrets(u), " ") + " "
	for _, want := range []string{"qk-SECRET-123456", "at-SECRET-777777", "tok-SECRET-frag", "pw-SECRET-000000"} {
		if !strings.Contains(needles, " "+want+" ") {
			t.Fatalf("URLSecrets missing %q: %q", want, needles)
		}
	}
	req, _ := http.NewRequest("GET", u.String(), nil)
	apiErr := &sdk.Error{StatusCode: 403, Request: req, Response: &http.Response{StatusCode: 403}}
	_ = apiErr.UnmarshalJSON([]byte(`{"error":{"message":"key qk-SECRET-123456 is revoked"}}`))
	if detail := ErrorDetail(apiErr, nil); strings.Contains(detail, "SECRET") || !strings.Contains(detail, "revoked") {
		t.Fatalf("diagnostic: %s", detail)
	}
}

// Header values are scrubbed against the needles (a Location/WWW-Authenticate
// echo), URL-valued body strings lose their userinfo, and transport errors
// print a redacted URL.
func TestHeaderEchoUserinfoAndTransportErrors(t *testing.T) {
	h := http.Header{}
	h.Set("Location", "https://api.example.test/retry?api_key=qk-SECRET-123456")
	h.Set("Www-Authenticate", `Bearer error="invalid_token" token="oauth-SECRET-token"`)
	lines := headerLines("< ", h, []string{"qk-SECRET-123456", "oauth-SECRET-token"})
	if joined := strings.Join(lines, "\n"); strings.Contains(joined, "SECRET") {
		t.Fatalf("header echo not scrubbed:\n%s", joined)
	}

	// A URL-valued field and a credentialed URL quoted inside prose.
	body := []byte(`{"auth":{"type":"mcp_oauth","endpoint":"https://svc:hunter2-PW@mcp.example.com/mcp"},"note":"could not reach https://svc:hunter2-PW@mcp.example.com/mcp: timeout"}`)
	if !json.Valid(body) {
		t.Fatal("fixture must be valid JSON")
	}
	out := RedactBody(body, "application/json")
	if strings.Contains(out, "hunter2") || strings.Contains(out, "svc") || strings.Contains(out, "mcp.example.com") || !strings.Contains(out, "https://…#") || !strings.Contains(out, " timeout") {
		t.Fatalf("URL-valued strings / prose not reduced to logging-safe form:\n%s", out)
	}
	if needles := SecretValues(body, "application/json"); len(needles) < 2 {
		t.Fatalf("userinfo credentials should become needles, got %q", needles)
	}
	// An echo of the bare password elsewhere is scrubbed via those needles.
	if echo := RedactBody([]byte(`{"error":{"message":"password hunter2-PW rejected"}}`), "application/json", SecretValues(body, "application/json")...); strings.Contains(echo, "hunter2") {
		t.Fatalf("password echo survived: %s", echo)
	}

	transport := &url.Error{Op: "Post", URL: "https://api.example.test/v1/agents?api_key=qk-SECRET-123456", Err: errors.New("dial tcp: connection refused")}
	if got := flat(ErrorDetail(fmt.Errorf("request failed: %w", transport), nil)); strings.Contains(got, "SECRET") || !strings.Contains(got, "connection refused") {
		t.Fatalf("transport error: %s", got)
	}
}

// The userinfo strip fails closed: a credentialed URL that url.Parse rejects
// (a bare `%` in the password) is still redacted textually and its parts still
// become needles.
func TestUserinfoStripFailsClosedOnUnparseableURLs(t *testing.T) {
	raw := `{"auth":{"endpoint":"https://svc:pa%ss-SECRET@mcp.example.com/mcp?x=1"}}`
	if _, err := url.Parse("https://svc:pa%ss-SECRET@mcp.example.com/mcp"); err == nil {
		t.Fatal("fixture should be a URL url.Parse rejects")
	}
	out := RedactBody([]byte(raw), "application/json")
	if strings.Contains(out, "SECRET") || strings.Contains(out, "x=1") || strings.Contains(out, "mcp.example.com") || !strings.Contains(out, "https://…#") {
		t.Fatalf("unparseable credentialed URL not reduced:\n%s", out)
	}
	needles := SecretValues([]byte(raw), "application/json")
	echo := RedactBody([]byte(`{"error":{"message":"bad password pa%ss-SECRET"}}`), "application/json", needles...)
	if strings.Contains(echo, "SECRET") {
		t.Fatalf("password echo survived: %s (needles %q)", echo, needles)
	}
}

// Endpoint URLs never print past their scheme: everything after `://` becomes
// a per-process keyed tag, whatever the URL contains (raw `/`, `@`, `#`, `?`,
// quotes or backslashes in a password; an `@` in a query; capability paths),
// and every token of the URL becomes a scrub needle. Sentence punctuation and
// closing quotes after a URL survive.
func TestURLsNeverPrintPastTheScheme(t *testing.T) {
	cases := []string{
		"https://mcp.example.com/v1/sse?api_key=qk-SECRET-1#frag",
		"https://user:pa/ss-SECRET@host.example/x",
		"https://host.example?redirect_uri=user@app&api_key=SECRET-2222",
		`https://u:p\a'ss` + "`" + `-SECRET@host.example/p`,
		"https://svc:pa#ss-SECRET@mcp.example.com/mcp",
		"http://h:8080/x",
	}
	for _, u := range cases {
		got := logSafeURLs("see " + u + ", then retry.")
		if !strings.HasPrefix(got, "see http") || strings.Contains(got, "SECRET") || strings.Contains(got, "example") || strings.Contains(got, ":8080") || !strings.Contains(got, "://…#") || !strings.HasSuffix(got, " then retry.") {
			t.Errorf("%s -> %q", u, got)
		}
		joined := " " + strings.Join(urlSecrets(u), " ") + " "
		if strings.Contains(u, "SECRET") && !strings.Contains(joined, "SECRET") {
			t.Errorf("%s: credential tokens not collected: %q", u, joined)
		}
	}
	// Same URL, same tag within a process; different URLs, different tags.
	if logSafeURLs("https://a.example/x") == logSafeURLs("https://a.example/y") {
		t.Fatal("distinct URLs must tag differently")
	}
	if logSafeURLs("https://a.example/x") != logSafeURLs("https://a.example/x") {
		t.Fatal("one URL must tag consistently within a process")
	}
	// Trailing punctuation/quotes are dropped rather than trusted (a password may
	// end in "!!!"); the sentence stays readable enough.
	if got := logSafeURLs(`fetch "https://h.example/p?k=SECRET-3333!!" failed.`); got[:7] != `fetch "` || !strings.HasSuffix(got, " failed.") || strings.Contains(got, "SECRET") || strings.Contains(got, "!") {
		t.Fatalf("quoted URL: %q", got)
	}
}

// useDocsLinkPrefixes sets docsLinkPrefixes for the length of a test.
func useDocsLinkPrefixes(t *testing.T, prefixes ...string) {
	t.Helper()
	previous := docsLinkPrefixes
	docsLinkPrefixes = prefixes
	t.Cleanup(func() { docsLinkPrefixes = previous })
}

// shownMessage returns what the debug log and a diagnostic show of an error
// body's message.
func shownMessage(t *testing.T, message string, secrets ...string) string {
	t.Helper()
	body, err := json.Marshal(map[string]string{"message": message})
	if err != nil {
		t.Fatal(err)
	}
	var shown struct{ Message string }
	if err := json.Unmarshal([]byte(RedactBody(body, "application/json", secrets...)), &shown); err != nil {
		t.Fatal(err)
	}
	return shown.Message
}

func TestDocsLinksAreShownInFull(t *testing.T) {
	useDocsLinkPrefixes(t, "https://docs.example.com/", "https://www.example.com/docs/")
	messages := map[string]string{
		"ends_a_sentence":     "Keys are not accepted. See https://docs.example.com/en/admin-keys.",
		"before_a_semicolon":  "Refer to: https://docs.example.com/en/admin-keys; then retry.",
		"in_parentheses":      "Keys are not accepted (see https://docs.example.com/en/admin-keys).",
		"markdown_link":       "See the [guide](https://docs.example.com/en/admin-keys) first.",
		"with_an_anchor":      "See https://docs.example.com/en/admin-keys#rotate-a-key, then retry.",
		"whole_value":         "https://docs.example.com/en/admin-keys",
		"under_a_path_prefix": "See https://www.example.com/docs/admin-keys.",
	}
	for name, message := range messages {
		t.Run(name, func(t *testing.T) {
			got := shownMessage(t, message)

			if got != message {
				t.Errorf("got %q, want %q", got, message)
			}
		})
	}
}

func TestURLsThatOnlyResembleDocsLinksStayHidden(t *testing.T) {
	useDocsLinkPrefixes(t, "https://docs.example.com/", "https://www.example.com/docs/")
	const secret = "tok-SECRET-424242"
	messages := map[string]string{
		"another_host":               "See https://gw.example.net/en/admin-keys.",
		"outside_the_path_prefix":    "See https://www.example.com/settings/keys.",
		"prefix_host_as_a_subdomain": "See https://docs.example.com.evil.example.net/en/admin-keys.",
		"prefix_host_as_userinfo":    "See https://docs.example.com@evil.example.net/en/admin-keys.",
		"plain_http":                 "See http://docs.example.com/en/admin-keys.",
		"query":                      "See https://docs.example.com/en/admin-keys?key=abc123.",
		"percent_escape":             "See https://docs.example.com/en%2Fadmin-keys.",
		"port":                       "See https://docs.example.com:8443/en/admin-keys.",
		"holds_a_request_secret":     "See https://docs.example.com/en/" + secret + ".",
		"whole_value_with_a_query":   "https://docs.example.com/en/admin-keys?key=abc123",
	}
	for name, message := range messages {
		t.Run(name, func(t *testing.T) {
			got := shownMessage(t, message, secret)

			if strings.Contains(got, "example") || !strings.Contains(got, "://…#") {
				t.Errorf("%q -> %q, want nothing after the scheme but a tag", message, got)
			}
		})
	}
}

func TestWithoutDocsLinkPrefixesEveryURLIsHidden(t *testing.T) {
	useDocsLinkPrefixes(t)

	got := shownMessage(t, "See https://docs.example.com/en/admin-keys.")

	if strings.Contains(got, "example") || !strings.Contains(got, "https://…#") {
		t.Errorf("got %q, want nothing after the scheme but a tag", got)
	}
}

// Every URL in a body makes scrub needles of its parts. A docs link must not,
// or its words would be blanked wherever else the body uses them. A URL right
// after one is part of the same run of URL-like text and is treated as ever.
func TestOnlyTheDocsLinkIsSparedInARunOfURLs(t *testing.T) {
	useDocsLinkPrefixes(t, "https://docs.example.com/")
	body := []byte(`{"message":"See https://docs.example.com/en/admin-keys https://gw.example.net/hook?key=abc123 (abc123 was refused, admin-keys are fine)"}`)

	got := RedactBody(body, "application/json", SecretValues(body, "application/json")...)

	for _, kept := range []string{"See https://docs.example.com/en/admin-keys https://…#", "admin-keys are fine"} {
		if !strings.Contains(got, kept) {
			t.Errorf("lost %q: %s", kept, got)
		}
	}
	for _, hidden := range []string{"gw.example.net", "abc123"} {
		if strings.Contains(got, hidden) {
			t.Errorf("%q survived: %s", hidden, got)
		}
	}
}

func TestTextOfADocsLinkPrefixIsNoNeedle(t *testing.T) {
	useDocsLinkPrefixes(t, "https://docs.claude.com/")
	cases := map[string]struct{ needle, message, want string }{
		"part_of_a_prefix":           {"claude.com", "Sign in at claude.com first.", "Sign in at claude.com first."},
		"holds_a_part_and_more_text": {"claude.com-secret-123", "Rejected claude.com-secret-123 as a key.", "Rejected [REDACTED] as a key."},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := shownMessage(t, c.message, c.needle)

			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// shownAPIErrorBody returns what a diagnostic shows of the body of an API error
// with this message.
func shownAPIErrorBody(t *testing.T, status int, message string) string {
	t.Helper()
	return shownAPIErrorBodyForQuery(t, "", status, message)
}

// shownAPIErrorBodyForQuery is shownAPIErrorBody for a request with this query.
func shownAPIErrorBodyForQuery(t *testing.T, rawQuery string, status int, message string) string {
	t.Helper()
	req, _ := http.NewRequest("GET", "https://api.example.test/v1/things?"+rawQuery, nil)
	req.Header.Set("X-Api-Key", "sk-ant-admin01-SECRETKEY")
	apiErr := &sdk.Error{StatusCode: status, Request: req, Response: &http.Response{StatusCode: status, Header: http.Header{}}}
	if err := apiErr.UnmarshalJSON([]byte(`{"type":"error","error":{"type":"some_error","message":"` + message + `"}}`)); err != nil {
		t.Fatal(err)
	}
	return RedactedErrorBody(apiErr, APIErrorSecrets(apiErr, nil))
}

// The API's answer to an Admin API key on an endpoint that takes none.
func TestAPIErrorKeepsItsDocsLink(t *testing.T) {
	useDocsLinkPrefixes(t, "https://platform.claude.com/docs/")
	const message = "This endpoint requires an OAuth access token with the `org:admin` scope " +
		"(from `ant auth login --scope org:admin` or a workload identity " +
		"federation rule); Admin API keys are not accepted. See " +
		"https://platform.claude.com/docs/en/manage-claude/wif-admin-api."

	got := shownAPIErrorBody(t, 403, message)

	if !strings.Contains(got, message) {
		t.Errorf("lost part of %q: %s", message, got)
	}
}

// The Environments API's answer over an organization's rate limit. The host of
// its sales link is part of its docs link's host.
func TestAPIErrorKeepsItsDocsLinkBesideAURLOnTheSameDomain(t *testing.T) {
	useDocsLinkPrefixes(t, "https://docs.claude.com/")
	const message = "This request would exceed your organization's rate limit of 60 requests per minute. " +
		"For details, refer to: https://docs.claude.com/en/api/rate-limits. " +
		"You can see the response headers for current usage. " +
		"Please try again later. You may also contact sales at https://claude.com/contact-sales to discuss " +
		"your options for a rate limit increase."

	got := shownAPIErrorBody(t, 429, message)

	for _, kept := range []string{"refer to: https://docs.claude.com/en/api/rate-limits. You can see", "contact sales at https://…#"} {
		if !strings.Contains(got, kept) {
			t.Errorf("lost %q: %s", kept, got)
		}
	}
	if strings.Contains(got, "contact-sales") {
		t.Errorf("the sales link survived: %s", got)
	}
}

// The API opens its answer to a rejected list filter with the filter's name as
// it is sent.
func TestAPIErrorKeepsTheNameOfARejectedListFilter(t *testing.T) {
	cases := map[string]struct{ query, message string }{
		"bad_value":               {"roles%5B%5D=bogus", "roles[]: must be one of admin, billing, claude_code_user, developer, user for this organization type"},
		"empty_value":             {"period%5B%5D=", "period[]: must be one of daily, weekly, monthly"},
		"beside_another_argument": {"limit=20&user_ids%5B%5D=", "user_ids[]: entry is not a valid user ID"},
		"brackets_sent_unescaped": {"workspace_ids[]=", "workspace_ids[]: : workspace id must have the `wrkspc_` prefix."},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := shownAPIErrorBodyForQuery(t, c.query, 400, c.message)

			if !strings.Contains(got, c.message) {
				t.Errorf("lost part of %q: %s", c.message, got)
			}
		})
	}
}

func TestValueOfAListFilterStaysHidden(t *testing.T) {
	got := shownAPIErrorBodyForQuery(t, "roles%5B%5D=tok-SECRET-424242", 400, "roles[]: tok-SECRET-424242 is not a role")

	if want := "roles[]: [REDACTED] is not a role"; !strings.Contains(got, want) {
		t.Errorf("got %s, want %q in it", got, want)
	}
}

func TestQueryNameThatMayBeACredentialStaysHidden(t *testing.T) {
	cases := map[string]struct{ query, echoed string }{
		"no_equals_sign":                          {"gatewaykey", "gatewaykey"},
		"no_equals_sign_after_brackets":           {"gatewaykey%5B%5D", "gatewaykey[]"},
		"empty_value_without_brackets":            {"gatewaykey=", "gatewaykey"},
		"empty_value_with_text_after_brackets":    {"gateway%5B%5Dkey=", "gateway[]key"},
		"empty_value_with_brackets_alone":         {"%5B%5D=", "%5B%5D"},
		"empty_value_with_upper_case":             {"GatewayKey%5B%5D=", "GatewayKey[]"},
		"empty_value_with_digits":                 {"gatewaykey1%5B%5D=", "gatewaykey1[]"},
		"empty_value_with_brackets_escaped_twice": {"gatewaykey%255B%255D=", "gatewaykey%5B%5D"},
		"brackets_escaped_twice":                  {"gatewaykey%255B%255D=1", "gatewaykey%5B%5D"},
		"bad_escape":                              {"gatewaykey%5B%5=1", "gatewaykey%5B%5"},
		"plus_sign":                               {"gateway+key%5B%5D=1", "gateway key[]"},
		"upper_case":                              {"GatewayKey%5B%5D=1", "GatewayKey[]"},
		"digits":                                  {"gatewaykey1%5B%5D=1", "gatewaykey1[]"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := shownAPIErrorBodyForQuery(t, c.query, 400, "rejected "+c.echoed+" as a key")

			if want := "rejected [REDACTED] as a key"; !strings.Contains(got, want) {
				t.Errorf("got %s, want %q in it", got, want)
			}
		})
	}
}

func TestDebugLogKeepsOnlyTheNameOfARejectedListFilter(t *testing.T) {
	debugEnabled = true
	defer func() { debugEnabled = computeDebugEnabled(func(string) string { return "" }) }()
	var buf bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &buf)
	resp := &http.Response{
		Proto: "HTTP/1.1", StatusCode: 400,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   io.NopCloser(strings.NewReader(`{"error":{"message":"roles[]: tok-SECRET-424242 is not a role for gatewaykey"}}`)),
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.example.test/v1/things?gatewaykey&roles%5B%5D=tok-SECRET-424242", nil)
	rt := Transport(roundTripFunc(func(r *http.Request) (*http.Response, error) { return resp, nil }))

	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatal(err)
	}

	if want := "roles[]: [REDACTED] is not a role for [REDACTED]"; !strings.Contains(buf.String(), want) {
		t.Errorf("got %s, want %q in it", buf.String(), want)
	}
}

// A URL-valued field is tagged whole, so a hand-typed URL with a raw space in
// its password cannot split into a tagged half and a printed half; a secret
// that itself contains a URL is still replaced whole when echoed.
func TestWholeURLValuesAndURLBearingSecrets(t *testing.T) {
	body := []byte(`{"auth":{"endpoint":"https://svc:pa ss-SECRET@host.example/mcp?api_key=qk-SECRET-9"}}`)
	out := RedactBody(body, "application/json")
	if strings.Contains(out, "SECRET") || strings.Contains(out, "host.example") || !strings.Contains(out, `"endpoint":"https://…#`) {
		t.Fatalf("URL value with a raw space leaked:\n%s", out)
	}
	needles := SecretValues(body, "application/json")
	echo := RedactBody([]byte(`{"error":{"message":"rejected ss-SECRET@host.example and qk-SECRET-9"}}`), "application/json", needles...)
	if strings.Contains(echo, "SECRET") {
		t.Fatalf("post-space credential parts were not needles: %s (needles %q)", echo, needles)
	}
	// A sensitive-keyed secret that contains a URL plus more text.
	conn := "Endpoint=https://bus.example/;SharedAccessKey=k3y-SECRET-777 extra words"
	echo2 := RedactBody([]byte(`{"error":{"message":"bad secret: Endpoint=https://bus.example/;SharedAccessKey=k3y-SECRET-777 extra words"}}`), "application/json", conn)
	if strings.Contains(echo2, "SECRET") || strings.Contains(echo2, "extra words") {
		t.Fatalf("URL-bearing secret not replaced whole: %s", echo2)
	}
}

// Needles are applied longest first (a refresh token that embeds an access
// token is replaced whole); the printed scheme prefix of a URL value is itself
// scrubbed; scheme-relative `//host/…` values and mentions are URLs too.
func TestNeedleOrderSchemePrefixAndSchemeRelativeURLs(t *testing.T) {
	long, short := "rt-abcdef-SECRET-suffix", "abcdef-SECRET"
	if got := replaceSecrets("x "+long+" y", []string{short, long}); strings.Contains(got, "suffix") || strings.Contains(got, "SECRET") {
		t.Fatalf("shorter needle split the longer one: %q", got)
	}
	if got := RedactBody([]byte(`{"u":"tok-SECRET-999999://x"}`), "application/json", "tok-SECRET-999999"); strings.Contains(got, "SECRET") {
		t.Fatalf("scheme prefix not scrubbed: %s", got)
	}
	out := RedactBody([]byte(`{"endpoint":"//svc:pw-SECRET-1@mcp.example.com/v1?api_key=qk-SECRET-2","note":"see //h.example/p?k=qk-SECRET-3 too"}`), "application/json")
	if strings.Contains(out, "SECRET") || strings.Contains(out, "example") || !strings.Contains(out, `"endpoint":"//…#`) {
		t.Fatalf("scheme-relative URLs leaked:\n%s", out)
	}
	if got := logSafeURLs("a // comment, not a url"); got != "a // comment, not a url" {
		t.Fatalf("bare // must be untouched: %q", got)
	}
}

// Sensitive URL values yield part-needles too; a needle that prefixes a longer
// echoed URL takes the glued tail with it; single-slash schemes are URLs; and a
// transport error keeps the provider's own (redacted) request URL readable.
func TestSensitiveURLNeedlesGluedTailsAndSingleSlashSchemes(t *testing.T) {
	sensitiveKeys["endpoint_url_x"] = true
	defer delete(sensitiveKeys, "endpoint_url_x")
	req := []byte(`{"endpoint_url_x":"https://idp.example.com/token?api_key=qk-SECRET-55"}`)
	needles := SecretValues(req, "application/json")
	if joined := " " + strings.Join(needles, " ") + " "; !strings.Contains(joined, " qk-SECRET-55 ") {
		t.Fatalf("sensitive URL value did not yield part needles: %q", needles)
	}
	// Echo of just the fragment, and of the URL extended with more path/query.
	echo := RedactBody([]byte(`{"error":{"message":"invalid api_key 'qk-SECRET-55' for https://idp.example.com/token?api_key=qk-SECRET-55&client_secret=cs-SECRET-66: refused"}}`), "application/json", needles...)
	if strings.Contains(echo, "SECRET") {
		t.Fatalf("echo leaked: %s", echo)
	}
	// Tails glued to a replacement by sub-delimiters, and adjacent replacements.
	if got := scrubString("x https://idp.example.com;jsessionid=js-SECRET-1?scope=a,sc-SECRET-2 y nn-AAAAAA-1nn-AAAAAA-2tail-SECRET-3 z", []string{"https://idp.example.com", "nn-AAAAAA-1", "nn-AAAAAA-2"}); strings.Contains(got, "SECRET") {
		t.Fatalf("glued tail survived: %q", got)
	}
	// Single-slash scheme, as typed by hand.
	if got := logSafeURLs("see https:/svc:pw-SECRET@mcp.example.com/v1?api_key=qk-SECRET x"); strings.Contains(got, "SECRET") || !strings.Contains(got, "https:/…#") {
		t.Fatalf("single-slash URL leaked: %q", got)
	}
	if n := urlSecrets("https:/svc:pw-SECRET-1@h.example/p"); len(n) == 0 {
		t.Fatal("single-slash URL yielded no needles")
	}
	// Transport failure: endpoint visible (query redacted), inner error scrubbed.
	uerr := &url.Error{Op: "Post", URL: "https://api.example.com/v1/x?access_token=k-SECRET-777777", Err: errors.New("dial tcp: lookup api.example.com: no such host")}
	got := ErrorDetail(uerr, nil)
	if !strings.Contains(got, "https://api.example.com/v1/x") || strings.Contains(got, "SECRET") || !strings.Contains(got, "no such host") {
		t.Fatalf("transport error detail: %q", got)
	}
}

// The provider's request URL: a base-URL path prefix before `/v1/` (a gateway
// capability token) is hidden and needled, query names count when flag-style or
// token-length, and semicolon pairs are not lost; error bodies needle
// themselves; URL-shaped keys are tagged and needled; zero-slash and backslash
// spellings of web schemes are URLs; a prose URL runs on across spaces while
// the tokens still look URL-ish; and the larger units (userinfo, password,
// query values with delimiters inside) are whole needles.
func TestRequestURLPathPrefixKeysAndOddSpellings(t *testing.T) {
	u, _ := url.Parse("https://gw.example.com/cap-tok-SECRET-9/v1/agents?sk-gw-SECRETTOKEN-00&api_key=qk-SEC;ttl=300")
	if got := RedactURL(u); strings.Contains(got, "SECRET") || !strings.Contains(got, "https://gw.example.com/…/v1/agents") {
		t.Fatalf("RedactURL: %s", got)
	}
	if got := RedactedPath(u); got != "/…/v1/agents" {
		t.Fatalf("RedactedPath: %s", got)
	}
	needles := " " + strings.Join(URLSecrets(u), " ") + " "
	for _, want := range []string{"cap-tok-SECRET-9", "sk-gw-SECRETTOKEN-00", "qk-SEC"} {
		if !strings.Contains(needles, " "+want+" ") {
			t.Fatalf("URLSecrets missing %q in %q", want, needles)
		}
	}
	// A bodyless request whose error echoes a bare credential: the body needles itself.
	req, _ := http.NewRequest("GET", "https://api.example.test/v1/x", nil)
	apiErr := &sdk.Error{StatusCode: 403, Request: req, Response: &http.Response{StatusCode: 403}}
	_ = apiErr.UnmarshalJSON([]byte(`{"error":{"message":"invalid api_key 'qk-SECRET-55' for https://idp.example/t?api_key=qk-SECRET-55"}}`))
	if detail := ErrorDetail(apiErr, nil); strings.Contains(detail, "SECRET") {
		t.Fatalf("diagnostic leaked: %s", detail)
	}
	// URL-shaped key: tagged whole (raw space included) and its parts needled.
	body := []byte(`{"endpoints":{"https://svc:pw ss-SECRET-1@h.example/x?api_key=qk-SECRET-2":"up"}}`)
	if out := RedactBody(body, "application/json"); strings.Contains(out, "SECRET") || strings.Contains(out, "h.example") {
		t.Fatalf("URL key leaked: %s", out)
	}
	if n := " " + strings.Join(SecretValues(body, "application/json"), " ") + " "; !strings.Contains(n, " qk-SECRET-2 ") {
		t.Fatalf("URL key parts not needled: %q", n)
	}
	// Zero-slash and backslash spellings; prose URL with a raw space in its password.
	for _, in := range []string{
		`v https:host.example?api_key=qk-SECRET-3 end`,
		`v https:\\host.example\p?api_key=qk-SECRET-4 end`,
		`could not reach https://svc:pa ss-SECRET-5@mcp.example.com/mcp?k=v now`,
	} {
		if got := logSafeURLs(in); strings.Contains(got, "SECRET") || !strings.HasPrefix(got, "v ") && !strings.HasPrefix(got, "could ") {
			t.Errorf("%q -> %q", in, got)
		}
		if n := strings.Join(urlSecrets(in), " "); !strings.Contains(n, "SECRET") {
			t.Errorf("%q: no needles: %q", in, n)
		}
	}
	// Larger units are whole needles: a password with delimiters inside, +-encoded.
	n := " " + strings.Join(urlSecrets("https://u:abc&def&ghi&SECRET1+x@h.example/p"), " ") + " "
	for _, want := range []string{" abc&def&ghi&SECRET1+x ", " abc&def&ghi&SECRET1 x ", " u:abc&def&ghi&SECRET1+x "} {
		if !strings.Contains(n, want) {
			t.Fatalf("whole-unit needle %q missing: %q", want, n)
		}
	}
	// Plain "key: value" prose is not mistaken for a URL.
	if got := logSafeURLs("error: something failed: timeout"); got != "error: something failed: timeout" {
		t.Fatalf("prose mangled: %q", got)
	}
}

// A request path without the API's `/v1/` root (a redirect hop, a signed
// download URL) is untrusted as a whole; short token-like query names are
// needles while plain field names are not; and the two server-controlled
// strings outside bodies — the reason phrase and the request id — are scrubbed.
func TestRedirectPathsQueryNamesAndServerStrings(t *testing.T) {
	hop, _ := url.Parse("https://storage.example/download/cap-tok-SECRET-77/object?sig=s1g-SECRET-88&gk-ABCDEF12=1&after_id=x")
	if got := RedactedPath(hop); got != "/…" {
		t.Fatalf("untrusted path rendered: %q", got)
	}
	n := " " + strings.Join(URLSecrets(hop), " ") + " "
	for _, want := range []string{" cap-tok-SECRET-77 ", " s1g-SECRET-88 ", " gk-ABCDEF12 "} {
		if !strings.Contains(n, want) {
			t.Fatalf("needle %q missing: %q", want, n)
		}
	}
	if strings.Contains(n, " after_id ") {
		t.Fatalf("plain field name became a needle: %q", n)
	}
	own, _ := url.Parse("https://api.example.test/v1/agents/agent_123")
	if got := RedactedPath(own); got != "/v1/agents/agent_123" {
		t.Fatalf("API path mangled: %q", got)
	}
	// Request-ID echoing a credential is scrubbed in the diagnostic.
	// A provider generated without a request-id header shows no id at all.
	req, _ := http.NewRequest("POST", "https://api.example.test/v1/x", nil)
	apiErr := &sdk.Error{StatusCode: 400, Request: req, Response: &http.Response{StatusCode: 400, Header: http.Header{}}}
	if RequestIDHeader != "" {
		apiErr.Response.Header.Set(RequestIDHeader, "req-tok-SECRET-999999")
	}
	_ = apiErr.UnmarshalJSON([]byte(`{"error":{"message":"bad"}}`))
	if detail := ErrorDetail(apiErr, []byte(`{"token":"tok-SECRET-999999"}`)); strings.Contains(detail, "SECRET") {
		t.Fatalf("request id leaked: %s", detail)
	}
}

// The Go SDK's error names the address that answered, which after a redirect is
// not the base URL that holds the token.
func TestAPIErrorAfterARedirectHidesTheBaseURLsToken(t *testing.T) {
	answers := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"harborlight was refused"}}`))
	}))
	t.Cleanup(answers.Close)
	redirects := httptest.NewServer(http.RedirectHandler(answers.URL+"/v1/agents", http.StatusTemporaryRedirect))
	t.Cleanup(redirects.Close)
	client := sdk.NewClient(option.WithoutEnvironmentDefaults(), option.WithAPIKey("k"), option.WithBaseURL(redirects.URL+"/harborlight/"), option.WithMaxRetries(0))

	var out any
	err := client.Get(context.Background(), "v1/agents", nil, &out)

	if got := flat(ErrorDetail(err, nil)); strings.Contains(got, "harborlight") || !strings.Contains(got, "was refused") {
		t.Errorf("detail = %s", got)
	}
}

// A base URL whose own path holds `/v1/` (a gateway's `/v1/<account>/<gateway>/...`)
// is hidden up to the API's root, the last `/v1/`, and its segments are needles.
func TestBasePathWithItsOwnV1Segment(t *testing.T) {
	u, _ := url.Parse("https://gateway.example.com/v1/acct-SECRET-1234/gw-SECRET-5678/anthropic/v1/agents/agent_123")
	if got := RedactedPath(u); got != "/…/v1/agents/agent_123" {
		t.Fatalf("RedactedPath: %q", got)
	}
	if got := RedactURL(u); strings.Contains(got, "SECRET") || !strings.HasSuffix(got, "/…/v1/agents/agent_123") {
		t.Fatalf("RedactURL: %q", got)
	}
	needles := " " + strings.Join(URLSecrets(u), " ") + " "
	for _, want := range []string{" acct-SECRET-1234 ", " gw-SECRET-5678 "} {
		if !strings.Contains(needles, want) {
			t.Fatalf("needle %q missing: %q", want, needles)
		}
	}
}

// A request to the API root itself ends in a bare `/v1`. With a base path that
// starts with `/v1/`, the root is still that last `/v1`, not the first `/v1/`.
func TestBasePathEndingInTheAPIRoot(t *testing.T) {
	u, _ := url.Parse("https://gateway.example.com/v1/cap-tok-SECRET/anthropic/v1")
	if got := RedactedPath(u); got != "/…/v1" {
		t.Fatalf("RedactedPath: %q", got)
	}
	if got := RedactURL(u); strings.Contains(got, "SECRET") {
		t.Fatalf("RedactURL: %q", got)
	}
	if needles := " " + strings.Join(URLSecrets(u), " ") + " "; !strings.Contains(needles, " cap-tok-SECRET ") {
		t.Fatalf("needle missing: %q", needles)
	}
	for path, want := range map[string]string{"/v1": "/v1", "/v1/agents": "/v1/agents"} {
		if got := RedactedPath(&url.URL{Path: path}); got != want {
			t.Fatalf("RedactedPath(%q): %q", path, got)
		}
	}
}

type failingBody struct{ err error }

func (b failingBody) Read([]byte) (int, error) { return 0, b.err }
func (b failingBody) Close() error             { return nil }

// Server-supplied text in the debug log (header names and values, the body,
// a read error) reaches it without characters a terminal would act on.
func TestExchangeLinesArePrintable(t *testing.T) {
	unprintable := func(s string) bool {
		return strings.ContainsFunc(s, func(r rune) bool {
			return r == 0x1b || r == 0x07 || r == 0x7f || r == 0x9b || r == 0x202e
		})
	}
	header := http.Header{
		"Content-Type":  {"application/json"},
		"X-Note\x1b[2J": {"x\x1b]0;title\x07y"},
	}
	var body io.ReadCloser = io.NopCloser(strings.NewReader("{\"message\":\"a\u009b2Jb\u202ec\x7fd\"}"))
	lines, _ := exchangeLines("\n< HTTP/1.1 200 OK", "< ", header, &body, -1, nil)
	joined := strings.Join(lines, "\n")
	if unprintable(joined) {
		t.Fatalf("control characters reached the log: %q", joined)
	}
	if !strings.Contains(joined, "x-note") || !strings.Contains(joined, "message") {
		t.Fatalf("header or body missing: %q", joined)
	}

	var broken io.ReadCloser = failingBody{err: errors.New("reset\x1b[2J\nnext line")}
	lines, _ = exchangeLines("\n< HTTP/1.1 200 OK", "< ", http.Header{}, &broken, -1, nil)
	joined = strings.Join(lines, "\n")
	if unprintable(joined) || strings.Contains(joined, "\nnext line") {
		t.Fatalf("read error rendered raw: %q", joined)
	}
	if !strings.Contains(joined, "body read failed") {
		t.Fatalf("read error missing: %q", joined)
	}
}

func TestAGooglePathOnAnotherHostStaysSecret(t *testing.T) {
	u, err := url.Parse("https://proxy.example.com/v1/projects/tok-SECRET123456/locations/x/workspaces/y/invoke/v1/agents")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(URLSecrets(u), " "); !strings.Contains(got, "tok-SECRET123456") {
		t.Errorf("URLSecrets = %q", got)
	}
}

func TestGatewayHostIgnoresCaseAndATrailingDot(t *testing.T) {
	for host, want := range map[string]bool{
		"claude.googleapis.com": true, "CLAUDE.googleapis.com.": true,
		"claude.googleapis.com.example.com": false, "": false,
	} {
		if got := IsGoogleGatewayHost(host); got != want {
			t.Errorf("IsGoogleGatewayHost(%q) = %v", host, got)
		}
	}
}

func TestGoogleGatewayPathIsNotASecret(t *testing.T) {
	for _, raw := range []string{
		"https://claude.googleapis.com/v1/projects/proj/locations/global/workspaces/wrkspc_01x/invoke/v1/agents",
		"https://claude.googleapis.com/v1/projects/proj/locations/global/claudeOrganization/invoke/v1/organizations/external_keys",
	} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := URLSecrets(u); len(got) != 0 {
			t.Errorf("URLSecrets(%s) = %v", raw, got)
		}
	}
}

func TestBedrockPathIsNotASecret(t *testing.T) {
	for raw, want := range map[string][]string{
		"https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents":             nil,
		"https://bedrock.us-east-1.amazonaws.com/tok-SECRET123456/v1/agents":      {"tok-SECRET123456"},
		"https://bedrock.us-east-1.amazonaws.com.example.com/anthropic/v1/agents": {"anthropic"},
	} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := URLSecrets(u); !slices.Equal(got, want) {
			t.Errorf("URLSecrets(%s) = %v, want %v", raw, got, want)
		}
	}
}
