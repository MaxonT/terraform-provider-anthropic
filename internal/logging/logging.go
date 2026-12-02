// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package logging emits the provider's API traffic at TF_LOG=DEBUG.
//
// Debug logs routinely end up in CI output and bug reports, so nothing
// logged here may carry a credential: authentication headers are redacted,
// JSON values under secret-bearing keys are replaced, multipart bodies (file
// uploads) are summarized rather than dumped, and every body is truncated to
// a bounded size.
package logging

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// providerEnvName is the suffix Terraform uses for the per-provider log level
// variable (TF_LOG_PROVIDER_<NAME>).
const providerEnvName = "anthropic"

// RequestIDHeader is the response header under which the API returns the id it
// assigned to a request. Error diagnostics quote its value so users can report
// it; it is empty when the API declares none, and diagnostics then carry no id.
const RequestIDHeader = "request-id"

const (
	redacted = "[REDACTED]"
	// credentialProcessOutput starts the part of an AWS SDK error that holds
	// credentials. It is for an error that arrives as text: see credentialProcessDetail.
	credentialProcessOutput = "parse failed of process output: "
	// maxLoggedBody bounds each logged body; the remainder is summarized.
	maxLoggedBody = 64 << 10
)

// protocolCredentialHeaders carry credentials at the HTTP layer regardless of
// the API's own auth schemes (proxies, cookies); redacted alongside the
// spec-derived authHeaders in sensitive.go.
var protocolCredentialHeaders = map[string]bool{
	"authorization":       true,
	"proxy-authorization": true,
	// A SigV4 request carries the AWS session token in this header, and it
	// authenticates as the caller until it expires.
	"x-amz-security-token": true,
	"cookie":               true,
	"set-cookie":           true,
}

// protocolCredentialKeys carry credentials in the SDK's OAuth token requests
// and responses. The generated sensitiveKeys come only from this provider's
// resources and data sources, so they can miss these keys.
var protocolCredentialKeys = map[string]bool{
	"access_token":  true,
	"assertion":     true,
	"refresh_token": true,
}

// customHeaders holds the lower-case names of the headers set through the SDK's
// custom headers environment variable. Any of them can carry a credential, so
// their values are always redacted.
var customHeaders = customHeaderNames(os.Getenv("ANTHROPIC_CUSTOM_HEADERS"))

// customHeaderNames must split lines as the SDK does, or a header it misses is logged.
func customHeaderNames(env string) map[string]bool {
	names := map[string]bool{}
	for _, line := range strings.Split(env, "\n") {
		if name, _, ok := strings.Cut(line, ":"); ok {
			names[strings.ToLower(strings.TrimSpace(name))] = true
		}
	}
	return names
}

// Transport wraps the SDK's HTTP transport so every request the provider makes
// — resources, data sources, pagination — is logged the same way, without
// registering an SDK middleware (which would also disable the SDK's
// no-credentials guard). Logging is best-effort and never alters the outcome
// of the round trip: whatever the wrapped transport returned is what the SDK
// sees. In particular a response whose body fails to read mid-log is handed
// back as-is (the bytes read so far, then the same read error), so the SDK's
// retry logic never mistakes a logging hiccup for a lost connection and
// replays a non-idempotent request.
func Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return roundTripper{base: base}
}

type roundTripper struct{ base http.RoundTripper }

func (t roundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	enabled := Enabled()
	var secrets []string
	if enabled {
		secrets = LogRequest(req.Context(), req)
	}
	resp, err := t.base.RoundTrip(req)
	if resp != nil && enabled {
		LogResponse(req.Context(), resp, secrets)
	}
	return resp, err
}

// Enabled reports whether provider debug logging can be on. tflog exposes no
// way to ask for the effective level, so this only rules out the definite
// "off" cases (every relevant TF_LOG* variable unset or above DEBUG); anything
// unrecognized counts as enabled. It exists so plans that never log do not pay
// for buffering and redacting every request and response body.
func Enabled() bool { return debugEnabled }

var debugEnabled = computeDebugEnabled(os.Getenv)

func computeDebugEnabled(getenv func(string) string) bool {
	for _, name := range []string{"TF_LOG_PROVIDER_" + strings.ToUpper(providerEnvName), "TF_LOG_PROVIDER", "TF_LOG"} {
		v := strings.ToUpper(strings.TrimSpace(getenv(name)))
		if v == "" {
			continue
		}
		switch v {
		case "OFF", "ERROR", "WARN", "INFO":
			continue
		default: // DEBUG, TRACE, JSON, or anything unrecognized
			return true
		}
	}
	// Nothing set (Terraform's default: provider logging off), or everything
	// set was above DEBUG.
	return false
}

// LogRequest logs the request line, redacted headers and a redacted, bounded
// body. The body is restored byte-for-byte so the transport can still send it.
// It returns the request's own secret values (the values under sensitive
// keys) so the response side can scrub them too: a server error that quotes
// a submitted credential back inside a message must not reach the log.
func LogRequest(ctx context.Context, req *http.Request) []string {
	// Only the path is logged (never the query, which may carry credentials
	// under a query-based auth scheme); the query's credentials still become
	// needles for the response side.
	first := fmt.Sprintf("\n%s %s %s", req.Method, RedactedPath(req.URL), req.Proto)
	lines, secrets := exchangeLines(first, "> ", req.Header, &req.Body, req.ContentLength, URLSecrets(req.URL))
	tflog.Debug(ctx, strings.Join(lines, "\n"))
	return secrets
}

// LogResponse is LogRequest's mirror image for the response; secrets are the
// request's own sensitive values, scrubbed wherever they appear in the body.
func LogResponse(ctx context.Context, resp *http.Response, secrets []string) {
	// The reason phrase is server-controlled text: use the canonical one.
	first := fmt.Sprintf("\n< %s %d %s", resp.Proto, resp.StatusCode, http.StatusText(resp.StatusCode))
	lines, _ := exchangeLines(first, "< ", resp.Header, &resp.Body, resp.ContentLength, secrets)
	tflog.Debug(ctx, strings.Join(lines, "\n"))
}

// exchangeLines renders one side of the exchange. A multipart body (file
// upload) is summarized and never buffered; any other body is read, put back
// (with any read error re-attached so the real consumer still sees it), and
// logged redacted and truncated. It also returns the secret values found in
// this body (under sensitive keys) merged with the ones passed in.
func exchangeLines(first, prefix string, header http.Header, body *io.ReadCloser, contentLength int64, secrets []string) ([]string, []string) {
	lines := []string{first}
	secrets = append(secrets, HeaderSecrets(header)...)
	if body == nil || *body == nil || *body == http.NoBody {
		return append(lines, headerLines(prefix, header, usableSecrets(secrets))...), secrets
	}
	bodyBytes, err := io.ReadAll(*body)
	_ = (*body).Close()
	*body = &replayBody{Reader: bytes.NewReader(bodyBytes), err: err}
	// The body's own secrets become needles whatever its encoding; a multipart
	// body (file upload) is scanned for them but never printed.
	secrets = append(secrets, SecretValues(bodyBytes, header.Get("Content-Type"))...)
	lines = append(lines, headerLines(prefix, header, usableSecrets(secrets))...)
	var rendered string
	if isMultipart(header) {
		rendered = multipartSummary(contentLength)
	} else {
		rendered = RedactBody(bodyBytes, header.Get("Content-Type"), secrets...)
	}
	if err != nil {
		rendered += fmt.Sprintf("\n[body read failed after %d bytes: %s]", len(bodyBytes), PrintableLine(scrubString(err.Error(), usableSecrets(secrets))))
	}
	// A body re-encoded as JSON still holds DEL, C1 controls and format
	// characters raw: a terminal showing the log would act on them.
	return append(lines, prefix, Printable(rendered), ""), secrets
}

// replayBody hands back the bytes that were read for logging and then, if the
// original read failed, the same error the original body would have produced.
type replayBody struct {
	*bytes.Reader
	err error
}

func (b *replayBody) Read(p []byte) (int, error) {
	n, err := b.Reader.Read(p)
	if err == io.EOF && b.err != nil {
		return n, b.err
	}
	return n, err
}

func (b *replayBody) Close() error { return nil }

// RedactHeaderValue hides the value of a credential-carrying header: those
// named by the API's security schemes (authHeaders, generated), those in
// protocolCredentialHeaders and customHeaders. Everything else is logged as sent.
func RedactHeaderValue(name, value string) string {
	if isCredentialHeader(name) {
		return redacted
	}
	return value
}

func isCredentialHeader(name string) bool {
	lower := strings.ToLower(name)
	return authHeaders[lower] || protocolCredentialHeaders[lower] || customHeaders[lower]
}

// headerLines renders headers sorted, credential headers redacted by name and
// every other value scrubbed against the known secret needles (a Location or
// WWW-Authenticate header can echo a credential too). Names and values are
// server-supplied on the response side, so each is kept to one printable line.
func headerLines(prefix string, header http.Header, secrets []string) []string {
	names := make([]string, 0, len(header))
	for name := range header {
		names = append(names, name)
	}
	sort.Strings(names) // stable output; map order would shuffle every log line
	lines := make([]string, 0, len(names))
	for _, name := range names {
		for _, value := range header[name] {
			lines = append(lines, fmt.Sprintf("%s%s: %s", prefix, PrintableLine(strings.ToLower(name)), PrintableLine(scrubString(RedactHeaderValue(name, value), secrets))))
		}
	}
	return lines
}

// IsSensitiveKey reports whether a JSON object key is one the API spec marks
// sensitive (x-stainless-sensitive; sensitiveKeys is generated from it) or one
// of protocolCredentialKeys. The match is by key at any depth, so a secret is
// redacted wherever it appears — request, response, or an error body echoing
// input.
func IsSensitiveKey(key string) bool {
	return sensitiveKeys[key] || protocolCredentialKeys[key]
}

// RedactBody renders a body for logging. Only JSON that parses is ever
// printed, with the values of sensitive keys replaced at any depth and the
// result truncated. Anything else — malformed JSON, or a non-JSON body — is
// reduced to a size summary: this is an API of JSON bodies, so a body that is
// not parseable JSON is either an upload/download payload or a truncated
// error echo, and printing it verbatim could carry a credential the key-based
// redaction never saw.
//
// secrets are known secret values (the request's own, see SecretValues): any
// string value containing one of them is scrubbed too, which covers a server
// echoing a submitted credential inside an error message under an ordinary
// key. Values shorter than minSecretLen are ignored so a trivially short
// "secret" cannot blank out unrelated text.
func RedactBody(body []byte, contentType string, secrets ...string) string {
	if len(bytes.TrimSpace(body)) == 0 {
		return ""
	}
	if looksJSON(body, contentType) {
		if value, ok := parseJSON(body); ok {
			if out, err := json.Marshal(redactValue(value, usableSecrets(secrets))); err == nil {
				return truncate(out)
			}
		}
		return fmt.Sprintf("[unparseable JSON body omitted: %d bytes]", len(body))
	}
	return fmt.Sprintf("[non-JSON body omitted: %d bytes, content-type %q]", len(body), contentType)
}

// minSecretLen bounds value-based scrubbing: shorter values are not treated as
// needles (real credentials are far longer; a 1–2 character value would match
// everywhere).
const minSecretLen = 6

// SecretValues returns the string values found under sensitive keys anywhere
// in a request body — the credentials this request carries — for scrubbing out
// of whatever the server sends back. JSON bodies are walked; multipart bodies
// (file uploads) are scanned part by part, matching each form field's leaf
// name; anything else yields none.
func SecretValues(body []byte, contentType string) []string {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	if boundary := multipartBoundary(body, contentType); boundary != "" {
		return multipartSecretValues(body, boundary)
	}
	if !looksJSON(body, contentType) {
		return nil
	}
	value, ok := parseJSON(body)
	if !ok {
		return nil
	}
	var found []string
	// Every string inside a sensitive key's value counts, whether the value is
	// a bare string or a structure (an object of headers, a list of tokens).
	var collect func(any)
	collect = func(node any) {
		switch v := node.(type) {
		case string:
			// The whole value, plus — for a URL — its parts, so an echo of just
			// the credential fragment is caught too.
			found = append(found, v)
			found = append(found, urlSecrets(v)...)
		case map[string]any:
			for _, inner := range v {
				collect(inner)
			}
		case []any:
			for _, inner := range v {
				collect(inner)
			}
		}
	}
	var walk func(any)
	walk = func(node any) {
		switch v := node.(type) {
		case map[string]any:
			for key, inner := range v {
				// A URL used as a key (a bag keyed by endpoint) carries parts too.
				found = append(found, urlSecrets(key)...)
				if IsSensitiveKey(key) {
					collect(inner)
					continue
				}
				walk(inner)
			}
		case []any:
			for _, inner := range v {
				walk(inner)
			}
		case string:
			// Credentials embedded in a URL-valued field's userinfo.
			found = append(found, urlSecrets(v)...)
		}
	}
	walk(value)
	return usableSecrets(found)
}

// URLSecrets returns the possible credentials in a request URL, to scrub from
// logs: query values, query names other than a field name with a value, the
// fragment, userinfo and any non-API path, less short or docsLinkPrefixes parts.
func URLSecrets(u *url.URL) []string {
	if u == nil {
		return nil
	}
	var found []string
	// Query pairs are split by hand: url.ParseQuery silently drops pairs
	// with a semicolon or a bad escape, which must not lose a needle. Every
	// value counts, plus flag-style or token-length names — the base URL is
	// user-configured and may carry a gateway key under any name, or as one.
	for _, pair := range strings.FieldsFunc(u.RawQuery, func(r rune) bool { return r == '&' || r == ';' }) {
		name, value, hasValue := strings.Cut(pair, "=")
		addDecoded(&found, value)
		// A name counts too unless, decoded, it is a plain snake_case field
		// name, which the API's error messages quote: anything with digits,
		// capitals or dashes may itself be the credential, and so may a name
		// with no value, unless it is a list filter's empty entry (`ids[]=`).
		field, err := url.QueryUnescape(name)
		list, isList := strings.CutSuffix(field, "[]")
		emptyEntry := hasValue && isList && plainFieldName(list)
		if err != nil || !plainFieldName(field) || value == "" && !emptyEntry {
			addDecoded(&found, name)
		}
	}
	addDecoded(&found, u.Fragment)
	addDecoded(&found, u.EscapedFragment())
	if u.User != nil {
		addDecoded(&found, u.User.String())
		addDecoded(&found, u.User.Username())
		if pw, ok := u.User.Password(); ok {
			addDecoded(&found, pw)
		}
	}
	// A gateway can carry a capability token in the base URL's path, so every
	// segment before the API's own `/v1/` is treated as a secret: scrubbed from
	// messages and hidden when the URL is rendered. The Google Cloud gateway's
	// path holds no token, only words like `projects` that would otherwise be
	// blanked out of every message, and Amazon Bedrock's holds only `anthropic`.
	prefix := basePathPrefix(u.EscapedPath())
	public := (IsGoogleGatewayHost(u.Hostname()) && googleGatewayPrefix.MatchString(prefix)) ||
		(bedrockHost.MatchString(u.Hostname()) && prefix == "/anthropic")
	if !public {
		for _, seg := range strings.Split(prefix, "/") {
			addDecoded(&found, seg)
		}
	}
	return usableSecrets(found)
}

// IsGoogleGatewayHost reports whether host is the Google Cloud Claude gateway.
func IsGoogleGatewayHost(host string) bool {
	return strings.TrimSuffix(strings.ToLower(host), ".") == "claude.googleapis.com"
}

// googleGatewayPrefix matches the base path the Go SDK derives for the Google
// Cloud gateway, for both workspace and organization routes.
var googleGatewayPrefix = regexp.MustCompile(`^/?v1/projects/[^/]+/locations/[^/]+/(workspaces/[^/]+|claudeOrganization)/invoke/?$`)

// bedrockHost matches the host the Go SDK derives for Amazon Bedrock's own API.
var bedrockHost = regexp.MustCompile(`^bedrock\.[a-z0-9-]+\.amazonaws\.com$`)

// plainFieldName reports whether a query parameter name looks like one of the
// API's own field names (lowercase snake_case) rather than a token.
func plainFieldName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r == '_' || r == '[' || r == ']' || r == '.') {
			return false
		}
	}
	return true
}

// addDecoded appends s raw and, when they differ, its query- and path-decoded
// forms, so an echo in any decoding matches.
func addDecoded(found *[]string, s string) {
	if s == "" {
		return
	}
	*found = append(*found, s)
	if dec, err := url.QueryUnescape(s); err == nil && dec != s {
		*found = append(*found, dec)
	}
	if dec, err := url.PathUnescape(s); err == nil && dec != s {
		*found = append(*found, dec)
	}
}

// basePathPrefix returns the part of a request path that precedes the API's
// versioned root (`/v1/…`) — the path of the user-configured base URL — or
// the whole path when there is no such root. The root is the last `/v1`
// segment: a base URL's own path can hold one too (a gateway's
// `/v1/<account>/…`), while the API's paths after the root carry only resource
// names and ids. A path that ends in `/v1` has its root there, after any
// earlier `/v1/`.
func basePathPrefix(path string) string {
	if strings.HasSuffix(path, "/v1") {
		return path[:len(path)-len("/v1")]
	}
	if i := strings.LastIndex(path, "/v1/"); i >= 0 {
		return path[:i]
	}
	// No API root at all: not one of the provider's own calls (a redirect hop,
	// a signed download URL) — the whole path is untrusted.
	return path
}

// RedactedPath renders a request path for the debug log: a base-URL prefix
// before `/v1/` is hidden (it may be a gateway capability token).
func RedactedPath(u *url.URL) string {
	if u == nil {
		return ""
	}
	path := u.EscapedPath()
	if prefix := basePathPrefix(path); prefix != "" {
		return "/…" + path[len(prefix):]
	}
	return path
}

// RedactURL renders the provider's own request URL for logs and diagnostics:
// scheme, host and the API path stay readable (a connectivity failure is
// useless without the endpoint); userinfo, fragment, the whole query and any
// base-URL path prefix are dropped — the base URL is user-configured and may
// carry a gateway credential in any of those positions, under any name.
func RedactURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	clean := url.URL{Scheme: u.Scheme, Host: u.Host, Path: "", RawPath: ""}
	out := clean.String() + RedactedPath(u)
	if u.RawQuery != "" {
		out += "?…"
	}
	return out
}

// HeaderSecrets returns the credential values a header set carries (the same
// headers RedactHeaderValue hides), including the bare token of a
// `Bearer <token>` value, so a server echoing them back is scrubbed too.
func HeaderSecrets(header http.Header) []string {
	var found []string
	for name, values := range header {
		if !isCredentialHeader(name) {
			continue
		}
		for _, v := range values {
			found = append(found, v)
			if scheme, token, ok := strings.Cut(v, " "); ok && strings.EqualFold(scheme, "Bearer") {
				found = append(found, token)
			}
		}
	}
	return usableSecrets(found)
}

// multipartBoundary returns the boundary of a multipart body: from the content
// type when it says multipart, else sniffed from a body that opens with a
// boundary line (a call site may hold the encoded bytes without the header).
func multipartBoundary(body []byte, contentType string) string {
	if contentType != "" {
		mediaType, params, err := mime.ParseMediaType(contentType)
		if err == nil && strings.HasPrefix(mediaType, "multipart/") {
			return params["boundary"]
		}
		return "" // a declared, non-multipart type
	}
	// No content type (a call site holding encoded bytes): a multipart body
	// opens with its boundary line.
	trimmed := bytes.TrimLeft(body, "\r\n")
	if !bytes.HasPrefix(trimmed, []byte("--")) {
		return ""
	}
	line, _, ok := bytes.Cut(trimmed[2:], []byte("\n"))
	if !ok {
		return ""
	}
	if b := strings.TrimSpace(string(line)); b != "" && len(b) <= 70 {
		return b
	}
	return ""
}

// multipartSecretValues collects the values of non-file form fields whose leaf
// name (the last dot/bracket path segment, e.g. `auth.token` → `token`) is a
// sensitive key. Every part is visited and read whole — the body is already
// in memory, so there is no bound that could silently skip a credential; file
// parts are skipped.
func multipartSecretValues(body []byte, boundary string) []string {
	var found []string
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := reader.NextPart()
		if err != nil {
			break
		}
		if part.FileName() == "" && IsSensitiveKey(leafFieldName(part.FormName())) {
			if v, err := io.ReadAll(part); err == nil {
				found = append(found, string(v))
			}
		}
		_ = part.Close()
	}
	return usableSecrets(found)
}

// leafFieldName reduces a form field path (`auth.token`, `auth[token]`,
// `tokens.0`, `tokens[]`) to its last named segment.
func leafFieldName(name string) string {
	fields := strings.FieldsFunc(name, func(r rune) bool { return r == '.' || r == '[' || r == ']' })
	for i := len(fields) - 1; i >= 0; i-- {
		if strings.Trim(fields[i], "0123456789") != "" {
			return fields[i]
		}
	}
	return name
}

// ErrorDetail renders err for a Terraform diagnostic — which is always shown,
// unlike the debug log — with the same redaction the log gets. An API error
// embeds the raw response body; it is re-rendered with sensitive keys
// redacted and the failed request's own credentials (headers and body, when
// the body can be replayed) scrubbed out of every string. Any other error is
// value-scrubbed against requestBody's secrets. The result is an IndentBlock:
// much of it is text the server (or whatever answered) chose, so it is shown
// set in from the margin where the renderer neither re-wraps it nor reads
// markup in it, and nothing in it can pose as a line of the provider's own.
func ErrorDetail(err error, requestBody []byte) string {
	if err == nil {
		return ""
	}
	return IndentBlock(errorDetail(err, requestBody))
}

func errorDetail(err error, requestBody []byte) string {
	// The call site's bytes may be JSON or an encoded multipart body; the
	// content type is inferred (SecretValues sniffs a multipart boundary).
	secrets := SecretValues(requestBody, "")
	if detail, ok := credentialProcessDetail(err); ok {
		return scrubString(detail, usableSecrets(secrets))
	}
	var apiErr *sdk.Error
	if errors.As(err, &apiErr) && apiErr.Response != nil {
		apiSecrets := APIErrorSecrets(apiErr, requestBody)
		status := fmt.Sprintf("%d %s", apiErr.StatusCode, http.StatusText(apiErr.StatusCode))
		if apiErr.Request != nil {
			status = fmt.Sprintf("%s %q: %s", apiErr.Request.Method, RedactedErrorURL(apiErr, apiSecrets), status)
		}
		if id := RedactedRequestID(apiErr, apiSecrets); id != "" {
			status += fmt.Sprintf(" (Request-ID: %s)", id)
		}
		return status + " " + RedactedErrorBody(apiErr, apiSecrets)
	}
	// A transport failure (*url.Error) prints the full request URL, query
	// included: rebuild it around the redacted URL and take the query's
	// credentials as needles for the wrapped message.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		if u, perr := url.Parse(urlErr.URL); perr == nil {
			secrets = append(secrets, URLSecrets(u)...)
			// The provider's own request URL (credentials redacted) stays
			// readable — a DNS/TLS/connection failure is useless without the
			// endpoint — so only the wrapped error goes through the scrubber.
			inner := ""
			if urlErr.Err != nil {
				inner = scrubString(urlErr.Err.Error(), usableSecrets(secrets))
			}
			return fmt.Sprintf("%s %q: %s", urlErr.Op, replaceSecrets(RedactURL(u), secrets), inner)
		}
	}
	return scrubString(err.Error(), usableSecrets(secrets))
}

// APIErrorSecrets returns the scrub needles for an API error response: the
// credentials the failed request carried — its headers, its URL, and its body
// when it can be replayed (else requestBody, JSON or multipart, sniffed) — plus
// the sensitive values of the error body itself, so a credential the server
// echoes bare is caught even on a bodyless GET or DELETE.
func APIErrorSecrets(apiErr *sdk.Error, requestBody []byte) []string {
	secrets := SecretValues(requestBody, "")
	if req := apiErr.Request; req != nil {
		secrets = append(secrets, HeaderSecrets(req.Header)...)
		secrets = append(secrets, URLSecrets(req.URL)...)
		if req.GetBody != nil {
			if rc, gerr := req.GetBody(); gerr == nil {
				if b, rerr := io.ReadAll(rc); rerr == nil {
					secrets = append(secrets, SecretValues(b, req.Header.Get("Content-Type"))...)
				}
				_ = rc.Close()
			}
		}
	}
	// That request has the headers it was built with and the address that
	// answered. A platform's client adds its credential later, and a redirect
	// leaves a base URL's token behind, so every request sent is searched too.
	for res := apiErr.Response; res != nil && res.Request != nil; res = res.Request.Response {
		secrets = append(secrets, HeaderSecrets(res.Request.Header)...)
		secrets = append(secrets, URLSecrets(res.Request.URL)...)
	}
	return append(secrets, SecretValues([]byte(apiErr.RawJSON()), "application/json")...)
}

// RedactedErrorBody renders an API error's response body the way ErrorDetail
// does — sensitive keys redacted, secrets scrubbed out of every string — for
// callers that lay the diagnostic out themselves.
func RedactedErrorBody(apiErr *sdk.Error, secrets []string) string {
	return RedactBody([]byte(apiErr.RawJSON()), "application/json", secrets...)
}

// RedactedRequestID renders the id the API assigned to the failed request for
// a diagnostic: the response's RequestIDHeader (an unset header name finds
// nothing), as a RedactedToken since it is server-controlled (real ids are
// ~30 characters; the cap keeps the line it sits on within any renderer's wrap
// width). Empty when the error carries no response or the header is absent.
func RedactedRequestID(apiErr *sdk.Error, secrets []string) string {
	if apiErr.Response == nil {
		return ""
	}
	id := apiErr.Response.Header.Get(RequestIDHeader)
	if id == "" {
		return ""
	}
	return RedactedToken(id, secrets, 60)
}

// RedactedToken renders one server-supplied value — a header, an id, a
// version — for a place inside the provider's own text, as a PrintableToken
// of at most maxColumns scrubbed the way a body string is (redactValue's rule
// for a string): a value that is URL-shaped as a whole is reduced to its scheme
// and a tag outright, here even a docs link; anything else has, on the raw
// text, the request's secrets replaced (with whatever is glued to a
// replacement) and anything URL-shaped in it but a docs link reduced likewise.
// Replacements are made with a sentinel chosen so that it does not occur in the
// value, and become the marker only after everything around them — including
// any "[" the server sent, its own copies of the marker text among them — has
// been escaped: the only raw "[" a token can carry is a redaction this package
// made.
func RedactedToken(value string, secrets []string, maxColumns int) string {
	sentinel := "\x00redacted\x00"
	for strings.Contains(value, sentinel) {
		sentinel += "\x00"
	}
	var s string
	if trimmed := strings.TrimSpace(value); schemeEnd(trimmed) > 0 {
		// The scheme is printed, so it gets the needle scrub too.
		s = replaceSecretsWith(trimmed[:schemeEnd(trimmed)], secrets, sentinel) + "…#" + urlTag(trimmed)
	} else {
		s = replaceSecretsWith(value, secrets, sentinel)
		s = logSafeURLs(s)
		s = replaceSecretsWith(s, secrets, sentinel)
	}
	parts := strings.Split(s, sentinel)
	for i := range parts {
		parts[i] = escapeUnprintable(parts[i], oneToken)
	}
	return capColumns(strings.Join(parts, redacted), maxColumns)
}

// Printable re-escapes everything in s that a terminal would act on rather
// than draw, so text a server supplies — an error message, a header, a field
// echoed into a diagnostic — cannot move the cursor, erase lines, set the
// window title, or visually reorder and hide what surrounds it: control
// characters (C0, DEL and C1), Unicode format characters (bidirectional
// overrides and isolates, zero-width characters), the line and paragraph
// separators, and bytes that are not UTF-8 at all (a lone 0x9B is a Control
// Sequence Introducer to an 8-bit terminal). Newlines and tabs stay and the
// carriage return of a CRLF pair is dropped; see PrintableLine, PrintableToken
// and IndentBlock for text that must not span lines, wrap, or reach the margin.
func Printable(s string) string {
	return escapeUnprintable(s, keepLineBreaks)
}

// PrintableLine is Printable for text shown as part of a single line: line
// breaks are escaped too, so the text cannot open lines of its own that read
// like the provider's.
func PrintableLine(s string) string {
	return escapeUnprintable(s, oneLine)
}

// PrintableToken is PrintableLine for a value shown inside one of the
// provider's own lines — a request id, an error type, a version: white space
// is escaped as well, so a renderer that word-wraps the line finds no break
// point inside the value (padding cannot push a tail onto a fresh line at the
// margin); "[" is escaped so the value cannot form the colour markup some
// renderers interpret; and the value is cut to maxColumns display columns with
// an ellipsis, so the line stays within a renderer's wrap width even when the
// value is made of double-width characters.
func PrintableToken(s string, maxColumns int) string {
	return capColumns(escapeUnprintable(s, oneToken), maxColumns)
}

// IndentBlock lays server-supplied text out as a block set in two spaces from
// the margin: Printable, tabs expanded, each line wrapped to blockWidth display
// columns (a run with no white space is split, except a docs link), every
// part indented. Terraform prints detail lines that start with a space verbatim
// — no re-wrapping, no colour markup — so nothing in the block can end up at the
// margin, where the provider's own statements are, and an 80-column viewer has
// nothing to hard-wrap there either but the end of a long docs link.
func IndentBlock(s string) string {
	var b strings.Builder
	for i, line := range strings.Split(Printable(s), "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		for j, part := range wrapLine(strings.ReplaceAll(line, "\t", tabSpaces), blockWidth) {
			if j > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(blockIndent + part)
		}
	}
	return b.String()
}

const (
	blockIndent = "  "
	blockWidth  = 72
	// maxLead bounds the indentation a wrapped line keeps from the original.
	maxLead   = 24
	tabSpaces = "        "
)

// wrapLine breaks a tab-free line at white space into parts no wider than
// width columns; a word that does not fit is split across parts, so the only
// part that can exceed the width is a docs link, alone on it. The line's own
// leading spaces (up to maxLead) stay on the first part; an empty line yields no
// parts.
func wrapLine(line string, width int) []string {
	if line == "" {
		return nil
	}
	if Columns(line) <= width {
		return []string{line}
	}
	lead := line[:len(line)-len(strings.TrimLeft(line, " "))]
	if len(lead) > maxLead {
		lead = lead[:maxLead]
	}
	var parts []string
	cur, curCols, first := lead, len(lead), true
	for _, word := range strings.Fields(line) {
		for _, piece := range splitWord(word, width-len(lead)) {
			n := Columns(piece)
			if !first && curCols+1+n > width {
				parts = append(parts, cur)
				cur, curCols, first = "", 0, true
			}
			if !first {
				cur += " "
				curCols++
			}
			cur += piece
			curCols += n
			first = false
		}
	}
	return append(parts, cur)
}

// splitWord cuts a word wider than width columns into pieces that fit. A docs
// link, with any punctuation after it, stays whole: a link cut in two can't be
// followed.
func splitWord(word string, width int) []string {
	if Columns(word) <= width {
		return []string{word}
	}
	if _, _, rest, ok := splitDocsLink(word); ok && rest == "" {
		return []string{word}
	}
	var pieces []string
	start, cols := 0, 0
	for i, r := range word {
		w := runeColumns(r)
		if cols+w > width && i > start {
			pieces = append(pieces, word[start:i])
			start, cols = i, 0
		}
		cols += w
	}
	return append(pieces, word[start:])
}

// Columns estimates the display width of s: one column per ASCII character
// (eight for a tab), two for anything else — wide scripts and emoji are two,
// the rest is an overestimate, which only wraps or truncates a little early.
func Columns(s string) int {
	n := 0
	for _, r := range s {
		n += runeColumns(r)
	}
	return n
}

func runeColumns(r rune) int {
	switch {
	case r == '\t':
		return 8
	case r < utf8.RuneSelf:
		return 1
	default:
		return 2
	}
}

// capColumns cuts s to at most maxColumns display columns including the
// ellipsis that marks the cut; a cut never falls inside a redaction marker.
func capColumns(s string, maxColumns int) string {
	if Columns(s) <= maxColumns {
		return s
	}
	budget := maxColumns - Columns("…")
	cols := 0
	for i, r := range s {
		cols += runeColumns(r)
		if cols > budget {
			cut := i
			if at := strings.LastIndex(s[:cut], redacted[:1]); at >= 0 && at+len(redacted) > cut && strings.HasPrefix(s[at:], redacted) {
				cut = at // never inside a redaction marker
			} else if at := strings.LastIndexByte(s[:cut], '\\'); at >= 0 && incompleteEscape.MatchString(s[at:cut]) {
				cut = at // nor inside an escape this package wrote
			}
			return s[:cut] + "…"
		}
	}
	return s
}

// incompleteEscape matches a \uXXXX, \UXXXXXXXX or \xXX escape cut short.
var incompleteEscape = regexp.MustCompile(`^\\(?:u[0-9a-f]{0,3}|U[0-9a-f]{0,7}|x[0-9a-f]?)?$`)

type escapeMode int

const (
	keepLineBreaks escapeMode = iota
	oneLine
	oneToken
)

func escapeUnprintable(s string, mode escapeMode) string {
	// Fast path: most text needs nothing.
	clean := true
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if mustEscape(r, size, mode) {
			clean = false
			break
		}
		i += size
	}
	if clean {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 16)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, "\\x%02x", s[i])
		case r == '\r' && mode == keepLineBreaks && i+1 < len(s) && s[i+1] == '\n':
			// The CR of a CRLF pair adds nothing once printed; a lone CR
			// (cursor back to the margin) is escaped like any control.
		case mustEscape(r, size, mode):
			if r <= 0xFFFF {
				fmt.Fprintf(&b, "\\u%04x", r)
			} else {
				fmt.Fprintf(&b, "\\U%08x", r)
			}
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// mustEscape reports whether a decoded rune has to be shown as an escape in
// the given mode (an invalid byte decodes as RuneError of size 1).
func mustEscape(r rune, size int, mode escapeMode) bool {
	if r == utf8.RuneError && size == 1 {
		return true
	}
	token := mode == oneToken
	if r < utf8.RuneSelf {
		// ASCII: decided without the Unicode tables.
		switch r {
		case '\n':
			return mode != keepLineBreaks
		case '\t', ' ', '[':
			return token
		default:
			return r < 0x20 || r == 0x7f
		}
	}
	if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
		return true
	}
	// A token must also have nothing to wrap at and nothing that draws as a
	// blank: white space, the default-ignorable and variation-selector code
	// points (Hangul fillers among them) and the blank Braille pattern.
	return token && (unicode.IsSpace(r) || r == '\u2800' ||
		unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector))
}

// RedactedErrorURL renders the failed request's URL for a diagnostic:
// credential-carrying parts redacted, then the request's own secrets replaced
// wherever else they appear in it. Empty when the error carries no request.
func RedactedErrorURL(apiErr *sdk.Error, secrets []string) string {
	if apiErr.Request == nil || apiErr.Request.URL == nil {
		return ""
	}
	return replaceSecrets(RedactURL(apiErr.Request.URL), secrets)
}

func scrubString(s string, secrets []string) string {
	// The AWS SDK quotes what a credential_process printed, keys included.
	if before, _, found := strings.Cut(s, credentialProcessOutput); found {
		s = before + credentialProcessOutput + redacted
	}
	// Needles first (a secret may itself contain a URL plus more), then the
	// URL pass, then needles again for anything the URL pass exposed.
	s = replaceSecrets(s, secrets)
	s = logSafeURLs(s)
	return replaceSecrets(s, secrets)
}

// swallowGluedTo drops whatever is glued to each occurrence of marker, up to
// the next ASCII white space (the class the URL pass's \S stops at too, so an
// NBSP or an ideographic space does not end a tail early).
func swallowGluedTo(s, marker string) string {
	if !strings.Contains(s, marker) {
		return s
	}
	var b strings.Builder
	for {
		i := strings.Index(s, marker)
		if i < 0 {
			return b.String() + s
		}
		b.WriteString(s[:i+len(marker)])
		s = s[i+len(marker):]
		end := strings.IndexAny(s, asciiSpace)
		if end < 0 {
			end = len(s)
		}
		s = s[end:]
	}
}

// asciiSpace is RE2's \s class.
const asciiSpace = "\t\n\f\r "

// replaceSecrets replaces every usable secret in s with the marker — and
// whatever is glued to it: a needle can be a prefix of a longer token in the
// text (a URL value echoed with a path appended, a key that is the head of a
// longer credential), and the tail must not survive on any path that prints,
// so the rule lives here rather than at each call site.
func replaceSecrets(s string, secrets []string) string {
	return replaceSecretsWith(s, secrets, redacted)
}

// replaceSecretsWith is replaceSecrets spelt with another marker.
func replaceSecretsWith(s string, secrets []string, marker string) string {
	replaced := false
	for _, secret := range usableSecrets(secrets) {
		if strings.Contains(s, secret) {
			s = strings.ReplaceAll(s, secret, marker)
			replaced = true
		}
	}
	if !replaced {
		return s
	}
	return swallowGluedTo(s, marker)
}

// scrubURLValue renders a string value that IS a URL (starts with a scheme):
// the whole value — embedded whitespace and all, since a hand-typed URL may
// contain a raw space — becomes one tag. Prose merely containing URLs goes
// through scrubString's per-URL pass instead, and so does a docs link, which
// that pass scrubs for needles before it decides to keep it.
func scrubURLValue(v string, secrets []string) (string, bool) {
	trimmed := strings.TrimSpace(v)
	loc := schemePrefix.FindStringIndex(trimmed)
	if loc == nil || isDocsLink(trimmed) {
		return "", false
	}
	// The scheme itself is printed, so it gets the needle scrub too (a token
	// echoed as `tok-…://x` must not ride out in the "scheme").
	return replaceSecrets(trimmed[:loc[1]], secrets) + "…#" + urlTag(trimmed), true
}

// schemePrefix matches the start of an absolute URL (`scheme://`) or of a
// scheme-relative one (`//host…`), which browsers and many clients accept.
var schemePrefix = regexp.MustCompile(`^(?i)(?:(?:https?|wss?|ftp):[/\\]*|[a-z][a-z0-9+.\-]*:/{1,2}|//)`)

// schemeEnd returns the length of a matched URL's scheme prefix — `scheme://`,
// a hand-typed `scheme:/`, or a scheme-relative `//`.
func schemeEnd(raw string) int {
	if loc := schemePrefix.FindStringIndex(raw); loc != nil {
		return loc[1]
	}
	return 0
}

// anyURL matches an absolute URL anywhere inside a string — a URL-valued field
// (an MCP server URL, a token endpoint) or one quoted in prose (an error
// message) — through to the next whitespace. These are user endpoints whose
// userinfo, host, path, query and fragment can all carry credentials, and a
// hand-typed URL need not be well-formed, so nothing after the scheme is ever
// printed or parsed: the whole remainder is replaced by a keyed tag. The one
// exception is a docs link.
var anyURL = regexp.MustCompile(`(?i)(?:(?:https?|wss|\bws|ftp):[/\\]*|ws:[/\\]+|[a-z][a-z0-9+.\-]*:/{1,2}|//)[^\s/\\]\S*(?:\s+\S*[/=?&@#%\\]\S*)*`)

// urlTagKey keys the per-URL tag: random per process, so tags correlate two
// mentions of one URL within a run's log but are useless as an offline oracle
// for guessing the URL's contents.
var urlTagKey = func() []byte {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	return k
}()

func urlTag(raw string) string {
	mac := hmac.New(sha256.New, urlTagKey)
	mac.Write([]byte(raw))
	return hex.EncodeToString(mac.Sum(nil)[:4])
}

// urlTrailer is punctuation that may follow a URL in prose (or close a quote
// around it); it is excluded from the tag input so "url." and "url" correlate,
// and re-emitted only after a docs link.
const urlTrailer = ".,;:!?)]}>'\"`"

// docsLinkTail is what may follow a docs link's prefix: the characters of a
// page path and an anchor. Anything that could carry a value of the user's — a
// query, an escape, a redaction marker — makes the URL an ordinary one.
var docsLinkTail = regexp.MustCompile(`^[A-Za-z0-9/_.~#-]*$`)

// isDocsLink reports whether raw is a link to the API's own documentation
// (docsLinkPrefixes, generated). An error message that sends the user to a page
// is no help with the link hidden.
func isDocsLink(raw string) bool {
	for _, prefix := range docsLinkPrefixes {
		if tail, ok := strings.CutPrefix(raw, prefix); ok && docsLinkTail.MatchString(tail) {
			return true
		}
	}
	return false
}

// inDocsLinkPrefix reports whether s is part of a docs link's prefix. That text
// is public, so it is no credential, and as a needle (the host of another URL
// on the same domain, say) it would blank every docs link.
func inDocsLinkPrefix(s string) bool {
	return slices.ContainsFunc(docsLinkPrefixes, func(prefix string) bool { return strings.Contains(prefix, s) })
}

// splitDocsLink splits text that opens with a docs link into the link, the
// punctuation after it, and the rest from the first white space on: an anyURL
// match runs on across white space, so its rest can hold another URL.
func splitDocsLink(match string) (link, trailer, rest string, ok bool) {
	token := match
	if i := strings.IndexAny(match, asciiSpace); i >= 0 {
		token, rest = match[:i], match[i:]
	}
	link = strings.TrimRight(token, urlTrailer)
	return link, token[len(link):], rest, isDocsLink(link)
}

// logSafeURLs rewrites every URL in s but a docs link to `scheme://…#<tag>`. No
// byte after the scheme survives, so no parsing ambiguity (raw `/`, `@`, `#`,
// quotes in a password; an `@` in a query) can leak part of it.
func logSafeURLs(s string) string {
	if !strings.Contains(s, "//") && !strings.Contains(s, ":") {
		return s
	}
	return anyURL.ReplaceAllStringFunc(s, func(match string) string {
		if link, trailer, rest, ok := splitDocsLink(match); ok {
			return link + trailer + logSafeURLs(rest)
		}
		// Trailing punctuation is dropped, not re-emitted: it may be sentence
		// punctuation, but it may equally be the tail of a credential.
		raw := strings.TrimRight(match, urlTrailer)
		i := schemeEnd(raw)
		return raw[:i] + "…#" + urlTag(raw)
	})
}

// urlSecrets returns every delimiter-separated token of every URL in s (host
// labels included — over-collecting only costs readability of an echo), raw
// and percent-decoded, so a server echoing any part of the URL outside a URL
// is scrubbed as well. A docs link yields none: its words as needles would
// blank the link itself and the same words in the prose around it.
func urlSecrets(s string) []string {
	if !strings.Contains(s, "//") && !strings.Contains(s, ":") {
		return nil
	}
	var found []string
	collect := func(rest string) {
		addDecoded(&found, rest)
		// Delimiter-level tokens (host labels included — over-collecting only
		// costs readability of an echo)...
		for _, tok := range strings.FieldsFunc(rest, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(`/\\@:?&=#;,`, r) }) {
			addDecoded(&found, tok)
			addDecoded(&found, strings.TrimRight(tok, urlTrailer))
		}
		// ...and the larger units a server may echo whole: userinfo (up to
		// every "@" — as needles, ambiguity only adds candidates), user and
		// password, each query pair's value, and the fragment.
		beforeFrag, frag, _ := strings.Cut(rest, "#")
		addDecoded(&found, frag)
		beforeQuery, query, _ := strings.Cut(beforeFrag, "?")
		for _, pair := range strings.FieldsFunc(query, func(r rune) bool { return r == '&' || r == ';' }) {
			addDecoded(&found, pair)
			if _, value, ok := strings.Cut(pair, "="); ok {
				addDecoded(&found, value)
			}
		}
		for i := 0; i < len(beforeQuery); i++ {
			if beforeQuery[i] == '@' {
				userinfo := beforeQuery[:i]
				addDecoded(&found, userinfo)
				user, pass, _ := strings.Cut(userinfo, ":")
				addDecoded(&found, user)
				addDecoded(&found, pass)
			}
		}
	}
	// A value that is itself a URL counts whole (embedded whitespace included);
	// URLs inside prose run on across whitespace while the tokens look URL-ish.
	if trimmed := strings.TrimSpace(s); schemePrefix.MatchString(trimmed) && !isDocsLink(trimmed) {
		collect(trimmed[schemeEnd(trimmed):])
	}
	for _, match := range anyURL.FindAllString(s, -1) {
		if _, _, rest, ok := splitDocsLink(match); ok {
			found = append(found, urlSecrets(rest)...)
			continue
		}
		collect(match[schemeEnd(match):])
	}
	return found
}

func usableSecrets(secrets []string) []string {
	out := make([]string, 0, len(secrets))
	seen := make(map[string]bool, len(secrets))
	for _, s := range secrets {
		if len(s) >= minSecretLen && !seen[s] && !inDocsLinkPrefix(s) {
			seen[s] = true
			out = append(out, s)
		}
	}
	// Longest first: a needle that contains a shorter one (a refresh token
	// embedding an access token) must be replaced whole before the shorter
	// one can split it.
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

func parseJSON(body []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, false
	}
	return value, true
}

func redactValue(value any, secrets []string) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, inner := range v {
			// A key can carry a credential too (a free-form bag keyed by a
			// token, an error body keyed by the rejected value): scrub it
			// against the needles like any other string position.
			outKey, isURL := scrubURLValue(key, secrets)
			if !isURL {
				outKey = scrubString(key, secrets)
			}
			if IsSensitiveKey(key) {
				if inner != nil {
					inner = redacted
				}
				out[outKey] = inner
				continue
			}
			out[outKey] = redactValue(inner, secrets)
		}
		return out
	case []any:
		for i, inner := range v {
			v[i] = redactValue(inner, secrets)
		}
		return v
	case string:
		if tagged, ok := scrubURLValue(v, secrets); ok {
			return tagged
		}
		return scrubString(v, secrets)
	default:
		return value
	}
}

func looksJSON(body []byte, contentType string) bool {
	if strings.Contains(strings.ToLower(contentType), "json") {
		return true
	}
	trimmed := bytes.TrimSpace(body)
	return len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[')
}

func isMultipart(header http.Header) bool {
	mediaType, _, err := mime.ParseMediaType(header.Get("Content-Type"))
	return err == nil && strings.HasPrefix(mediaType, "multipart/")
}

func multipartSummary(contentLength int64) string {
	if contentLength >= 0 {
		return fmt.Sprintf("[multipart body omitted: %d bytes]", contentLength)
	}
	return "[multipart body omitted]"
}

func truncate(body []byte) string {
	if len(body) <= maxLoggedBody {
		return string(body)
	}
	return fmt.Sprintf("%s …[truncated: %d of %d bytes shown]", body[:maxLoggedBody], maxLoggedBody, len(body))
}
