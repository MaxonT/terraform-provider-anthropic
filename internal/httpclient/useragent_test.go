// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package httpclient_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/httpclient"
)

// send makes one request through the provider's transport, with the given
// headers already set as the SDK would set them, and returns what the server
// received alongside the caller's request.
func send(t *testing.T, product httpclient.Product, headers map[string]string) (seen http.Header, sent *http.Request) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Clone()
	}))
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Transport: httpclient.WithUserAgent(nil, product)}
	if _, err := client.Do(req); err != nil {
		t.Fatal(err)
	}
	return seen, req
}

func TestUserAgentPrefixesTheSDKToken(t *testing.T) {
	product := httpclient.ProductToken("1.2.3", "1.10.5")
	seen, sent := send(t, product, map[string]string{"User-Agent": "Org/Go 1.66.0"})
	if got, want := seen.Get("User-Agent"), product.String()+" Org/Go 1.66.0"; got != want {
		t.Errorf("User-Agent = %q, want %q", got, want)
	}
	if got := sent.Header.Get("User-Agent"); got != "Org/Go 1.66.0" {
		t.Errorf("caller's request was mutated: %q", got)
	}

	// No SDK token: the product token stands alone; an empty version reads "dev".
	seen, _ = send(t, httpclient.ProductToken("", ""), nil)
	if got, want := seen.Get("User-Agent"), "terraform-provider-anthropic/dev"; got != want {
		t.Errorf("User-Agent = %q, want %q", got, want)
	}
}

func TestRequestsReportTerraformAsTheLanguage(t *testing.T) {
	sdk := map[string]string{
		"X-Stainless-Lang":            "go",
		"X-Stainless-Package-Version": "1.66.0",
		"X-Stainless-Runtime":         "go",
		"X-Stainless-Runtime-Version": "go1.24.0",
		"X-Stainless-Os":              "Linux",
	}
	seen, sent := send(t, httpclient.ProductToken("1.2.3", "1.10.5"), sdk)
	for header, want := range map[string]string{
		"X-Stainless-Lang":            "terraform",
		"X-Stainless-Package-Version": "1.2.3",
		"X-Stainless-Runtime":         "terraform",
		"X-Stainless-Runtime-Version": "1.10.5",
		"X-Stainless-Os":              "Linux",
	} {
		if got := seen.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	if got := sent.Header.Get("X-Stainless-Lang"); got != "go" {
		t.Errorf("caller's request was mutated: X-Stainless-Lang = %q", got)
	}

	// Unknown Terraform version: the SDK's runtime headers stay as they were.
	seen, _ = send(t, httpclient.ProductToken("", ""), sdk)
	for header, want := range map[string]string{
		"X-Stainless-Lang":            "terraform",
		"X-Stainless-Package-Version": "dev",
		"X-Stainless-Runtime":         "go",
		"X-Stainless-Runtime-Version": "go1.24.0",
	} {
		if got := seen.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}
