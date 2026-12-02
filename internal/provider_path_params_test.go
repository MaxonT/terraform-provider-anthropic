// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// The rule for an id in a path, which TestAnIDIsOneSegmentOfThePathOrIsNotSent
// spells out, has to hold for every client that Configure hands to resources and
// data sources, wherever its credential and its base URL come from: a base URL
// brings a path of its own, and a platform's client signs what the SDK has built.
func TestEveryClientKeepsAnIDToOneSegmentOfThePath(t *testing.T) {
	const arn = "arn:aws:kms:us-east-1:111122223333:key/abcd1234-5678-90ab-cdef-000011112222"
	// It ends in a slash, or the SDK would unescape it.
	const prefix = "/t0k%2Fen%3D/my%20team/"
	aws := map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace}

	for name, block := range map[string]func(t *testing.T, dir, server string) map[string]string{
		"base_url": func(_ *testing.T, _, server string) map[string]string {
			return map[string]string{"organization_id": testOrg, "api_key": "sk-ant-test", "base_url": server + prefix}
		},
		"ANTHROPIC_BASE_URL": func(t *testing.T, _, server string) map[string]string {
			t.Setenv("ANTHROPIC_BASE_URL", server+prefix)
			return map[string]string{"organization_id": testOrg, "api_key": "sk-ant-test"}
		},
		"profile": func(t *testing.T, dir, server string) map[string]string {
			writeProfile(t, dir, "work", "tok-work", server+prefix)
			return map[string]string{"organization_id": testOrg, "profile": "work"}
		},
		"aws with a key": func(t *testing.T, _, server string) map[string]string {
			routeGatewayTo(t, server)
			block := maps.Clone(aws)
			block["api_key"] = "gateway-key"
			return block
		},
		"aws with a signature": func(t *testing.T, _, server string) map[string]string {
			routeGatewayTo(t, server)
			awsCredentials(t)
			return aws
		},
		"google_cloud": func(t *testing.T, _, server string) map[string]string {
			routeGatewayTo(t, server)
			return map[string]string{"platform": "google_cloud", "google_cloud_project": "proj", "workspace_id": testWorkspace, "auth_token": "google-token"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := isolateEnv(t)
			var mu sync.Mutex
			var seen []*http.Request
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				seen = append(seen, r.Clone(context.Background()))
				mu.Unlock()
				w.Header().Set("content-type", "application/json")
				w.Header().Set("anthropic-organization-id", testOrg)
				w.Header().Set("anthropic-workspace-id", testWorkspace)
				_, _ = w.Write([]byte(`{"data":[],"has_more":false,"first_id":null,"last_id":null}`))
			}))
			t.Cleanup(srv.Close)
			took := func() []*http.Request {
				mu.Lock()
				defer mu.Unlock()
				requests := seen
				seen = nil
				return requests
			}

			attributes := block(t, dir, srv.URL)
			resp := configure(t, attributes)
			data, ok := resp.ResourceData.(*platform.ProviderData)
			if !ok {
				t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
			}
			if resp.DataSourceData != resp.ResourceData {
				t.Error("data sources have a client of their own, which nothing here looks at")
			}
			if len(took()) == 0 {
				t.Fatal("Configure asked this server nothing, so the client is not the one under test")
			}

			ctx := context.Background()
			for _, id := range []string{"..", ".;x", ";x", ""} {
				if _, err := data.Client.Organization.ExternalKeys.Get(ctx, id); err == nil {
					t.Errorf("%q was not refused", id)
				}
			}
			if sent := took(); len(sent) != 0 {
				t.Errorf("sent %d requests, the first to %s, want none", len(sent), sent[0].RequestURI)
			}

			// On AWS a key's id is its ARN, which holds a slash.
			if _, err := data.Client.Organization.ExternalKeys.Get(ctx, arn); err != nil {
				t.Errorf("an external key's ARN was refused: %v", err)
			}
			// The base URL's own path comes first, as it was written, or else
			// whatever the platform's gateway puts there.
			want := "v1/organizations/external_keys/arn:aws:kms:us-east-1:111122223333:key%2Fabcd1234-5678-90ab-cdef-000011112222"
			start := "GET /"
			if _, onPlatform := attributes["platform"]; !onPlatform {
				start = "GET " + prefix + want
			}
			sent := took()
			if len(sent) != 1 {
				t.Fatalf("sent %d requests, want one", len(sent))
			}
			if got := sent[0].Method + " " + sent[0].RequestURI; !strings.HasPrefix(got, start) || !strings.HasSuffix(got, "/"+want) {
				t.Errorf("sent %q, want a request that starts with %q and ends in %q", got, start, want)
			}
			if name == "aws with a signature" {
				verifySigV4(t, sent[0], nil, "aws-external-anthropic")
			}
		})
	}
}
