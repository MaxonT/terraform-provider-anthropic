// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package findone_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/findone"
)

var userSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"user_id": schema.StringAttribute{Optional: true},
		"find_one_by": schema.SingleNestedAttribute{
			Optional: true,
			Attributes: map[string]schema.Attribute{
				"roles":    schema.ListAttribute{Optional: true, CustomType: customfield.NewListType[types.String](context.Background()), ElementType: types.StringType},
				"email":    schema.StringAttribute{Optional: true},
				"archived": schema.BoolAttribute{Optional: true},
			},
		},
	},
}

func userConfig(filters map[string]tftypes.Value) tfsdk.Config {
	userType := userSchema.Type().TerraformType(context.Background()).(tftypes.Object)
	filtersType := userType.AttributeTypes["find_one_by"].(tftypes.Object)
	values := map[string]tftypes.Value{}
	for name, t := range filtersType.AttributeTypes {
		values[name] = tftypes.NewValue(t, nil)
	}
	for name, value := range filters {
		values[name] = value
	}
	return tfsdk.Config{
		Schema: userSchema,
		Raw: tftypes.NewValue(userType, map[string]tftypes.Value{
			"user_id":     tftypes.NewValue(tftypes.String, nil),
			"find_one_by": tftypes.NewValue(filtersType, values),
		}),
	}
}

func TestCheck(t *testing.T) {
	email := tftypes.NewValue(tftypes.String, "a@example.com")
	roles := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
		tftypes.NewValue(tftypes.String, "admin"),
		tftypes.NewValue(tftypes.String, "billing"),
	})
	archived := tftypes.NewValue(tftypes.Bool, false)

	for name, c := range map[string]struct {
		filters map[string]tftypes.Value
		matches int
		summary string
		detail  string
	}{
		"no match names the filter": {
			filters: map[string]tftypes.Value{"email": email},
			matches: 0,
			summary: "No match for find_one_by",
			detail:  "No acme_user matches the email filter.",
		},
		"several matches give no count": {
			filters: map[string]tftypes.Value{"email": email},
			matches: 2,
			summary: "More than one match for find_one_by",
			detail:  "More than one acme_user matches the email filter. Narrow find_one_by until exactly one matches, or set user_id instead.",
		},
		"two filters": {
			filters: map[string]tftypes.Value{"roles": roles, "email": email},
			matches: 0,
			summary: "No match for find_one_by",
			detail:  "No acme_user matches the email and roles filters.",
		},
		"three filters are named in name order": {
			filters: map[string]tftypes.Value{"roles": roles, "email": email, "archived": archived},
			matches: 0,
			summary: "No match for find_one_by",
			detail:  "No acme_user matches the archived, email and roles filters.",
		},
		"no match with no filter set": {
			matches: 0,
			summary: "No match for find_one_by",
			detail:  "No acme_user matches find_one_by, which sets no filters.",
		},
		"several matches with no filter set": {
			matches: 20,
			summary: "More than one match for find_one_by",
			detail:  "More than one acme_user matches find_one_by, which sets no filters. Narrow find_one_by until exactly one matches, or set user_id instead.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := findone.Check(context.Background(), userConfig(c.filters), "find_one_by", c.matches, "acme_user", "user_id")

			want := diag.Diagnostics{diag.NewAttributeErrorDiagnostic(path.Root("find_one_by"), c.summary, c.detail)}
			if !got.Equal(want) {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}
}

func TestCheckLeavesValuesOut(t *testing.T) {
	filters := map[string]tftypes.Value{
		"email": tftypes.NewValue(tftypes.String, "a@example.com"),
		"roles": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "admin"),
		}),
	}

	for _, matches := range []int{0, 2} {
		got := findone.Check(context.Background(), userConfig(filters), "find_one_by", matches, "acme_user", "user_id")

		if !got.HasError() {
			t.Fatalf("%d matches: got no error", matches)
		}
		for _, d := range got {
			for _, value := range []string{"a@example.com", "admin"} {
				if strings.Contains(d.Summary(), value) || strings.Contains(d.Detail(), value) {
					t.Errorf("%d matches: %q is in %q: %q", matches, value, d.Summary(), d.Detail())
				}
			}
		}
	}
}

func TestCheckAcceptsOneMatch(t *testing.T) {
	got := findone.Check(context.Background(), userConfig(nil), "find_one_by", 1, "acme_user", "user_id")

	if len(got) != 0 {
		t.Fatalf("got %v, want no diagnostics", got)
	}
}
