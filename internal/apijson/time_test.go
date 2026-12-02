// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apijson

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

// timeSpellings maps a time as the API may write it to the time state holds.
var timeSpellings = map[string]string{
	// RFC 3339 stays as written.
	"2026-08-25T18:18:14Z":                "2026-08-25T18:18:14Z",
	"2026-08-25T18:18:14.805Z":            "2026-08-25T18:18:14.805Z",
	"2026-08-25T18:18:14.805101Z":         "2026-08-25T18:18:14.805101Z",
	"2026-08-25T18:18:14.805101234Z":      "2026-08-25T18:18:14.805101234Z",
	"2026-08-25T18:18:14.000001Z":         "2026-08-25T18:18:14.000001Z",
	"2026-08-25T18:18:14.000000Z":         "2026-08-25T18:18:14.000000Z",
	"2026-08-25T18:18:14.805100Z":         "2026-08-25T18:18:14.805100Z",
	"2026-08-25T18:18:14+00:00":           "2026-08-25T18:18:14+00:00",
	"2026-08-25T18:18:14.805101+00:00":    "2026-08-25T18:18:14.805101+00:00",
	"2026-08-25T20:18:14+02:00":           "2026-08-25T20:18:14+02:00",
	"2026-08-25T20:18:14.805101+02:00":    "2026-08-25T20:18:14.805101+02:00",
	"2026-08-25T11:18:14.000000001-07:00": "2026-08-25T11:18:14.000000001-07:00",
	// Anything else becomes RFC 3339, and names the same instant.
	"2026-08-25 18:18:14.805101Z":     "2026-08-25T18:18:14.805101Z",
	"2026-08-25T18:18:14.805101":      "2026-08-25T18:18:14.805101Z",
	"2026-08-25T20:18:14.805101+0200": "2026-08-25T20:18:14.805101+02:00",
	"2026-08-25":                      "2026-08-25T00:00:00Z",
}

// A time in state names the instant the API named, to the last digit.
func TestATimeKeepsItsFractionOfASecond(t *testing.T) {
	for sent, want := range timeSpellings {
		t.Run(sent, func(t *testing.T) {
			var got timetypes.RFC3339
			if err := Unmarshal([]byte(`"`+sent+`"`), &got); err != nil {
				t.Fatal(err)
			}
			if got.ValueString() != want {
				t.Errorf("state holds %s, want %s", got.ValueString(), want)
			}

			// Whatever the spelling, what state holds is a valid time, and the same instant.
			held, diags := got.ValueRFC3339Time()
			if diags.HasError() {
				t.Fatal(diags)
			}
			if named, err := time.Parse(time.RFC3339Nano, sent); err == nil && !held.Equal(named) {
				t.Errorf("state holds the instant %s, and the API named %s", held, named)
			}
		})
	}
}

type timeInside struct {
	At timetypes.RFC3339 `tfsdk:"at" json:"at,computed" format:"date-time"`
}

// timesEverywhere has a time in each place that a model can hold one.
type timesEverywhere struct {
	Computed         timetypes.RFC3339                        `tfsdk:"computed" json:"computed,computed" format:"date-time"`
	ComputedOptional timetypes.RFC3339                        `tfsdk:"computed_optional" json:"computed_optional,computed_optional" format:"date-time"`
	Unformatted      timetypes.RFC3339                        `tfsdk:"unformatted" json:"unformatted,computed"`
	Pointer          *timetypes.RFC3339                       `tfsdk:"pointer" json:"pointer,computed" format:"date-time"`
	Struct           *timeInside                              `tfsdk:"struct" json:"struct,computed"`
	Slice            *[]*timeInside                           `tfsdk:"slice" json:"slice,computed"`
	List             customfield.List[timetypes.RFC3339]      `tfsdk:"list" json:"list,computed"`
	Map              customfield.Map[timetypes.RFC3339]       `tfsdk:"map" json:"map,computed"`
	Object           customfield.NestedObject[timeInside]     `tfsdk:"object" json:"object,computed"`
	ObjectList       customfield.NestedObjectList[timeInside] `tfsdk:"object_list" json:"object_list,computed"`
	ObjectMap        customfield.NestedObjectMap[timeInside]  `tfsdk:"object_map" json:"object_map,computed"`
}

// The items of a list data source, nested objects, lists and maps read a time
// as a top-level attribute does, after a read and after a create or an update.
func TestATimeReadsTheSameWhereverItIs(t *testing.T) {
	const sent = "2026-08-25T18:18:14.805101Z"
	body := []byte(strings.ReplaceAll(`{
		"computed": "T", "computed_optional": "T", "unformatted": "T", "pointer": "T",
		"struct": {"at": "T"}, "slice": [{"at": "T"}],
		"list": ["T"], "map": {"k": "T"},
		"object": {"at": "T"}, "object_list": [{"at": "T"}], "object_map": {"k": {"at": "T"}}
	}`, "T", sent))

	for name, unmarshal := range map[string]func([]byte, any) error{
		"a read":                Unmarshal,
		"a create or an update": UnmarshalComputed,
	} {
		t.Run(name, func(t *testing.T) {
			got := timesEverywhere{
				Computed:         timetypes.NewRFC3339Unknown(),
				ComputedOptional: timetypes.NewRFC3339Unknown(),
				Unformatted:      timetypes.NewRFC3339Unknown(),
				List:             customfield.UnknownList[timetypes.RFC3339](ctx),
				Map:              customfield.UnknownMap[timetypes.RFC3339](ctx),
				Object:           customfield.UnknownObject[timeInside](ctx),
				ObjectList:       customfield.UnknownObjectList[timeInside](ctx),
				ObjectMap:        customfield.UnknownObjectMap[timeInside](ctx),
			}
			if err := unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}

			at := timetypes.NewRFC3339ValueMust(sent)
			inside := timeInside{At: at}
			for place, pair := range map[string][2]any{
				"computed":          {got.Computed, at},
				"computed_optional": {got.ComputedOptional, at},
				"unformatted":       {got.Unformatted, at},
				"pointer":           {deref(got.Pointer), at},
				"struct":            {deref(got.Struct), inside},
				"slice":             {first(got.Slice), inside},
				"list":              {got.List, customfield.NewListMust[timetypes.RFC3339](ctx, []attr.Value{at})},
				"map":               {got.Map, customfield.NewMapMust(ctx, map[string]timetypes.RFC3339{"k": at})},
				"object":            {got.Object, customfield.NewObjectMust(ctx, &inside)},
				"object_list":       {got.ObjectList, customfield.NewObjectListMust(ctx, []timeInside{inside})},
				"object_map":        {got.ObjectMap, customfield.NewObjectMapMust(ctx, map[string]timeInside{"k": inside})},
			} {
				if have, want := fmt.Sprint(pair[0]), fmt.Sprint(pair[1]); have != want {
					t.Errorf("%s holds %s, want %s", place, have, want)
				}
			}
		})
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func first[T any](p *[]*T) any {
	if p == nil || len(*p) == 0 {
		return nil
	}
	return deref((*p)[0])
}

// A value the user wrote stays as written after a create or an update, however
// the API spells it back.
func TestATimeTheUserWroteStaysAsWritten(t *testing.T) {
	const written = "2026-08-25T18:18:14Z"
	for _, echoed := range []string{written, "2026-08-25T18:18:14.000000Z", "2026-08-25T18:18:14+00:00", "2026-08-25T18:18:14.805101Z"} {
		got := timesEverywhere{ComputedOptional: timetypes.NewRFC3339ValueMust(written)}
		if err := UnmarshalComputed([]byte(`{"computed_optional":"`+echoed+`"}`), &got); err != nil {
			t.Fatal(err)
		}
		if got.ComputedOptional.ValueString() != written {
			t.Errorf("the API answered %s: state holds %s, want %s", echoed, got.ComputedOptional.ValueString(), written)
		}
	}
}
