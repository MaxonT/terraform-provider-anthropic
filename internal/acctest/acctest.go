// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package acctest is the shared harness for the provider's acceptance tests.
//
// Acceptance tests drive real Terraform runs against the live Anthropic API,
// so they are opt-in: they only execute when TF_ACC=1 is set, and PreCheck
// refuses to run without credentials. They create, mutate, and destroy real
// resources — point them at a scratch/test organization, never production.
package acctest

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// ProtoV6ProviderFactories wires the in-process provider into the
// terraform-plugin-testing harness, so tests exercise the exact provider a
// user would run rather than a stub.
var ProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"anthropic": providerserver.NewProtocol6WithError(internal.NewProvider("test")()),
}

// PreCheck fails the test up front when no credential source is present,
// rather than letting every step time out or 401. The provider walks the
// SDK's default credential chain (API key, auth token, ANTHROPIC_PROFILE, or
// OIDC federation), so any one of them suffices. So does
// TF_ACC_PROVIDER_SETTINGS, because the settings can name a credential.
func PreCheck(t *testing.T) {
	t.Helper()
	for _, env := range []string{
		"ANTHROPIC_API_KEY",
		"ANTHROPIC_AUTH_TOKEN",
		"ANTHROPIC_PROFILE",
		"ANTHROPIC_FEDERATION_RULE_ID",
		"TF_ACC_PROVIDER_SETTINGS",
	} {
		if os.Getenv(env) != "" {
			return
		}
	}
	t.Fatal("acceptance tests need credentials: set ANTHROPIC_API_KEY, " +
		"ANTHROPIC_AUTH_TOKEN, ANTHROPIC_PROFILE, or OIDC federation env vars " +
		"pointing at a scratch organization, or name them in TF_ACC_PROVIDER_SETTINGS")
}

// ProviderConfig is the provider block every acceptance configuration starts
// with. The provider requires organization_id in configuration (it never
// reads it from the environment); the test harness fills it from
// TF_ACC_ORGANIZATION_ID so the same tests run against any scratch
// organization (or "unchecked" to run them without the organization check).
// TF_ACC_PROVIDER_SETTINGS, when set, is the whole body of the block instead.
func ProviderConfig(t *testing.T) string {
	t.Helper()
	if settings := os.Getenv("TF_ACC_PROVIDER_SETTINGS"); settings != "" {
		return `
provider "anthropic" {
` + settings + `
}
`
	}
	org := os.Getenv("TF_ACC_ORGANIZATION_ID")
	if org == "" {
		if os.Getenv("TF_ACC") == "" {
			// Not an acceptance run: resource.Test skips before the config is used.
			return ""
		}
		t.Fatal("acceptance tests need TF_ACC_ORGANIZATION_ID set to the scratch organization's UUID " +
			"(the provider pins every run to it and verifies the credentials belong to it)")
	}
	return `
provider "anthropic" {
  organization_id = "` + org + `"
}
`
}

// ProviderConfigWith is ProviderConfig with another value for one of its
// settings. A block that leaves the setting out or unchecked has nothing there
// to get wrong, so the test skips.
func ProviderConfigWith(t *testing.T, setting, value string) string {
	t.Helper()
	line := settingLine(setting)
	config := ProviderConfig(t)
	if found := line.FindStringSubmatch(config); found == nil || found[2] == "unchecked" {
		t.Skipf("this test needs TF_ACC_PROVIDER_SETTINGS to pin %s", setting)
	}
	return line.ReplaceAllString(config, `${1}"`+value+`"`)
}

// settingLine matches a setting's line in a provider block: the text before
// the value, then the value.
func settingLine(setting string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^(\s*` + setting + `\s*=\s*)"(.*)"`)
}

// AdminPreCheck gates the acceptance tests for organization-level resources.
// Besides TF_ACC=1 they need TF_ACC_ADMIN=1, for two reasons: they need an
// organization admin's `ant auth login --scope org:admin` profile, because the
// service account and federation endpoints reject Admin API keys, and
// destroying what they create archives it permanently. Run them only against a
// scratch organization. TF_ACC_ORGANIZATION_ID must be that organization's
// UUID, never "unchecked", so credentials for any other organization stop the
// run before anything is created. TF_ACC_PROVIDER_SETTINGS must not say
// "unchecked" either.
func AdminPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC_ADMIN") == "" {
		t.Skip("organization-level acceptance tests need TF_ACC_ADMIN=1, an org:admin login profile " +
			"and a scratch organization, because destroy archives what they create permanently")
	}
	if os.Getenv("TF_ACC_ORGANIZATION_ID") == "unchecked" {
		t.Fatal("organization-level acceptance tests refuse TF_ACC_ORGANIZATION_ID=unchecked: set it to the scratch " +
			"organization's UUID so the provider checks that the credentials belong to it before creating anything")
	}
	if settingsUnchecked() {
		t.Fatal("organization-level acceptance tests refuse \"unchecked\" in TF_ACC_PROVIDER_SETTINGS: pin the run to the " +
			"scratch organization so the provider checks that the credentials belong to it before creating anything")
	}
	PreCheck(t)
}

func settingsUnchecked() bool {
	return strings.Contains(strings.ToLower(os.Getenv("TF_ACC_PROVIDER_SETTINGS")), "unchecked")
}

// PlatformPreCheck gates the acceptance tests of what a provider block does
// only on some platforms. They skip unless TF_ACC_PROVIDER_SETTINGS sets
// platform to one of those named.
func PlatformPreCheck(t *testing.T, platforms ...string) {
	t.Helper()
	setting := regexp.MustCompile(`(?m)^\s*platform\s*=\s*"(` + strings.Join(platforms, "|") + `)"`)
	if !setting.MatchString(os.Getenv("TF_ACC_PROVIDER_SETTINGS")) {
		t.Skip("this test needs TF_ACC_PROVIDER_SETTINGS to set platform to one of: " + strings.Join(platforms, ", "))
	}
}

// BedrockClient reaches the Amazon Bedrock project that TF_ACC_PROVIDER_SETTINGS
// names, for what a test checks or cleans up outside Terraform. The test skips
// on any other platform.
func BedrockClient(t *testing.T) *anthropic.Client {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests need TF_ACC=1")
	}
	PlatformPreCheck(t, "bedrock")
	settings, err := bedrockSettings(os.Getenv("TF_ACC_PROVIDER_SETTINGS"))
	if err != nil {
		t.Fatal(err)
	}
	client, err := platform.NewClient(context.Background(), settings)
	if err != nil {
		t.Fatal(err)
	}
	return &client
}

// bedrockSettings reads the body of a provider block on Amazon Bedrock. Like the
// provider, it refuses a region that is no region's name, another endpoint in
// the environment and an API key there, so that a test's own client goes where
// the provider's does.
func bedrockSettings(block string) (platform.Settings, error) {
	value := func(setting string) string {
		if found := settingLine(setting).FindStringSubmatch(block); found != nil {
			return found[2]
		}
		return ""
	}
	settings := platform.Settings{
		Platform:    platform.Bedrock,
		AWSRegion:   value("aws_region"),
		AWSProfile:  value("aws_profile"),
		WorkspaceID: value("workspace_id"),
	}
	if _, err := settings.CheckEndpoint(); err != nil {
		return settings, err
	}
	if settings.HasBedrockKey() {
		return settings, errors.New("AWS_BEARER_TOKEN_BEDROCK is set, and Claude Managed Agents on Amazon Bedrock doesn't accept an API key: unset it")
	}
	return settings, nil
}

// BedrockRoleARN is the IAM role the tests give their Amazon Bedrock agents,
// from TF_ACC_BEDROCK_ROLE_ARN. To set it on an agent, the credentials must be an
// IAM role's, in the same account, with iam:PassRole on it. Tests that need one
// skip without it.
func BedrockRoleARN(t *testing.T) string {
	t.Helper()
	arn := os.Getenv("TF_ACC_BEDROCK_ROLE_ARN")
	if arn == "" {
		t.Skip("this test needs TF_ACC_BEDROCK_ROLE_ARN set to an IAM role that an agent on Amazon Bedrock can run as")
	}
	if strings.Count(arn, ":") < 5 {
		t.Fatal("TF_ACC_BEDROCK_ROLE_ARN must be the role's ARN, such as arn:aws:iam::111122223333:role/AgentRole")
	}
	return arn
}

// OrganizationID is the scratch organization's UUID from TF_ACC_ORGANIZATION_ID,
// or empty when the run uses "unchecked".
func OrganizationID() string {
	if org := os.Getenv("TF_ACC_ORGANIZATION_ID"); org != "unchecked" {
		return org
	}
	return ""
}

// EnterprisePreCheck gates the acceptance tests for the Claude Enterprise
// admin resources (RBAC groups, spend limits and their data sources). Besides
// TF_ACC=1 they need TF_ACC_ENTERPRISE=1 and credentials for a Claude
// Enterprise scratch organization: those endpoints answer 404 for a Console
// organization, and the tests change group membership and a member's spend
// limit. Neither TF_ACC_ORGANIZATION_ID nor TF_ACC_PROVIDER_SETTINGS may say
// "unchecked".
func EnterprisePreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC_ENTERPRISE") == "" {
		t.Skip("enterprise acceptance tests need TF_ACC_ENTERPRISE=1 and credentials for a Claude Enterprise scratch organization")
	}
	if os.Getenv("TF_ACC_ORGANIZATION_ID") == "unchecked" {
		t.Fatal("enterprise acceptance tests refuse TF_ACC_ORGANIZATION_ID=unchecked: set it to the scratch " +
			"organization's UUID so the provider checks that the credentials belong to it before changing anything")
	}
	if settingsUnchecked() {
		t.Fatal("enterprise acceptance tests refuse \"unchecked\" in TF_ACC_PROVIDER_SETTINGS: pin the run to the " +
			"scratch organization so the provider checks that the credentials belong to it before changing anything")
	}
	PreCheck(t)
}

// TunnelPreCheck gates the acceptance tests for MCP tunnels and their
// certificates. Besides TF_ACC=1 they need TF_ACC_TUNNELS=1, because no other
// test's credentials work: the API takes only a workload identity federation
// token with the scope `workspace:manage_tunnels` or `org:admin`, from an
// organization that has tunnels enabled. Destroy archives what they create
// permanently, so neither TF_ACC_ORGANIZATION_ID nor TF_ACC_PROVIDER_SETTINGS
// may say "unchecked".
func TunnelPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC_TUNNELS") == "" {
		t.Skip("tunnel acceptance tests need TF_ACC_TUNNELS=1, a workload identity federation profile that may manage " +
			"tunnels and a scratch organization, because destroy archives what they create permanently")
	}
	if os.Getenv("TF_ACC_ORGANIZATION_ID") == "unchecked" || settingsUnchecked() {
		t.Fatal("tunnel acceptance tests refuse \"unchecked\" in TF_ACC_ORGANIZATION_ID and TF_ACC_PROVIDER_SETTINGS: pin the run to " +
			"the scratch organization so the provider checks that the credentials belong to it before creating anything")
	}
	PreCheck(t)
}

// UserID is the member the enterprise tests add to a group and set a spend
// limit for, from TF_ACC_USER_ID. Tests that need one skip without it.
func UserID(t *testing.T) string {
	t.Helper()
	id := os.Getenv("TF_ACC_USER_ID")
	if id == "" && os.Getenv("TF_ACC") != "" {
		t.Skip("this test needs TF_ACC_USER_ID set to a member of the scratch organization (user_...)")
	}
	return id
}
