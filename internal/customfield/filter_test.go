// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

func TestAnyEmpty(t *testing.T) {
	type filter = interface {
		IsNullOrUnknown() bool
		Elements() []attr.Value
	}
	ctx := context.Background()
	list := func(values ...attr.Value) filter {
		return customfield.NewListMust[types.String](ctx, values)
	}
	set := func(values ...attr.Value) filter {
		return customfield.NewSetMust[types.String](ctx, values)
	}
	a := types.StringValue("a")

	cases := map[string]struct {
		filters []filter
		want    bool
	}{
		"no filters":                      {nil, false},
		"null filters":                    {[]filter{customfield.NullList[types.String](ctx), customfield.NullSet[types.String](ctx)}, false},
		"unknown filters":                 {[]filter{customfield.UnknownList[types.String](ctx), customfield.UnknownSet[types.String](ctx)}, false},
		"filters with an element":         {[]filter{list(a), set(a)}, false},
		"an empty list after a full list": {[]filter{list(a), list()}, true},
		"an empty set":                    {[]filter{set()}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := customfield.AnyEmpty(tc.filters...); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
