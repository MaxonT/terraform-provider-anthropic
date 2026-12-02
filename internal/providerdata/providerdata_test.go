// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package providerdata_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
)

type client struct{}

func TestAs(t *testing.T) {
	configured := &client{}
	for name, tc := range map[string]struct {
		data    any
		want    *client
		wantErr bool
	}{
		"not configured": {data: nil},
		"configured":     {data: configured, want: configured},
		"another type":   {data: "client", wantErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			var diags diag.Diagnostics
			got := providerdata.As[client](tc.data, &diags)
			if got != tc.want || diags.HasError() != tc.wantErr {
				t.Errorf("As() = %v, errors = %v", got, diags.Errors())
			}
		})
	}
}
