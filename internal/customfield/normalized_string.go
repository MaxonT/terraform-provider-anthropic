// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Normalizer maps a string to the canonical form the server stores.
type Normalizer interface {
	Normalize(string) string
	// Name identifies the normalization in type names and diagnostics.
	Name() string
}

type (
	// URLString: URLs canonicalized as the API does for MCP server and token
	// endpoint URLs (see NormalizeURL).
	URLString     = NormalizedString[URLNormalizer]
	URLStringType = NormalizedStringType[URLNormalizer]
	// CaseInsensitiveString: values the server lower-cases (hostnames).
	CaseInsensitiveString     = NormalizedString[LowercaseNormalizer]
	CaseInsensitiveStringType = NormalizedStringType[LowercaseNormalizer]
	// TrimmedString: text the server trims.
	TrimmedString     = NormalizedString[TrimNormalizer]
	TrimmedStringType = NormalizedStringType[TrimNormalizer]
	// DomainString: a hostname with an optional path.
	DomainString     = NormalizedString[DomainNormalizer]
	DomainStringType = NormalizedStringType[DomainNormalizer]
)

// NormalizedStringValuable lets apijson decode into, and encode from, any
// NormalizedString instantiation without knowing N.
type NormalizedStringValuable interface {
	basetypes.StringValuable
	Normalized() string
	NormalizedNull() attr.Value
	NormalizedUnknown() attr.Value
	NormalizedValue(string) attr.Value
}

// --- normalizers ---

// URLNormalizer mirrors the API's canonical URL form (RFC 3986 §6.2.3 plus
// the API's own rules): scheme and authority lower-cased, default port
// dropped (:443 https, :80 http), trailing slashes stripped from the path
// with an empty path becoming "/", fragment dropped, query kept verbatim.
type URLNormalizer struct{}

func (URLNormalizer) Name() string { return "URL" }

func (URLNormalizer) Normalize(s string) string { return NormalizeURL(s) }

// NormalizeURL is URLNormalizer's canonical form; a value that does not parse
// as an absolute URL is returned unchanged (validation is the API's job).
func NormalizeURL(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return s
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Host)
	if (scheme == "https" && strings.HasSuffix(host, ":443")) || (scheme == "http" && strings.HasSuffix(host, ":80")) {
		host = host[:strings.LastIndex(host, ":")]
	}
	path := strings.TrimRight(u.EscapedPath(), "/")
	if path == "" {
		path = "/"
	}
	out := scheme + "://"
	if u.User != nil {
		out += strings.ToLower(u.User.String()) + "@"
	}
	out += host + path
	if u.RawQuery != "" || u.ForceQuery {
		out += "?" + u.RawQuery
	}
	return out
}

// TrimNormalizer: the server drops leading and trailing white space.
type TrimNormalizer struct{}

func (TrimNormalizer) Name() string { return "Trimmed" }

func (TrimNormalizer) Normalize(s string) string { return strings.TrimSpace(s) }

// DomainNormalizer: the server lower-cases the ASCII letters of the host and
// keeps the path as written, except that it drops a path of "/" alone.
type DomainNormalizer struct{}

func (DomainNormalizer) Name() string { return "Domain" }

func (DomainNormalizer) Normalize(s string) string {
	host, path, _ := strings.Cut(s, "/")
	host = strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, host)
	if path == "" {
		return host
	}
	return host + "/" + path
}

// LowercaseNormalizer: the server lower-cases the value (hostnames).
type LowercaseNormalizer struct{}

func (LowercaseNormalizer) Name() string { return "CaseInsensitive" }

func (LowercaseNormalizer) Normalize(s string) string { return strings.ToLower(s) }

// --- value ---

// Normalized returns the canonical form of the value ("" for null/unknown).
func (v NormalizedString[N]) Normalized() string {
	var n N
	return n.Normalize(v.ValueString())
}

func (v NormalizedString[N]) NormalizedNull() attr.Value    { return NewNormalizedStringNull[N]() }
func (v NormalizedString[N]) NormalizedUnknown() attr.Value { return NewNormalizedStringUnknown[N]() }
func (v NormalizedString[N]) NormalizedValue(s string) attr.Value {
	return NewNormalizedStringValue[N](s)
}

// --- plan modifier ---
//
// Semantic equality only reconciles what the provider returns (create, update,
// read) with prior state; a *config* edit from one spelling to another
// ("…/mcp/" -> "…/mcp") still plans a change — and, on a create-only
// attribute, a replacement. KeepNormalizedString closes that side for a
// single string, and must run before RequiresReplace. A respelled list entry
// plans a change.

// KeepNormalizedString keeps the prior state value of a NormalizedString[N]
// attribute when the configured value is equal to it after normalization.
func KeepNormalizedString[N Normalizer]() planmodifier.String {
	return keepNormalizedString[N]{}
}

type keepNormalizedString[N Normalizer] struct{}

func (m keepNormalizedString[N]) Description(context.Context) string {
	var n N
	return "Treats values that are equal after " + n.Name() + " normalization as unchanged."
}

func (m keepNormalizedString[N]) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m keepNormalizedString[N]) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	var n N
	if n.Normalize(req.PlanValue.ValueString()) == n.Normalize(req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

var _ planmodifier.String = keepNormalizedString[URLNormalizer]{}
