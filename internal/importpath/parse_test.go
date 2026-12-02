// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package importpath_test

import (
	"reflect"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
)

func TestParseID(t *testing.T) {
	a, b, c, d := false, int64(0), float64(0), ""
	diags := importpath.ParseImportID("true/1/1.1/hi", "///", &a, &b, &c, &d)
	results := []any{a, b, c, d}

	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if !reflect.DeepEqual(results, []any{true, int64(1), 1.1, "hi"}) {
		t.Fatalf("unexpected value: %v", results)
	}
}

func TestParseIDLastSegmentKeepsSlashes(t *testing.T) {
	const arn = "arn:aws:kms:us-east-1:111122223333:key/abcd"
	for name, tc := range map[string]struct {
		id, format string
		want       []string
	}{
		"one segment":                {arn, "<id>", []string{arn}},
		"one encoded segment":        {"arn:aws:kms:us-east-1:111122223333:key%2Fabcd", "<id>", []string{arn}},
		"two segments":               {"parent/" + arn, "<parent>/<id>", []string{"parent", arn}},
		"earlier segment is decoded": {"a%2Fb/c/d", "<parent>/<id>", []string{"a/b", "c/d"}},
	} {
		t.Run(name, func(t *testing.T) {
			got := make([]string, len(tc.want))
			args := make([]any, len(got))
			for i := range got {
				args[i] = &got[i]
			}
			if diags := importpath.ParseImportID(tc.id, tc.format, args...); diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseIDTooFewSegments(t *testing.T) {
	a, b := "", ""
	if diags := importpath.ParseImportID("only", "<a>/<b>", &a, &b); !diags.HasError() {
		t.Fatalf("got %q and %q, want an error", a, b)
	}
}
