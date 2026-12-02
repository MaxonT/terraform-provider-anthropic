// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// gateway records the requests a platform client makes.
type gateway struct {
	*httptest.Server
	mu       sync.Mutex
	requests []*http.Request
	body     []byte // of the latest request
}

func newGateway(t *testing.T) *gateway {
	t.Helper()
	g := &gateway{}
	g.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		g.mu.Lock()
		g.requests = append(g.requests, r.Clone(context.Background()))
		g.body = body
		g.mu.Unlock()
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"data":[],"has_more":false,"first_id":null,"last_id":null}`))
	}))
	t.Cleanup(g.Close)
	routeGatewayTo(t, g.URL)
	return g
}

// call makes one request through the client Configure handed to resources.
func (g *gateway) call(t *testing.T, resp provider.ConfigureResponse) *http.Request {
	t.Helper()
	return g.send(t, resp, func(client *anthropic.Client) error {
		var out any
		return client.Get(context.Background(), "v1/agents", nil, &out)
	})
}

// callBedrock is call as a type for Amazon Bedrock makes it. Only the Go SDK's
// services for Amazon Bedrock reach its own API.
func (g *gateway) callBedrock(t *testing.T, resp provider.ConfigureResponse) *http.Request {
	t.Helper()
	return g.send(t, resp, func(client *anthropic.Client) error {
		_, err := client.Beta.Bedrock.Agents.List(context.Background(), anthropic.BetaBedrockAgentListParams{})
		return err
	})
}

func (g *gateway) send(t *testing.T, resp provider.ConfigureResponse, request func(*anthropic.Client) error) *http.Request {
	t.Helper()
	data, ok := resp.ResourceData.(*platform.ProviderData)
	if !ok {
		t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
	}
	if err := request(data.Client); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.requests[len(g.requests)-1]
}

func ambientFirstPartyEnv(t *testing.T) {
	t.Helper()
	isolateEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-ambient")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "ambient-bearer")
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:9") // discard port: a request here fails the test
	t.Setenv("ANTHROPIC_CUSTOM_HEADERS", "X-Ambient: leaked")
}

func TestAWSKeyGoesToTheGatewayAndAmbientCredentialsDoNot(t *testing.T) {
	ambientFirstPartyEnv(t)
	g := newGateway(t)
	resp := configure(t, map[string]string{
		"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked",
		"workspace_id": testWorkspace, "api_key": "gateway-key",
	})
	r := g.call(t, resp)
	if got := r.Header.Get("Authorization"); got != "Bearer gateway-key" {
		t.Errorf("Authorization = %q", got)
	}
	if got := r.Header.Get("Anthropic-Workspace-Id"); got != testWorkspace {
		t.Errorf("Anthropic-Workspace-Id = %q", got)
	}
	if got := r.Header.Get("X-Ambient"); got != "" {
		t.Errorf("ANTHROPIC_CUSTOM_HEADERS reached the gateway: %q", got)
	}
}

func TestAWSCredentialsSignRequests(t *testing.T) {
	ambientFirstPartyEnv(t)
	awsCredentials(t)
	g := newGateway(t)
	resp := configure(t, map[string]string{
		"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked",
		"workspace_id": testWorkspace,
	})
	r := g.call(t, resp)
	verifySigV4(t, r, nil, "aws-external-anthropic")
	if got := r.Header.Get("X-Stainless-Lang"); got != "terraform" {
		t.Errorf("X-Stainless-Lang = %q: the provider has to identify itself ahead of signing", got)
	}
}

func TestAWSSignatureCoversTheBody(t *testing.T) {
	ambientFirstPartyEnv(t)
	awsCredentials(t)
	g := newGateway(t)
	resp := configure(t, map[string]string{
		"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked",
		"workspace_id": testWorkspace,
	})
	data, ok := resp.ResourceData.(*platform.ProviderData)
	if !ok {
		t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
	}
	var out any
	if err := data.Client.Post(context.Background(), "v1/vaults", map[string]string{"display_name": "x"}, &out); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.body) == 0 {
		t.Fatal("no body reached the server")
	}
	verifySigV4(t, g.requests[len(g.requests)-1], g.body, "aws-external-anthropic")
}

func TestGoogleTokenGoesToTheGateway(t *testing.T) {
	ambientFirstPartyEnv(t)
	g := newGateway(t)
	resp := configure(t, map[string]string{
		"platform": "google_cloud", "google_cloud_project": "proj", "workspace_id": testWorkspace,
		"auth_token": "google-token",
	})
	if got := g.call(t, resp).Header.Get("Authorization"); got != "Bearer google-token" {
		t.Errorf("Authorization = %q", got)
	}
}

// bedrockBlock is the smallest block for Amazon Bedrock, with extra on top.
func bedrockBlock(extra map[string]string) map[string]string {
	attrs := map[string]string{"platform": "bedrock", "aws_region": "us-east-1", "aws_account_id": "unchecked"}
	for k, v := range extra {
		attrs[k] = v
	}
	return attrs
}

// Amazon Bedrock has no route that names a workspace or an organization.
func TestABedrockBlockConfiguresWithoutARequest(t *testing.T) {
	ambientFirstPartyEnv(t)
	awsCredentials(t)
	g := newGateway(t)

	resp := configure(t, bedrockBlock(nil))

	if errs := errorSummaries(resp); len(errs) != 0 {
		t.Fatalf("errors = %v", errs)
	}
	if len(g.requests) != 0 {
		t.Errorf("Configure sent %s %s", g.requests[0].Method, g.requests[0].URL)
	}
}

func TestBedrockCredentialsSignRequests(t *testing.T) {
	ambientFirstPartyEnv(t)
	awsCredentials(t)
	g := newGateway(t)

	r := g.callBedrock(t, configure(t, bedrockBlock(map[string]string{"workspace_id": "proj_example"})))

	if got := r.Host + r.URL.Path; got != "bedrock.us-east-1.amazonaws.com/anthropic/v1/agents" {
		t.Errorf("the request went to %s", got)
	}
	verifySigV4(t, r, nil, "bedrock")
	for _, signed := range []string{"anthropic-workspace-id", "x-stainless-lang"} {
		if auth := r.Header.Get("Authorization"); !strings.Contains(auth, signed) {
			t.Errorf("the signature leaves out %s: %q", signed, auth)
		}
	}
	if got := r.Header.Get("X-Stainless-Lang"); got != "terraform" {
		t.Errorf("X-Stainless-Lang = %q: the provider has to identify itself ahead of signing", got)
	}
	if got := r.Header.Get("X-Ambient"); got != "" {
		t.Errorf("ANTHROPIC_CUSTOM_HEADERS reached Amazon Bedrock: %q", got)
	}
}

func TestABedrockProjectGoesWithTheRequest(t *testing.T) {
	for name, tc := range map[string]struct {
		extra map[string]string
		want  []string
	}{
		"a project":        {map[string]string{"workspace_id": "proj_example"}, []string{"proj_example"}},
		"no project":       {nil, nil},
		"an empty project": {map[string]string{"workspace_id": ""}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			ambientFirstPartyEnv(t)
			awsCredentials(t)
			g := newGateway(t)

			r := g.callBedrock(t, configure(t, bedrockBlock(tc.extra)))

			if got := r.Header.Values("Anthropic-Workspace-Id"); !slices.Equal(got, tc.want) {
				t.Errorf("Anthropic-Workspace-Id = %q, want %q", got, tc.want)
			}
		})
	}
}

// The client adds the token after it builds the request that its error carries.
func TestABedrockSessionTokenIsHiddenInAnAPIError(t *testing.T) {
	isolateEnv(t)
	awsCredentials(t)
	t.Setenv("AWS_SESSION_TOKEN", "session-token")
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"` + r.Header.Get("X-Amz-Security-Token") + ` was refused"}}`))
	}))
	t.Cleanup(api.Close)
	routeGatewayTo(t, api.URL)
	resp := configure(t, bedrockBlock(nil))
	data, ok := resp.ResourceData.(*platform.ProviderData)
	if !ok {
		t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
	}

	_, err := data.Client.Beta.Bedrock.Agents.List(context.Background(), anthropic.BetaBedrockAgentListParams{})

	if got := strings.Join(strings.Fields(logging.ErrorDetail(err, nil)), " "); strings.Contains(got, "session-token") || !strings.Contains(got, "[REDACTED] was refused") {
		t.Errorf("detail = %s", got)
	}
}

// The Go SDK's client for each platform follows that platform's variable, and
// would send the run's credentials there.
func TestAnEndpointInTheEnvironmentIsRefused(t *testing.T) {
	for name, attrs := range map[string]map[string]string{
		"ANTHROPIC_AWS_BASE_URL":          {"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "111122223333", "workspace_id": testWorkspace},
		"ANTHROPIC_GOOGLE_CLOUD_BASE_URL": {"platform": "google_cloud", "google_cloud_project": "proj", "workspace_id": testWorkspace, "auth_token": "google-token"},
		"ANTHROPIC_BEDROCK_BASE_URL":      bedrockBlock(map[string]string{"aws_account_id": "111122223333"}),
	} {
		t.Run(name, func(t *testing.T) {
			isolateEnv(t)
			awsCredentials(t)
			g := newGateway(t)
			// The account check comes before the client, and must not run either.
			stubRoutes.sts = g.URL
			t.Cleanup(func() { stubRoutes.sts = "" })
			t.Setenv(name, g.URL)

			resp := configure(t, attrs)

			if errs := errorSummaries(resp); len(errs) != 1 || !strings.HasPrefix(errs[0], "Cannot use this endpoint: ") || !strings.Contains(errs[0], name) {
				t.Fatalf("errors = %v", errs)
			}
			if resp.ResourceData != nil || resp.DataSourceData != nil {
				t.Error("Configure handed resources a client")
			}
			if len(g.requests) != 0 {
				t.Errorf("Configure sent %s %s", g.requests[0].Method, g.requests[0].URL)
			}
		})
	}
}

// The key would go in place of the AWS credentials, whatever the block says, and
// Claude Managed Agents doesn't accept one.
func TestABedrockKeyInTheEnvironmentIsRefused(t *testing.T) {
	for name, extra := range map[string]map[string]string{
		"unchecked":                            nil,
		"unchecked, with a profile":            {"aws_profile": "work"},
		"an account to check":                  {"aws_account_id": "111122223333"},
		"an account to check, with a profile":  {"aws_account_id": "111122223333", "aws_profile": "work"},
		"an account that is not an account ID": {"aws_account_id": "123"},
	} {
		t.Run(name, func(t *testing.T) {
			isolateEnv(t)
			awsCredentials(t)
			t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "bedrock-key")
			g := newGateway(t)
			// The account check comes before the client, and must not run either.
			stubRoutes.sts = g.URL
			t.Cleanup(func() { stubRoutes.sts = "" })

			resp := configure(t, bedrockBlock(extra))

			want := "Cannot use an Amazon Bedrock API key: Claude Managed Agents on Amazon Bedrock doesn't accept an API key, and AWS_BEARER_TOKEN_BEDROCK is set. Unset it to use your AWS credentials."
			if errs := errorSummaries(resp); !slices.Equal(errs, []string{want}) {
				t.Fatalf("errors = %q", errs)
			}
			if resp.ResourceData != nil || resp.DataSourceData != nil {
				t.Error("Configure handed resources a client")
			}
			if len(g.requests) != 0 {
				t.Errorf("Configure sent %s %s", g.requests[0].Method, g.requests[0].URL)
			}
		})
	}
}

// A machine can export both keys, and each platform looks only at its own.
func TestTheOtherPlatformsKeyIsIgnored(t *testing.T) {
	for variable, tc := range map[string]struct {
		attrs   map[string]string
		service string
	}{
		"AWS_BEARER_TOKEN_BEDROCK": {map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "111122223333", "workspace_id": testWorkspace}, "aws-external-anthropic"},
		"ANTHROPIC_AWS_API_KEY":    {bedrockBlock(map[string]string{"aws_account_id": "111122223333"}), "bedrock"},
	} {
		t.Run(variable, func(t *testing.T) {
			isolateEnv(t)
			awsCredentials(t)
			t.Setenv(variable, "other-key")
			fakeSTS(t, "111122223333")
			g := newGateway(t)

			verifySigV4(t, g.call(t, configure(t, tc.attrs)), nil, tc.service)
		})
	}
}

// On the AWS gateway a key is a supported credential, so the block can keep it.
func TestAnAWSKeyWithAnAccountToCheckIsRefused(t *testing.T) {
	isolateEnv(t)
	routeGatewayTo(t, "http://127.0.0.1:9")

	resp := configure(t, map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "111122223333", "workspace_id": testWorkspace, "api_key": "k"})

	want := `AWS account check failed: aws_account_id = 111122223333 cannot be verified with an API key (api_key, auth_token, or ANTHROPIC_AWS_API_KEY). Use AWS credentials, or set aws_account_id = "unchecked"`
	if errs := errorSummaries(resp); len(errs) != 1 || strings.Join(strings.Fields(errs[0]), " ") != want {
		t.Errorf("errors = %v", errs)
	}
}

// State records these, so a block that changes one of them is refused.
func TestABedrockBlockSaysWhereItActs(t *testing.T) {
	isolateEnv(t)
	awsCredentials(t)
	fakeSTS(t, "111122223333")

	resp := configure(t, bedrockBlock(map[string]string{"aws_account_id": "111122223333", "workspace_id": "proj_example"}))

	data, ok := resp.ResourceData.(*platform.ProviderData)
	if !ok {
		t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
	}
	got := platform.ProviderData{Platform: data.Platform, AWSAccountID: data.AWSAccountID, Location: data.Location, WorkspaceID: data.WorkspaceID}
	if want := (platform.ProviderData{Platform: platform.Bedrock, AWSAccountID: "111122223333", Location: "us-east-1/proj_example"}); got != want {
		t.Errorf("ProviderData = %+v, want %+v", got, want)
	}
}

// A gateway gets the provider block's betas after the request's own, as the
// Anthropic API does.
func TestProviderBetasGoToTheGateway(t *testing.T) {
	for name, block := range map[string]map[string]string{
		"aws": {
			"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked",
			"workspace_id": testWorkspace, "api_key": "gateway-key", "betas": "all-1,all-2",
		},
		"google_cloud": {
			"platform": "google_cloud", "google_cloud_project": "proj", "workspace_id": testWorkspace,
			"auth_token": "google-token", "betas": "all-1,all-2",
		},
	} {
		t.Run(name, func(t *testing.T) {
			ambientFirstPartyEnv(t)
			g := newGateway(t)
			resp := configure(t, block)
			data, ok := resp.ResourceData.(*platform.ProviderData)
			if !ok {
				t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
			}
			if _, err := data.Client.Beta.Skills.List(context.Background(), anthropic.BetaSkillListParams{Betas: []string{"own-1"}}); err != nil {
				t.Fatal(err)
			}
			g.mu.Lock()
			defer g.mu.Unlock()
			if got := g.requests[len(g.requests)-1].Header.Values("Anthropic-Beta"); !slices.Equal(got, []string{"own-1,all-1,all-2"}) {
				t.Errorf("Anthropic-Beta = %q", got)
			}
		})
	}
}

func TestPlatformSettingsAreChecked(t *testing.T) {
	aws := func(extra map[string]string) map[string]string {
		attrs := map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace, "api_key": "k"}
		for k, v := range extra {
			attrs[k] = v
		}
		return attrs
	}
	for name, tc := range map[string]struct {
		attrs   map[string]string
		summary string
	}{
		"aws needs a region":             {map[string]string{"platform": "aws", "aws_account_id": "unchecked", "workspace_id": testWorkspace}, "Missing required setting"},
		"aws needs an account":           {map[string]string{"platform": "aws", "aws_region": "us-east-1", "workspace_id": testWorkspace}, "Missing required setting"},
		"aws needs a workspace":          {map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked"}, "Missing required setting"},
		"google needs a project":         {map[string]string{"platform": "google_cloud", "workspace_id": testWorkspace}, "Missing required setting"},
		"no organization_id on aws":      {aws(map[string]string{"organization_id": testOrg}), "Setting not available on this platform"},
		"no profile on aws":              {aws(map[string]string{"profile": "work"}), "Setting not available on this platform"},
		"no key on google":               {map[string]string{"platform": "google_cloud", "google_cloud_project": "p", "workspace_id": testWorkspace, "api_key": "k"}, "Setting not available on this platform"},
		"no aws settings on 1p":          {map[string]string{"organization_id": testOrg, "aws_region": "us-east-1"}, "Setting not available on this platform"},
		"no google settings on 1p":       {map[string]string{"organization_id": testOrg, "google_cloud_project": "p"}, "Setting not available on this platform"},
		"one aws credential":             {aws(map[string]string{"auth_token": "t"}), "Conflicting credentials"},
		"one 1p credential":              {map[string]string{"organization_id": testOrg, "api_key": "k", "auth_token": "t"}, "Conflicting credentials"},
		"an unknown platform":            {map[string]string{"platform": unknown}, "platform must be known"},
		"an unknown region":              {aws(map[string]string{"aws_region": unknown}), "aws_region must be known"},
		"no base_url on aws":             {aws(map[string]string{"api_key": "k", "base_url": "https://proxy.example.com"}), "Setting not available on this platform"},
		"no loopback base_url":           {aws(map[string]string{"base_url": "http://127.0.0.1:9"}), "Setting not available on this platform"},
		"no base_url on google":          {map[string]string{"platform": "google_cloud", "google_cloud_project": "p", "workspace_id": testWorkspace, "base_url": "https://claude.googleapis.com"}, "Setting not available on this platform"},
		"a refused value still unknown":  {aws(map[string]string{"google_cloud_project": unknown}), "Setting not available on this platform"},
		"a first-party refusal, unknown": {map[string]string{"organization_id": "unchecked", "api_key": "k", "aws_region": unknown}, "Setting not available on this platform"},
		"an empty key":                   {aws(map[string]string{"api_key": ""}), "Empty credential"},
		"an empty aws_profile":           {map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace, "aws_profile": ""}, "Empty credential"},
		"a blank aws_profile":            {map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace, "aws_profile": "  "}, "Empty credential"},
		"a malformed workspace":          {aws(map[string]string{"workspace_id": "nope"}), "Invalid workspace_id"},
		"a malformed google workspace":   {map[string]string{"platform": "google_cloud", "google_cloud_project": "p", "workspace_id": "nope"}, "Invalid workspace_id"},
		"a malformed account":            {aws(map[string]string{"aws_account_id": "123"}), "AWS account check failed"},
		"a key cannot prove an account":  {aws(map[string]string{"aws_account_id": "111122223333"}), "AWS account check failed"},
		"1p still needs organization_id": {map[string]string{"api_key": "k"}, "Missing or invalid organization_id"},
		"bedrock needs a region":         {map[string]string{"platform": "bedrock", "aws_account_id": "unchecked"}, "Missing required setting"},
		"bedrock needs an account":       {map[string]string{"platform": "bedrock", "aws_region": "us-east-1"}, "Missing required setting"},
		"no organization_id on bedrock":  {bedrockBlock(map[string]string{"organization_id": testOrg}), "Setting not available on this platform"},
		"no profile on bedrock":          {bedrockBlock(map[string]string{"profile": "work"}), "Setting not available on this platform"},
		"no key on bedrock":              {bedrockBlock(map[string]string{"api_key": "k"}), "Setting not available on this platform"},
		"no token on bedrock":            {bedrockBlock(map[string]string{"auth_token": "t"}), "Setting not available on this platform"},
		"no base_url on bedrock":         {bedrockBlock(map[string]string{"base_url": "https://proxy.example.com"}), "Setting not available on this platform"},
		"no google settings on bedrock":  {bedrockBlock(map[string]string{"google_cloud_project": "p"}), "Setting not available on this platform"},
		"an unknown bedrock project":     {bedrockBlock(map[string]string{"workspace_id": unknown}), "workspace_id must be known"},
		"a bedrock region is a name":     {bedrockBlock(map[string]string{"aws_region": "us-east-1.example.com/"}), "Cannot use this endpoint"},
		"a malformed bedrock account":    {bedrockBlock(map[string]string{"aws_account_id": "123"}), "AWS account check failed"},
		"an empty bedrock aws_profile":   {bedrockBlock(map[string]string{"aws_profile": ""}), "Empty credential"},
		"a blank bedrock aws_profile":    {bedrockBlock(map[string]string{"aws_profile": "  "}), "Empty credential"},
	} {
		t.Run(name, func(t *testing.T) {
			isolateEnv(t)
			// A row whose rule stops firing must fail here, not go on to the real
			// gateway with the machine's own AWS credentials.
			awsCredentials(t)
			routeGatewayTo(t, "http://127.0.0.1:9")
			resp := configure(t, tc.attrs)
			if errs := errorSummaries(resp); len(errs) == 0 || !strings.HasPrefix(errs[0], tc.summary+": ") {
				t.Fatalf("errors = %v, want %q first", errs, tc.summary)
			}
			if resp.ResourceData != nil {
				t.Error("Configure handed resources a client")
			}
		})
	}
}

// A variable is unknown at validate time, so one that turns out null must not
// trip a refusal there.
func TestUnknownValuesPassValidation(t *testing.T) {
	ctx := context.Background()
	p := internal.NewProvider("test")().(provider.ProviderWithConfigValidators)
	sch := internal.ProviderSchema(ctx)
	objType := sch.Type().TerraformType(ctx).(tftypes.Object)
	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, tftypes.UnknownValue)
	}
	vals["organization_id"] = tftypes.NewValue(tftypes.String, nil)
	for _, plat := range []string{"aws", "bedrock"} {
		vals["platform"] = tftypes.NewValue(tftypes.String, plat)
		req := provider.ValidateConfigRequest{Config: tfsdk.Config{Schema: sch, Raw: tftypes.NewValue(objType, vals)}}
		for _, v := range p.ConfigValidators(ctx) {
			var resp provider.ValidateConfigResponse
			v.ValidateProvider(ctx, req, &resp)
			if resp.Diagnostics.HasError() {
				t.Errorf("%s, %T: %v", plat, v, resp.Diagnostics)
			}
		}
	}
}

// `terraform validate` reports an empty aws_profile written as a literal, and
// still accepts one that is named, left out, or not known yet.
func TestAWSProfileAtValidate(t *testing.T) {
	block := func(profile ...string) map[string]string {
		attrs := map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "111122223333", "workspace_id": testWorkspace}
		if len(profile) > 0 {
			attrs["aws_profile"] = profile[0]
		}
		return attrs
	}
	if diags := validate(block("")); diags.ErrorsCount() != 1 || diags.Errors()[0].Summary() != "Empty credential" {
		t.Errorf("empty: %v", diags)
	}
	for name, attrs := range map[string]map[string]string{"named": block("dev"), "left out": block(), "unknown": block(unknown)} {
		if diags := validate(attrs); diags.HasError() {
			t.Errorf("%s: %v", name, diags)
		}
	}
	// Where the setting is refused outright, advice to give it a value would mislead.
	diags := validate(map[string]string{"platform": "google_cloud", "google_cloud_project": "p", "workspace_id": testWorkspace, "aws_profile": ""})
	if diags.ErrorsCount() != 1 || diags.Errors()[0].Summary() != "Setting not available on this platform" {
		t.Errorf("google_cloud: %v", diags)
	}
}

func TestAWorkspaceTheGatewayDoesNotServeIsRefused(t *testing.T) {
	isolateEnv(t)
	for status, wantRefused := range map[int]bool{http.StatusNotFound: true, http.StatusUnauthorized: true, http.StatusForbidden: false} {
		g := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"x","message":"no"}}`))
		}))
		t.Cleanup(g.Close)
		routeGatewayTo(t, g.URL)
		resp := configure(t, map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace, "api_key": "k"})
		errs := errorSummaries(resp)
		if refused := len(errs) == 1 && strings.HasPrefix(errs[0], "Workspace check failed: "); refused != wantRefused {
			t.Errorf("status %d: errors = %v", status, errs)
		}
	}
}

func TestAGatewayAnsweringForAnotherWorkspaceIsRefused(t *testing.T) {
	isolateEnv(t)
	g := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-workspace-id", "wrkspc_01elsewhere")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	t.Cleanup(g.Close)
	routeGatewayTo(t, g.URL)
	resp := configure(t, map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace, "api_key": "k"})
	if errs := errorSummaries(resp); len(errs) != 1 || !strings.HasPrefix(errs[0], "Workspace check failed: ") {
		t.Fatalf("errors = %v", errs)
	}
}

// A block like this worked before `platform` existed, so it still configures.
func TestFirstPartyBlockOnAGatewayIsWarned(t *testing.T) {
	isolateEnv(t)
	resp := configure(t, map[string]string{"organization_id": "unchecked", "api_key": "k", "base_url": "https://aws-external-anthropic.us-east-1.api.aws"})
	if errs := errorSummaries(resp); len(errs) != 0 {
		t.Fatalf("errors = %v", errs)
	}
	warned := false
	for _, d := range resp.Diagnostics.Warnings() {
		warned = warned || d.Summary() == "base_url is a gateway"
	}
	if !warned {
		t.Errorf("no warning: %v", resp.Diagnostics)
	}
}

// verifySigV4 recomputes the signature from what reached the server, with the
// headers it names, so a header changed after signing fails.
func verifySigV4(t *testing.T, r *http.Request, body []byte, service string) {
	t.Helper()
	auth := r.Header.Get("Authorization")
	fields := regexp.MustCompile(`SignedHeaders=([^,]+), Signature=([0-9a-f]+)`).FindStringSubmatch(auth)
	if fields == nil {
		t.Fatalf("Authorization = %q, want a SigV4 signature", auth)
	}
	signed, _ := http.NewRequest(r.Method, "http://"+r.Host+r.URL.RequestURI(), nil)
	signed.Host = r.Host
	signed.ContentLength = int64(len(body))
	for _, name := range strings.Split(fields[1], ";") {
		if name != "host" {
			signed.Header[http.CanonicalHeaderKey(name)] = r.Header.Values(name)
		}
	}
	when, err := time.Parse("20060102T150405Z", r.Header.Get("X-Amz-Date"))
	if err != nil {
		t.Fatal(err)
	}
	creds := awssdk.Credentials{AccessKeyID: "AKIAFAKE", SecretAccessKey: "secret"}
	hash := sha256.Sum256(body)
	if err := v4.NewSigner().SignHTTP(context.Background(), creds, signed, hex.EncodeToString(hash[:]), service, "us-east-1", when); err != nil {
		t.Fatal(err)
	}
	if got := signed.Header.Get("Authorization"); !strings.HasSuffix(got, "Signature="+fields[2]) {
		t.Errorf("the signature does not match what reached the server: signed %s, recomputed %q", fields[1], got)
	}
}

// fakeSTS answers GetCallerIdentity for one account.
func fakeSTS(t *testing.T, account string) {
	t.Helper()
	sts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/xml")
		_, _ = w.Write([]byte(`<GetCallerIdentityResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/"><GetCallerIdentityResult><Account>` + account + `</Account></GetCallerIdentityResult></GetCallerIdentityResponse>`))
	}))
	t.Cleanup(sts.Close)
	stubRoutes.sts = sts.URL
	t.Cleanup(func() { stubRoutes.sts = "" })
}

func awsCredentials(t *testing.T) {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_DEFAULT_PROFILE", "")
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "none"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(t.TempDir(), "none"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
}

func TestAWSAccountIsVerified(t *testing.T) {
	isolateEnv(t)
	awsCredentials(t)
	fakeSTS(t, "111122223333")
	g := newGateway(t)
	for service, attrs := range map[string]map[string]string{
		"aws-external-anthropic": {"platform": "aws", "aws_region": "us-east-1", "workspace_id": testWorkspace},
		"bedrock":                {"platform": "bedrock", "aws_region": "us-east-1"},
	} {
		attrs["aws_account_id"] = "111122223333"
		verifySigV4(t, g.call(t, configure(t, attrs)), nil, service)

		attrs["aws_account_id"] = "999988887777"
		resp := configure(t, attrs)
		if errs := errorSummaries(resp); len(errs) != 1 || !strings.Contains(errs[0], "belong to account 111122223333") || resp.ResourceData != nil {
			t.Fatalf("%s: errors = %v", attrs["platform"], errs)
		}
	}
}

// Configure's context ends with Configure, and Application Default Credentials
// fetch their tokens long after that.
func TestGoogleDefaultCredentialsOutliveConfigure(t *testing.T) {
	isolateEnv(t)
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"adc-token","token_type":"Bearer","expires_in":3600}`))
	}))
	t.Cleanup(tokens.Close)
	file := filepath.Join(t.TempDir(), "adc.json")
	if err := os.WriteFile(file, []byte(`{"type":"authorized_user","client_id":"c","client_secret":"s","refresh_token":"r","token_uri":"`+tokens.URL+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", file)
	g := newGateway(t)

	ctx, cancel := context.WithCancel(context.Background())
	client, err := platform.NewClient(ctx, platform.Settings{Platform: platform.GoogleCloud, GoogleCloudProject: "proj", WorkspaceID: testWorkspace}, option.WithHTTPClient(&http.Client{Transport: stubRoutes}))
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	var out any
	if err := client.Get(context.Background(), "v1/agents", nil, &out); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	r := g.requests[len(g.requests)-1]
	if got := r.Header.Get("Authorization"); got != "Bearer adc-token" {
		t.Errorf("Authorization = %q", got)
	}
	if !strings.Contains(r.URL.Path, "/workspaces/"+testWorkspace+"/") {
		t.Errorf("path = %q, want the workspace in it", r.URL.Path)
	}
}
