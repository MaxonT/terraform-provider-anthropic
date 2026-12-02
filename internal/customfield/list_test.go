// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield_test

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

func TestStrings(t *testing.T) {
	ctx := context.Background()
	withNullAndUnknown, diags := customfield.NewList[types.String](ctx, []types.String{types.StringValue("a"), types.StringNull(), types.StringUnknown(), types.StringValue("b")})
	if diags.HasError() {
		t.Fatal(diags)
	}

	cases := map[string]struct {
		list customfield.List[types.String]
		want []string
	}{
		"null and unknown elements are dropped": {withNullAndUnknown, []string{"a", "b"}},
		"a null list gives no strings":          {customfield.NullList[types.String](ctx), []string{}},
		"an unknown list gives no strings":      {customfield.UnknownList[types.String](ctx), []string{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := customfield.Strings(tc.list); !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
