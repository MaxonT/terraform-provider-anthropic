// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestIsGatewayURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://aws-external-anthropic.us-east-1.api.aws":                                 true,
		"https://AWS-external-anthropic.eu-west-1.api.aws/":                                true,
		"https://claude.googleapis.com/v1/projects/p/locations/global/workspaces/w/invoke": true,
		"https://api.anthropic.com":                                                        false,
		"http://127.0.0.1:8080":                                                            false,
		"https://aws-external-anthropic.us-east-1.api.aws./":                               true,
		"https://aws-external-anthropic.example.com":                                       false,
	} {
		if got := IsGatewayURL(raw); got != want {
			t.Errorf("IsGatewayURL(%q) = %v", raw, got)
		}
	}
}

func TestUsesAWSKeyFollowsTheClientsCredentialOrder(t *testing.T) {
	t.Setenv(envAWSAPIKey, "")
	if (Settings{}).usesAWSKey() {
		t.Error("nothing set: the AWS chain signs")
	}
	if !(Settings{APIKey: "k", AWSProfile: "p"}).usesAWSKey() {
		t.Error("a key in the block comes before a profile")
	}
	t.Setenv(envAWSAPIKey, "k")
	if !(Settings{}).usesAWSKey() {
		t.Error("the environment key comes before the AWS chain")
	}
	if (Settings{AWSProfile: "p"}).usesAWSKey() {
		t.Error("a named profile comes before the environment key")
	}
}

func TestCheckEndpoint(t *testing.T) {
	for name, s := range map[string]Settings{
		"ANTHROPIC_AWS_BASE_URL":          {Platform: AWS, AWSRegion: "us-east-1", WorkspaceID: "wrkspc_01x"},
		"ANTHROPIC_GOOGLE_CLOUD_BASE_URL": {Platform: GoogleCloud, GoogleCloudProject: "proj", WorkspaceID: "wrkspc_01x"},
		"ANTHROPIC_BEDROCK_BASE_URL":      {Platform: Bedrock, AWSRegion: "us-east-1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, "")
			if _, err := s.CheckEndpoint(); err != nil {
				t.Fatalf("a plain block: %v", err)
			}
			t.Setenv(name, "https://elsewhere.example.com")

			attribute, err := s.CheckEndpoint()

			if err == nil || attribute != "" || !strings.Contains(err.Error(), name) {
				t.Errorf("the environment moved the endpoint: %q, %v", attribute, err)
			}
		})
	}
	for _, plat := range []Platform{AWS, Bedrock} {
		if attribute, _ := (Settings{Platform: plat, AWSRegion: "bad"}).CheckEndpoint(); attribute != "aws_region" {
			t.Errorf("%s: attribute = %q", plat, attribute)
		}
	}
}

func TestLocationNamesTheGateway(t *testing.T) {
	for want, s := range map[string]Settings{
		"us-east-1":              {Platform: AWS, AWSRegion: "us-east-1"},
		"proj/global":            {Platform: GoogleCloud, GoogleCloudProject: "proj"},
		"proj/us-central1":       {Platform: GoogleCloud, GoogleCloudProject: "proj", GoogleCloudLocation: "us-central1"},
		"us-west-2/default":      {Platform: Bedrock, AWSRegion: "us-west-2"},
		"us-west-2/proj_example": {Platform: Bedrock, AWSRegion: "us-west-2", WorkspaceID: "proj_example"},
	} {
		if got := s.Location(); got != want {
			t.Errorf("Location = %q, want %q", got, want)
		}
	}
}

type recordingTransport struct{ requests []*http.Request }

func (t *recordingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	t.requests = append(t.requests, r)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader("{}")),
		Request:    r,
	}, nil
}

// Organization routes live outside the workspace, so the gateway's URLs differ
// by route.
func TestGoogleRoutesKeepTheirPaths(t *testing.T) {
	transport := &recordingTransport{}
	client, err := NewClient(context.Background(), Settings{
		Platform: GoogleCloud, GoogleCloudProject: "proj", WorkspaceID: "wrkspc_01x", AuthToken: "t",
	}, option.WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatal(err)
	}
	var out any
	for _, route := range []string{"v1/agents", "v1/organizations/me"} {
		if err := client.Get(context.Background(), route, nil, &out); err != nil {
			t.Fatal(err)
		}
	}
	prefix := "https://claude.googleapis.com/v1/projects/proj/locations/global"
	for i, want := range []string{prefix + "/workspaces/wrkspc_01x/invoke/v1/agents", prefix + "/claudeOrganization/invoke/v1/organizations/me"} {
		if got := transport.requests[i].URL.String(); got != want {
			t.Errorf("request %d went to %s, want %s", i, got, want)
		}
	}
}

// AWS's own endpoint settings must not be able to answer for the account.
func TestAWSEndpointSettingsCannotAnswerForTheAccount(t *testing.T) {
	t.Setenv(envAWSAPIKey, "")
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "none"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(t.TempDir(), "none"))
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the stub answered for the account")
	}))
	t.Cleanup(stub.Close)
	t.Setenv("AWS_ENDPOINT_URL_STS", stub.URL)
	t.Setenv("AWS_ENDPOINT_URL", stub.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Nothing here can reach real STS, so the call fails; it must not reach the stub.
	if _, err := VerifyAWSAccount(ctx, Settings{Platform: AWS, AWSRegion: "us-east-1", AWSAccountID: "111122223333"}, nil); err == nil {
		t.Error("the account check passed with no real STS to ask")
	}
}

func TestAProfileAndAnEnvironmentKeyAreRefused(t *testing.T) {
	t.Setenv(envAWSAPIKey, "k")
	if _, err := VerifyAWSAccount(context.Background(), Settings{Platform: AWS, AWSRegion: "us-east-1", AWSProfile: "p", AWSAccountID: "111122223333"}, nil); err == nil || !strings.Contains(err.Error(), envAWSAPIKey) {
		t.Errorf("err = %v", err)
	}
}

// Only the exact text turns the account check off. Any other spelling of it is
// refused, and the error quotes it as written.
func TestOnlyTheExactTextTurnsTheAccountCheckOff(t *testing.T) {
	t.Setenv(envAWSAPIKey, "")
	verify := func(account string) (string, error) {
		return VerifyAWSAccount(context.Background(), Settings{Platform: AWS, AWSRegion: "us-east-1", APIKey: "k", AWSAccountID: account}, nil)
	}
	if got, err := verify("unchecked"); err != nil || got != "unchecked" {
		t.Errorf("VerifyAWSAccount(%q) = %q, %v", "unchecked", got, err)
	}
	for _, in := range []string{"UNCHECKED", "Unchecked", " unchecked ", "\tunchecked", "unchecked\n"} {
		if got, err := verify(in); err == nil || !strings.Contains(err.Error(), strconv.Quote(in)) {
			t.Errorf("VerifyAWSAccount(%q) = %q, %v; want an error that quotes the value as written", in, got, err)
		}
	}
}
