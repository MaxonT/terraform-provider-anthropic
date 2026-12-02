// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

const (
	fakeKeys = `"AccessKeyId":"AKIAFAKE","SecretAccessKey":"fake-secret-access-key","SessionToken":"fake-session-token"`
	// Real keys under a Version that is text and not a number.
	unreadableKeys = `{"Version":"1",` + fakeKeys + `}`
	outputIsHidden = "the credential_process of your AWS profile did not print the JSON that AWS expects (Version has the wrong type). What it printed is hidden"
)

// credentialProcess makes `helper` the only AWS profile. Its credential_process
// prints what the returned function was last given.
func credentialProcess(t *testing.T) (prints func(string)) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the command is for sh")
	}
	write := func(name, content string) string {
		name = filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return name
	}
	output := write("output", "")
	awsCredentials(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")
	t.Setenv("AWS_CONFIG_FILE", write("config", "[profile helper]\ncredential_process = cat "+output+"\n"))
	return func(content string) {
		if err := os.WriteFile(output, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// checkOutputIsHidden takes the errors of a run whose credential_process printed
// unreadableKeys. A long line is broken to fit, so a key can be in two pieces.
func checkOutputIsHidden(t *testing.T, errs []string) {
	t.Helper()
	all := strings.Join(errs, "\n")
	if strings.Contains(strings.Join(strings.Fields(all), ""), "fake-") {
		t.Errorf("the error shows what the process printed:\n%s", all)
	}
	if len(errs) != 1 || !strings.Contains(strings.Join(strings.Fields(all), " "), outputIsHidden) {
		t.Errorf("errors = %q", errs)
	}
}

func helperBlocks(account string) map[string]map[string]string {
	return map[string]map[string]string{
		"aws":     {"platform": "aws", "aws_region": "us-east-1", "aws_profile": "helper", "aws_account_id": account, "workspace_id": testWorkspace},
		"bedrock": {"platform": "bedrock", "aws_region": "us-east-1", "aws_profile": "helper", "aws_account_id": account},
	}
}

// The account check is the first to load the credentials.
func TestTheAccountCheckHidesWhatACredentialProcessPrinted(t *testing.T) {
	for name, block := range helperBlocks("111122223333") {
		t.Run(name, func(t *testing.T) {
			isolateEnv(t)
			credentialProcess(t)(unreadableKeys)
			fakeSTS(t, "111122223333")
			g := newGateway(t)

			resp := configure(t, block)

			checkOutputIsHidden(t, errorSummaries(resp))
			if len(g.requests) != 0 || resp.ResourceData != nil {
				t.Errorf("the run went on: %d requests", len(g.requests))
			}
		})
	}
}

// With the account check off, the gateway's client loads them as it is built.
func TestTheGatewayClientHidesWhatACredentialProcessPrinted(t *testing.T) {
	isolateEnv(t)
	credentialProcess(t)(unreadableKeys)
	newGateway(t)

	resp := configure(t, helperBlocks("unchecked")["aws"])

	checkOutputIsHidden(t, errorSummaries(resp))
}

// Credentials that expire are loaded again in the middle of a run, and Amazon
// Bedrock's client loads them for its first request.
func TestARequestHidesWhatACredentialProcessPrinted(t *testing.T) {
	for name, block := range helperBlocks("unchecked") {
		t.Run(name, func(t *testing.T) {
			isolateEnv(t)
			prints := credentialProcess(t)
			prints(`{"Version":1,` + fakeKeys + `,"Expiration":"2020-01-01T00:00:00Z"}`)
			newGateway(t)
			resp := configure(t, block)
			data, ok := resp.ResourceData.(*platform.ProviderData)
			if !ok {
				t.Fatalf("ResourceData = %T: %v", resp.ResourceData, errorSummaries(resp))
			}
			prints(unreadableKeys)

			var out any
			err := data.Client.Get(context.Background(), "v1/agents", nil, &out)

			var errs []string
			for _, d := range apierror.Explain(err, nil).Errors() {
				errs = append(errs, d.Summary()+": "+d.Detail())
			}
			checkOutputIsHidden(t, errs)
		})
	}
}

// Nothing that the process printed is in these, and they say what to fix.
func TestOtherAWSCredentialErrorsAreShownAsTheyAre(t *testing.T) {
	for name, block := range helperBlocks("111122223333") {
		for want, change := range map[string]func(t *testing.T, prints func(string)){
			"wrong version in process output (not 1)": func(_ *testing.T, prints func(string)) {
				prints(`{"Version":2,` + fakeKeys + `}`)
			},
			"failed to get shared config profile, helper": func(t *testing.T, _ func(string)) {
				t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "none"))
			},
		} {
			t.Run(name+": "+want, func(t *testing.T) {
				isolateEnv(t)
				change(t, credentialProcess(t))
				fakeSTS(t, "111122223333")
				newGateway(t)

				errs := errorSummaries(configure(t, block))

				if got := strings.Join(strings.Fields(strings.Join(errs, "\n")), " "); len(errs) != 1 || !strings.HasSuffix(got, want) {
					t.Errorf("errors = %q", errs)
				}
			})
		}
	}
}
