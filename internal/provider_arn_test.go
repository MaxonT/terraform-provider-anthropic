// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// AWS says who was refused what in ARNs, and an agent's own ARNs are in the
// request that the answer is about.
func TestAnErrorShowsItsARNs(t *testing.T) {
	request := []byte(`{"name":"example","execution_identity":{"type":"aws_role","role_arn":"arn:aws:iam::111122223333:role/ExampleAgentRole"},` +
		`"mcp_servers":[{"type":"aws_agentcore_gateway","name":"one","gateway_arn":"arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5"}]}`)
	for about, message := range map[string]string{
		"a role":    "User: arn:aws:sts::111122223333:assumed-role/Deployer/ci is not authorized to perform: iam:PassRole on resource: arn:aws:iam::111122223333:role/ExampleAgentRole",
		"an agent":  "User: arn:aws:sts::111122223333:assumed-role/Deployer/ci is not authorized to perform: bedrock:CreateAgent on resource: arn:aws:bedrock:us-east-1:111122223333:agent/* because no identity-based policy allows the bedrock:CreateAgent action",
		"a key":     "The ciphertext refers to arn:aws:kms:us-east-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab, which is disabled",
		"a gateway": "mcp_servers.1.gateway_arn: duplicate gateway (same as an earlier entry)",
	} {
		for name, block := range map[string]map[string]string{
			"aws":     {"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace},
			"bedrock": bedrockBlock(nil),
		} {
			t.Run(name+": "+about, func(t *testing.T) {
				isolateEnv(t)
				awsCredentials(t)
				api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("content-type", "application/json")
					if r.Method == http.MethodPost {
						w.WriteHeader(http.StatusForbidden)
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]string{"type": "permission_error", "message": message}})
				}))
				t.Cleanup(api.Close)
				routeGatewayTo(t, api.URL)
				resp := configure(t, block)
				data, ok := resp.ResourceData.(*platform.ProviderData)
				if !ok {
					t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
				}

				var out any
				err := data.Client.Post(context.Background(), "v1/agents", nil, &out, option.WithRequestBody("application/json", request))

				// A long ARN is broken to fit the line.
				unbroken := func(s string) string { return strings.Join(strings.Fields(s), "") }
				diags := apierror.Explain(err, request)
				if len(diags) != 1 || !strings.Contains(unbroken(diags[0].Detail()), unbroken(message)) {
					t.Errorf("the API said %s\nand the error is %v", message, diags)
				}
			})
		}
	}
}
