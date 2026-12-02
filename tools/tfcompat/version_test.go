// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

import "testing"

func TestAtLeast(t *testing.T) {
	for _, c := range []struct {
		version string
		want    bool
	}{
		{"1.15.0", true},
		{"1.15.6", true},
		{"1.15.6-dev", true},
		{"1.16.0-beta1", true},
		{"2.0.0", true},
		{"1.15.0-rc1", false},
		{"1.14.8", false},
		{"1.9.99", false},
		{"0.15.0", false},
		{"1.15", false},
		{"", false},
		{"v1.15.0", false},
	} {
		if got := atLeast(c.version, MinTerraform); got != c.want {
			t.Errorf("atLeast(%q, %q) = %v, want %v", c.version, MinTerraform, got, c.want)
		}
	}
}
