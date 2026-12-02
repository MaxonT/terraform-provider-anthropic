// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRefuseUnknownValues(t *testing.T) {
	for _, tc := range []struct {
		name, env string
		data      AnthropicProviderModel
	}{
		{"base_url", "ANTHROPIC_BASE_URL", AnthropicProviderModel{BaseURL: types.StringUnknown()}},
		{"api_key", "ANTHROPIC_API_KEY", AnthropicProviderModel{APIKey: types.StringUnknown()}},
		{"auth_token", "ANTHROPIC_AUTH_TOKEN", AnthropicProviderModel{AuthToken: types.StringUnknown()}},
	} {
		var diags diag.Diagnostics
		tc.data.refuseUnknownValues(&diags)
		errs := diags.Errors()
		if len(errs) != 1 || errs[0].Summary() != tc.name+" must be known" || !strings.Contains(errs[0].Detail(), tc.env) {
			t.Errorf("%s unknown: errors = %v", tc.name, errs)
		}
	}

	var diags diag.Diagnostics
	AnthropicProviderModel{}.refuseUnknownValues(&diags)
	if diags.HasError() {
		t.Errorf("nothing unknown: errors = %v", diags.Errors())
	}
}
