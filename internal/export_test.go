// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal

import (
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/provider"
)

// NewProviderWithGatewayTransport builds a provider whose gateway and STS
// requests go through transport.
func NewProviderWithGatewayTransport(version string, transport http.RoundTripper) provider.Provider {
	return &AnthropicProvider{version: version, gatewayTransport: transport}
}

// NewProviderWithClock is NewProviderWithGatewayTransport for a provider that
// times waits on a rate limit with now.
func NewProviderWithClock(version string, transport http.RoundTripper, now func() time.Time) provider.Provider {
	return &AnthropicProvider{version: version, gatewayTransport: transport, now: now}
}
