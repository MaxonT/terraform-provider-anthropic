// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package apierror turns errors from SDK calls into Terraform diagnostics that
// lead with what the API said instead of a generic transport message.
package apierror

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
)

const providerName = "Anthropic"

// maxRawBody bounds an unparseable error body quoted into a diagnostic.
const maxRawBody = 2048

// ErrNoID is the error for a create response without the id that Terraform
// tracks the resource by.
var ErrNoID = errors.New("apierror: response has no id")

// Explain converts an error returned by an SDK call into diagnostics. An error
// response from the API is summarised by its status and detailed by the API's
// own message, the error type, the endpoint and — when the API returns one
// under logging.RequestIDHeader — the request id (the handle support asks
// for); a response with a success status that is not JSON, or lacks the id a
// create needs, is reported as unexpected; anything else — DNS, TLS, a cancelled
// context, a response cut off — is reported as a failed request. Everything
// shown passes through the same redaction as the debug log: requestBody is the
// body the failed call sent (nil when there was none), whose credentials are
// scrubbed from whatever the server echoed back.
func Explain(err error, requestBody []byte) diag.Diagnostics {
	var diags diag.Diagnostics
	if err == nil {
		return diags
	}
	var apiErr *sdk.Error
	if errors.As(err, &apiErr) && apiErr.Response != nil {
		diags.AddError(apiSummary(apiErr), apiDetail(apiErr, requestBody))
		return diags
	}
	if problem := unusable(err); problem != "" {
		diags.AddError(
			fmt.Sprintf("Unexpected response from the %s API", providerName),
			fmt.Sprintf("The %s API answered with a success status, but the response %s, so Terraform state was left "+
				"unchanged. Something between Terraform and the API, such as a proxy or gateway, may have replaced "+
				"the response, or the provider's base URL may point somewhere else.", providerName, problem),
		)
		return diags
	}
	// The detail is an IndentBlock: transport text sits under the provider's
	// own sentence, set in from the margin.
	detail := logging.ErrorDetail(err, requestBody)
	switch {
	case errors.Is(err, context.Canceled):
		diags.AddError("Request cancelled", fmt.Sprintf("The request to the %s API was cancelled before the whole response arrived:\n%s", providerName, detail))
	case errors.Is(err, context.DeadlineExceeded):
		diags.AddError("Request timed out", fmt.Sprintf("The request to the %s API timed out before the whole response arrived:\n%s", providerName, detail))
	default:
		diags.AddError(fmt.Sprintf("Request to the %s API failed", providerName), detail)
	}
	return diags
}

// ExplainCreate is Explain for a create call that is not safe to retry. A failed
// create may still have completed on the server, leaving an object Terraform
// does not track; say so rather than let the next apply silently create a
// duplicate. It says nothing after a whole error response with a status below
// 500, or when the request cannot have reached the API.
func ExplainCreate(ctx context.Context, err error, requestBody []byte) diag.Diagnostics {
	diags := Explain(err, requestBody)
	if reason := unknownOutcome(ctx, err); reason != "" {
		diags.AddWarning(
			"The resource may have been created",
			reason+", so the object may exist without being tracked in Terraform state. Look for "+
				"it (in the Console, or with this provider's list data source) and import or delete "+
				"it before applying again; otherwise the next apply creates a second one.",
		)
	}
	return diags
}

// unknownOutcome returns why err leaves a create's outcome unknown, as the start
// of a sentence, or "" when err shows that nothing was created.
func unknownOutcome(ctx context.Context, err error) string {
	const interrupted = "The create request was interrupted before the API finished responding"
	var apiErr *sdk.Error
	answered := errors.As(err, &apiErr) && apiErr.Response != nil
	switch {
	case err == nil:
		return ""
	case answered && apiErr.Response.StatusCode >= http.StatusInternalServerError:
		return "The API returned a server error, which does not show whether the create finished"
	case unusable(err) != "":
		return "The response does not show whether the create finished"
	case ctx.Err() != nil, errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return interrupted
	case answered, neverSent(err):
		return ""
	}
	return interrupted
}

// unusable returns what is wrong with a response that has a success status, to
// follow "the response", or "" when err is about something else.
func unusable(err error) string {
	switch {
	case errors.Is(err, apijson.ErrNotJSON):
		return "is empty or is not JSON"
	case errors.Is(err, ErrNoID):
		return "has no id"
	}
	return ""
}

// neverSent reports whether err, which is not a context error, shows that the
// request cannot have reached the API. net/http reports a failed send as a
// *url.Error, with a *net.OpError inside it when the connection to the API or to
// a proxy failed. Of the SDK's other errors, a bare one comes from before the
// send, and one that wraps a cause may come from reading a response.
func neverSent(err error) bool {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return errors.Unwrap(err) == nil
	}
	var opErr *net.OpError
	return errors.As(err, &opErr) && (opErr.Op == "dial" || opErr.Op == "proxyconnect")
}

func apiSummary(e *sdk.Error) string {
	status := e.Response.StatusCode
	if text := http.StatusText(status); text != "" {
		return fmt.Sprintf("%s API error: %d %s", providerName, status, text)
	}
	return fmt.Sprintf("%s API error: HTTP %d", providerName, status)
}

func apiDetail(e *sdk.Error, requestBody []byte) string {
	// Parse the message out of the REDACTED body, so a secret the server
	// echoes back never reaches the diagnostic. The message is server text:
	// an IndentBlock (escaped, wrapped, set in from the margin, where Terraform
	// prints it verbatim). The facts the provider itself vouches for — error
	// type, endpoint, request id — follow at the margin, so no line of a
	// message can pose as one of them.
	secrets := logging.APIErrorSecrets(e, requestBody)
	message, errType := parseBody(logging.RedactedErrorBody(e, secrets))
	var b strings.Builder
	b.WriteString(logging.IndentBlock(message))
	// Each fact is one line no renderer can re-break: the server's part of it
	// is a token (no white space to wrap at, no markup) capped so the whole
	// line stays inside the narrowest wrap width, so nothing the server sends
	// — an error type, a Request-ID header, an id minted into the URL path —
	// can start a margin line of its own.
	var facts []string
	if errType != "" {
		facts = append(facts, "error type: "+logging.PrintableToken(errType, factWidth-len("error type: ")))
	}
	if e.Request != nil && e.Request.URL != nil {
		facts = append(facts, e.Request.Method+" "+urlToken(logging.RedactedErrorURL(e, secrets), factWidth-len(e.Request.Method)-1))
	}
	if id := logging.RedactedRequestID(e, secrets); id != "" {
		facts = append(facts, "request id: "+id)
	}
	if len(facts) > 0 {
		b.WriteString("\n\n" + strings.Join(facts, "\n"))
	}
	return b.String()
}

// factWidth bounds a fact line so that neither Terraform's renderer (78
// columns less its gutter when not a terminal) nor an 80-column terminal ever
// breaks it.
const factWidth = 76

// urlToken renders the request URL as one PrintableToken of at most
// maxColumns. A longer URL loses whole path segments from the middle (host,
// leading segments and the final segment — the resource addressed — stay),
// or failing that its middle characters, so an id minted into the path can
// neither wrap the line nor choose what a wrapped line would start with.
func urlToken(u string, maxColumns int) string {
	token := logging.PrintableToken(u, 1<<20)
	if logging.Columns(token) <= maxColumns {
		return token
	}
	query := ""
	if i := strings.Index(token, "?"); i >= 0 {
		token, query = token[:i], token[i:]
	}
	if scheme := strings.Index(token, "://"); scheme >= 0 {
		if slash := strings.Index(token[scheme+3:], "/"); slash >= 0 {
			origin := token[:scheme+3+slash]
			segments := strings.Split(strings.Trim(token[scheme+3+slash:], "/"), "/")
			last := segments[len(segments)-1]
			for keep := len(segments) - 1; keep >= 0; keep-- {
				head := strings.Join(segments[:keep], "/")
				if head != "" {
					head = "/" + head
				}
				candidate := origin + head + "/…/" + last + query
				if keep == len(segments)-1 {
					candidate = origin + head + "/" + last + query
				}
				if logging.Columns(candidate) <= maxColumns {
					return candidate
				}
			}
		}
	}
	// No segment structure to use: keep head and tail characters.
	runes := []rune(token + query)
	keep := maxColumns/2 - 1
	for keep > 1 && logging.Columns(string(runes[:keep]))+1+logging.Columns(string(runes[len(runes)-keep:])) > maxColumns {
		keep--
	}
	return string(runes[:keep]) + "…" + string(runes[len(runes)-keep:])
}

// parseBody extracts the human-readable message and machine-readable type from
// an error body, trying the common envelopes ({"error":{"type","message"}},
// {"message"}, {"errors":[{"message"}]}, {"detail"}); an unrecognised body is
// quoted as-is (bounded).
func parseBody(raw string) (message, errType string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "The API returned an error with an empty body.", ""
	}
	var body struct {
		Error *struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
		Detail  string `json:"detail"`
		Errors  []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if json.Unmarshal([]byte(raw), &body) == nil {
		switch {
		case body.Error != nil && body.Error.Message != "":
			return body.Error.Message, body.Error.Type
		case body.Message != "":
			return body.Message, ""
		case body.Detail != "":
			return body.Detail, ""
		case len(body.Errors) > 0 && body.Errors[0].Message != "":
			msgs := make([]string, 0, len(body.Errors))
			for _, item := range body.Errors {
				if item.Message != "" {
					msgs = append(msgs, item.Message)
				}
			}
			return strings.Join(msgs, "\n"), ""
		}
	}
	if len(raw) > maxRawBody {
		raw = raw[:maxRawBody] + "…"
	}
	return raw, ""
}
