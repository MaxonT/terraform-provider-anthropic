// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"strings"
	"testing"
)

// `aws:` ends as the scheme `ws:` does.
func TestAnARNIsNotAURL(t *testing.T) {
	for _, msg := range []string{
		"User: arn:aws:iam::111122223333:role/ci is not authorized in us-east-1 (aws:SourceArn)",
		"User: arn:aws:sts::111122223333:assumed-role/Deployer/ci is not authorized to perform: iam:PassRole on resource: arn:aws:iam::111122223333:role/ExampleAgentRole",
		"not authorized to perform: bedrock:CreateAgent on resource: arn:aws:bedrock:us-east-1:111122223333:agent/* because no identity-based policy allows the bedrock:CreateAgent action",
		"arn:aws:kms:us-east-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab is disabled",
		"arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5",
		"arn:aws:s3:::example-bucket/skills/* (ARN:AWS:S3:::EXAMPLE-BUCKET)",
		"arn:aws-us-gov:iam::111122223333:role/ci",
		`the condition "aws:PrincipalTag/team" = "aws:kms" is not met`,
		"built for windows:amd64",
	} {
		if got := scrubString(msg, urlSecrets(msg)); got != msg {
			t.Errorf("scrubbed = %s\n    want = %s", got, msg)
		}
	}
}

// An ARN that the request sent must not blank its words out of the answer.
func TestAnARNInARequestIsNoSecret(t *testing.T) {
	request := []byte(`{
		"execution_identity": {"type": "aws_role", "role_arn": "arn:aws:iam::111122223333:role/ExampleAgentRole"},
		"mcp_servers": [{"type": "aws_agentcore_gateway", "name": "one", "gateway_arn": "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5"}]
	}`)
	if got := SecretValues(request, "application/json"); len(got) != 0 {
		t.Errorf("secrets = %q", got)
	}
	const message = "mcp_servers.1.gateway_arn: duplicate gateway (same as an earlier entry)"
	answer := []byte(`{"type":"error","error":{"type":"invalid_request_error","message":"` + message + `"}}`)
	if got := RedactBody(answer, "application/json", SecretValues(request, "application/json")...); !strings.Contains(got, message) {
		t.Errorf("body = %s", got)
	}
}

func TestAURLIsHiddenWhereverItStarts(t *testing.T) {
	var texts []string
	for _, u := range []string{
		"ws://user:SECRET@example.com/x", "wss://example.com/SECRET?token=SECRET#SECRET", "WS://user:SECRET@example.com", "Wss://example.com/SECRET",
		"ws:user:SECRET@example.com", "wss:user:SECRET@example.com", `ws:\\user:SECRET@example.com`, "ws:/user:SECRET@example.com",
		"http://user:SECRET@example.com", "https://example.com/?token=SECRET", "HTTPS://example.com/#SECRET", "https:user:SECRET@example.com", "ftp://user:SECRET@example.com",
	} {
		for _, before := range []string{"", "dial ", "(", "[", "<", "{", `"`, "'", "`", "=", ":", ",", ";", "|", "/", "-", ".", "\n", "\t", "é"} {
			texts = append(texts, before+u)
		}
	}
	texts = append(texts,
		// Glued to a word, a scheme with slashes is still one.
		"urlws://user:SECRET@example.com", "urlwss://user:SECRET@example.com", "urlhttps://user:SECRET@example.com", "URLHTTP://user:SECRET@example.com",
		"aws://user:SECRET@example.com", "aws:/user:SECRET@example.com", "url_ws://user:SECRET@example.com", "9ws://user:SECRET@example.com",
		"urlhttps:user:SECRET@example.com", `urlhttps:\\user:SECRET@example.com`, "urlwss:user:SECRET@example.com",
		`urlws:\user:SECRET@example.com`, `urlws:\\user:SECRET@example.com`, `urlws:/\user:SECRET@example.com`, `URLWS:\\user:SECRET@example.com`,
		`aws:\user:SECRET@example.com`, `arn:aws:\\user:SECRET@example.com`, `url_ws:\\user:SECRET@example.com`, `9ws:\\user:SECRET@example.com`,
		// An ARN hides nothing that comes with it.
		"arn:aws:iam::111122223333:role/ci https://user:SECRET@example.com",
		"arn:aws:iam::111122223333:role/ci ws:user:SECRET@example.com",
		"arn:aws:iam::111122223333:role/ci,wss://example.com/SECRET",
		"arn:aws:s3:::example-bucket/https://user:SECRET@example.com",
		"arn:aws:s3:::example-bucket/ws://user:SECRET@example.com",
		"arn:aws:s3:::example-bucket//SECRET",
		"arn:aws:lambda:us-east-1:111122223333:function:f?url=wss://example.com/SECRET",
		"arn:aws://user:SECRET@example.com",
	)
	for _, text := range texts {
		if got := scrubString(text, nil); strings.Contains(got, "SECRET") {
			t.Errorf("%q is shown as %q", text, got)
		}
		if got := strings.Join(urlSecrets(text), " "); !strings.Contains(got, "SECRET") {
			t.Errorf("%q: secrets = %q", text, got)
		}
	}
}

// A secret is hidden for what it is, whatever it sits in.
func TestASecretInsideAnARNIsHidden(t *testing.T) {
	request := []byte(`{"token": "SECRET-1111", "endpoint": "https://user:SECRET-2222@example.com", "role_arn": "arn:aws:iam::111122223333:role/ci"}`)
	const msg = "arn:aws:iam::111122223333:role/SECRET-1111 and arn:aws:iam::111122223333:role/SECRET-2222 are not arn:aws:iam::111122223333:role/ci"
	got := scrubString(msg, SecretValues(request, "application/json"))
	if strings.Contains(got, "SECRET") || !strings.HasSuffix(got, "are not arn:aws:iam::111122223333:role/ci") {
		t.Errorf("scrubbed = %s", got)
	}
}
