// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package acctest

import (
	"strings"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

func TestPreCheckAcceptsProviderSettingsAlone(t *testing.T) {
	for _, env := range []string{
		"ANTHROPIC_API_KEY",
		"ANTHROPIC_AUTH_TOKEN",
		"ANTHROPIC_PROFILE",
		"ANTHROPIC_FEDERATION_RULE_ID",
	} {
		t.Setenv(env, "")
	}
	t.Setenv("TF_ACC_PROVIDER_SETTINGS", `  api_key = "dummy"`)
	PreCheck(t)
}

func TestProviderConfig(t *testing.T) {
	for name, tc := range map[string]struct {
		org, settings, want string
	}{
		"organization only": {
			org:  "unchecked",
			want: "\nprovider \"anthropic\" {\n  organization_id = \"unchecked\"\n}\n",
		},
		"settings only": {
			settings: "  organization_id = \"unchecked\"\n  base_url = \"http://127.0.0.1:1\"",
			want:     "\nprovider \"anthropic\" {\n  organization_id = \"unchecked\"\n  base_url = \"http://127.0.0.1:1\"\n}\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TF_ACC_ORGANIZATION_ID", tc.org)
			t.Setenv("TF_ACC_PROVIDER_SETTINGS", tc.settings)
			if got := ProviderConfig(t); got != tc.want {
				t.Errorf("ProviderConfig() = %q; want %q", got, tc.want)
			}
		})
	}
}

func TestSettingsUnchecked(t *testing.T) {
	for settings, want := range map[string]bool{
		"": false,
		`organization_id = "11111111-1111-1111-1111-111111111111"`: false,
		`organization_id = "unchecked"`:                            true,
		`organization_id = "Unchecked"`:                            true,
	} {
		t.Setenv("TF_ACC_PROVIDER_SETTINGS", settings)
		if got := settingsUnchecked(); got != want {
			t.Errorf("settingsUnchecked() with %q = %t; want %t", settings, got, want)
		}
	}
}

func TestBedrockSettings(t *testing.T) {
	const block = `
  platform       = "bedrock"
  aws_region     = "us-east-1"
  aws_account_id = "111122223333"`
	const endpoint, key = "ANTHROPIC_BEDROCK_BASE_URL", "AWS_BEARER_TOKEN_BEDROCK"

	for name, tc := range map[string]struct {
		block   string
		env     string
		want    platform.Settings
		refusal string
	}{
		"the required settings": {
			block: block,
			want:  platform.Settings{Platform: platform.Bedrock, AWSRegion: "us-east-1"},
		},
		"a profile and a project": {
			block: block + "\n  aws_profile = \"scratch\"\n  workspace_id = \"proj_1\"",
			want:  platform.Settings{Platform: platform.Bedrock, AWSRegion: "us-east-1", AWSProfile: "scratch", WorkspaceID: "proj_1"},
		},
		"no region":            {block: `platform = "bedrock"`, refusal: "aws_region"},
		"a host for a region":  {block: `aws_region = "example.com/"`, refusal: "aws_region"},
		"another endpoint":     {block: block, env: endpoint, refusal: endpoint},
		"an API key is in use": {block: block, env: key, refusal: key},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(endpoint, "")
			t.Setenv(key, "")
			if tc.env != "" {
				t.Setenv(tc.env, "set")
			}
			got, err := bedrockSettings(tc.block)
			if tc.refusal != "" {
				if err == nil || !strings.Contains(err.Error(), tc.refusal) {
					t.Fatalf("error = %v, want one that names %s", err, tc.refusal)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Errorf("bedrockSettings() = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}
