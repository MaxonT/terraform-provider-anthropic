// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestNormalizeURL(t *testing.T) {
	cases := map[string]string{
		// the API's documented examples
		"https://example.com/":                   "https://example.com/",
		"https://example.com":                    "https://example.com/",
		"HTTPS://EXAMPLE.COM:443/path/":          "https://example.com/path",
		"http://example.com:80/path#fragment":    "http://example.com/path",
		"https://mcp.example.com/v1/":            "https://mcp.example.com/v1",
		"https://mcp.example.com/v1":             "https://mcp.example.com/v1",
		"https://Example.com:8443/a/b//?x=1&y=2": "https://example.com:8443/a/b?x=1&y=2",
		"https://example.com/p?":                 "https://example.com/p?",
		// not an absolute URL: left alone for the API to reject
		"example.com/mcp": "example.com/mcp",
		"":                "",
	}
	for in, want := range cases {
		if got := NormalizeURL(in); got != want {
			t.Errorf("NormalizeURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTrimNormalizer(t *testing.T) {
	cases := map[string]string{
		"Be brief.\n":         "Be brief.",
		"\r\n  a\n\nb \t\r\n": "a\n\nb",
		"\n":                  "",
	}
	for in, want := range cases {
		if got := (TrimNormalizer{}).Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDomainNormalizer(t *testing.T) {
	cases := map[string]string{
		"GitHub.com":            "github.com",
		"Example.com/":          "example.com",
		"Docs.Example.COM/Path": "docs.example.com/Path",
		"example.com/Path/":     "example.com/Path/",
		"g\u0130thub.com":       "g\u0130thub.com",
	}
	for in, want := range cases {
		if got := (DomainNormalizer{}).Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizedStringSemanticEquals(t *testing.T) {
	ctx := context.Background()
	eq := func(a, b URLString) bool {
		got, diags := a.StringSemanticEquals(ctx, b)
		if diags.HasError() {
			t.Fatalf("diagnostics: %v", diags)
		}
		return got
	}
	if !eq(NewNormalizedStringValue[URLNormalizer]("https://mcp.example.com/v1/"), NewNormalizedStringValue[URLNormalizer]("https://mcp.example.com/v1")) {
		t.Error("trailing slash must be semantically equal")
	}
	if eq(NewNormalizedStringValue[URLNormalizer]("https://a.example/mcp"), NewNormalizedStringValue[URLNormalizer]("https://b.example/mcp")) {
		t.Error("different hosts must differ")
	}
	// Plain equality stays exact, so state keeps the user's spelling.
	if NewNormalizedStringValue[URLNormalizer]("https://x/y/").Equal(NewNormalizedStringValue[URLNormalizer]("https://x/y")) {
		t.Error("Equal must be exact; only semantic equality normalizes")
	}
	host, _ := NewNormalizedStringValue[LowercaseNormalizer]("GitHub.com").StringSemanticEquals(ctx, NewNormalizedStringValue[LowercaseNormalizer]("github.com"))
	if !host {
		t.Error("case-insensitive strings must be semantically equal across case")
	}
	// A different normalization is a different type.
	if _, diags := NewNormalizedStringValue[URLNormalizer]("x").StringSemanticEquals(ctx, NewNormalizedStringValue[LowercaseNormalizer]("x")); !diags.HasError() {
		t.Error("mismatched normalizations must be a type error")
	}
}

func TestNormalizedStringTypeRoundTrip(t *testing.T) {
	ctx := context.Background()
	typ := URLStringType{}
	v, err := typ.ValueFromTerraform(ctx, tftypes.NewValue(tftypes.String, "https://x/y/"))
	if err != nil {
		t.Fatal(err)
	}
	got, ok := v.(URLString)
	if !ok || got.ValueString() != "https://x/y/" {
		t.Fatalf("ValueFromTerraform = %#v", v)
	}
	if !got.Type(ctx).Equal(typ) || typ.Equal(CaseInsensitiveStringType{}) {
		t.Error("type identity must follow the normalization")
	}
	null, err := typ.ValueFromTerraform(ctx, tftypes.NewValue(tftypes.String, nil))
	if err != nil || !null.(URLString).IsNull() {
		t.Fatalf("null round trip: %v %#v", err, null)
	}
	if _, ok := typ.ValueType(ctx).(URLString); !ok {
		t.Error("ValueType must be the value type")
	}
	sv, _ := typ.ValueFromString(ctx, basetypes.NewStringValue("a"))
	if _, ok := sv.(URLString); !ok {
		t.Error("ValueFromString must wrap")
	}
}

func TestKeepNormalizedString(t *testing.T) {
	ctx := context.Background()
	str := KeepNormalizedString[URLNormalizer]()
	{
		req := planmodifier.StringRequest{
			StateValue: types.StringValue("https://x.example/mcp"),
			PlanValue:  types.StringValue("https://X.example/mcp/"),
		}
		resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
		str.PlanModifyString(ctx, req, resp)
		if resp.PlanValue.ValueString() != "https://x.example/mcp" {
			t.Errorf("equivalent spelling must keep the state value, got %q", resp.PlanValue.ValueString())
		}
	}
	{
		req := planmodifier.StringRequest{
			StateValue: types.StringValue("https://x.example/mcp"),
			PlanValue:  types.StringValue("https://y.example/mcp"),
		}
		resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
		str.PlanModifyString(ctx, req, resp)
		if resp.PlanValue.ValueString() != "https://y.example/mcp" {
			t.Error("a real change must plan the new value")
		}
	}
}
