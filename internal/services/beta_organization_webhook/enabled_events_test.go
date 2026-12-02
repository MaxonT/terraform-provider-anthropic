// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_organization_webhook

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestValidateConfigWarnsOnlyAboutAKnownEmptyEnabledEvents(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	objectType := schema.Type().TerraformType(ctx).(tftypes.Object)
	setType := objectType.AttributeTypes["enabled_events"]
	event := tftypes.NewValue(tftypes.String, "user_profile.enforcement_action_opened")

	for name, tc := range map[string]struct {
		events  any
		warning bool
	}{
		"empty":           {[]tftypes.Value{}, true},
		"one event":       {[]tftypes.Value{event}, false},
		"unknown":         {tftypes.UnknownValue, false},
		"unknown element": {[]tftypes.Value{tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}, false},
		"null":            {nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			config := map[string]tftypes.Value{}
			for attribute, attributeType := range objectType.AttributeTypes {
				config[attribute] = tftypes.NewValue(attributeType, nil)
			}
			config["url"] = tftypes.NewValue(tftypes.String, "https://example.com/anthropic-webhooks")
			config["enabled_events"] = tftypes.NewValue(setType, tc.events)

			var resp resource.ValidateConfigResponse
			(&BetaOrganizationWebhookResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{
				Config: tfsdk.Config{Raw: tftypes.NewValue(objectType, config), Schema: schema},
			}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("must never be an error, which would block a destroy: %v", resp.Diagnostics)
			}
			if got := resp.Diagnostics.WarningsCount() > 0; got != tc.warning {
				t.Fatalf("warning = %t, want %t: %v", got, tc.warning, resp.Diagnostics)
			}
			if tc.warning {
				if len(resp.Diagnostics) != 1 {
					t.Fatalf("want one warning, got %v", resp.Diagnostics)
				}
				withPath, ok := resp.Diagnostics[0].(diag.DiagnosticWithPath)
				if !ok || !withPath.Path().Equal(path.Root("enabled_events")) {
					t.Errorf("the warning must point at enabled_events: %v", resp.Diagnostics[0])
				}
			}
		})
	}
}
