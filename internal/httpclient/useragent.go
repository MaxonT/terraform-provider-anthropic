// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package httpclient holds transport decorations for the SDK's HTTP client.
package httpclient

import (
	"fmt"
	"net/http"
	"strings"
)

// Product identifies a provider build and the Terraform CLI running it.
type Product struct {
	ProviderVersion  string
	TerraformVersion string
}

// ProductToken describes this provider build. An empty provider version reads
// "dev"; an empty Terraform version means it is unknown.
func ProductToken(providerVersion, terraformVersion string) Product {
	return Product{
		ProviderVersion:  nonEmpty(providerVersion, "dev"),
		TerraformVersion: strings.TrimSpace(terraformVersion),
	}
}

// String renders the User-Agent product token, e.g.
// "terraform-provider-anthropic/1.2.3 Terraform/1.10.5".
func (p Product) String() string {
	token := "terraform-provider-anthropic/" + p.ProviderVersion
	if p.TerraformVersion != "" {
		token += fmt.Sprintf(" Terraform/%s", p.TerraformVersion)
	}
	return token
}

// WithUserAgent identifies the provider on every request, so API-side logs and
// usage analytics can tell Terraform traffic — and which provider build — apart
// from other uses of the same SDK and key. It prefixes the User-Agent with the
// product token, keeping the SDK's own token after it, and replaces the
// language and package version the SDK reports (X-Stainless-Lang "go" and the
// SDK's version) with "terraform" and the provider version, since those are
// what usage analytics group requests by. When the Terraform version is known
// it is reported as the runtime.
func WithUserAgent(base http.RoundTripper, product Product) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return userAgentTransport{base: base, product: product}
}

type userAgentTransport struct {
	base    http.RoundTripper
	product Product
}

func (t userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// RoundTrippers must not mutate the caller's request.
	clone := req.Clone(req.Context())
	t.product.Identify(clone)
	return t.base.RoundTrip(clone)
}

// Identify sets the headers WithUserAgent describes on req. A SigV4 signature
// covers these headers, so a signed client has to call this before it signs,
// from a middleware, rather than use the transport.
func (p Product) Identify(req *http.Request) {
	token := p.String()
	if existing := req.Header.Get("User-Agent"); existing != "" && !strings.HasPrefix(existing, token) {
		req.Header.Set("User-Agent", token+" "+existing)
	} else if existing == "" {
		req.Header.Set("User-Agent", token)
	}
	req.Header.Set("X-Stainless-Lang", "terraform")
	req.Header.Set("X-Stainless-Package-Version", p.ProviderVersion)
	if p.TerraformVersion != "" {
		req.Header.Set("X-Stainless-Runtime", "terraform")
		req.Header.Set("X-Stainless-Runtime-Version", p.TerraformVersion)
	}
}

func nonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
