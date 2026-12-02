// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Includes modified code from terraform-provider-cloudflare, Copyright 2026 Cloudflare, Apache-2.0.

package apijson

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/tidwall/gjson"
)

func P[T any](v T) *T { return &v }

type TfsdkStructs struct {
	BoolValue        types.Bool                                        `tfsdk:"tfsdk_bool_value" json:"bool_value"`
	StringValue      types.String                                      `tfsdk:"tfsdk_string_value" json:"string_value"`
	Data             *EmbeddedTfsdkStruct                              `tfsdk:"tfsdk_data" json:"data"`
	DataObject       customfield.NestedObject[EmbeddedTfsdkStruct]     `tfsdk:"tfsdk_data_object" json:"data_object"`
	ListObject       customfield.List[types.String]                    `tfsdk:"tfsdk_list_object" json:"list_object"`
	NestedObjectList customfield.NestedObjectList[EmbeddedTfsdkStruct] `tfsdk:"tfsdk_nested_object_list" json:"nested_object_list"`
	SetObject        customfield.Set[types.String]                     `tfsdk:"tfsdk_set_object" json:"set_object"`
	NestedObjectSet  customfield.NestedObjectSet[EmbeddedTfsdkStruct]  `tfsdk:"tfsdk_nested_object_set" json:"nested_object_set"`
	MapObject        customfield.Map[types.String]                     `tfsdk:"tfsdk_map_object" json:"map_object"`
	NestedObjectMap  customfield.NestedObjectMap[EmbeddedTfsdkStruct]  `tfsdk:"tfsdk_nested_object_map" json:"nested_object_map"`
	FloatValue       types.Float64                                     `tfsdk:"tfsdk_float_value" json:"float_value"`
	OptionalArray    *[]types.String                                   `tfsdk:"tfsdk_optional_array" json:"optional_array"`
}

type EmbeddedTfsdkStruct struct {
	EmbeddedString types.String                                 `tfsdk:"tfsdk_embedded_string" json:"embedded_string,required"`
	EmbeddedInt    types.Int64                                  `tfsdk:"tfsdk_embedded_int" json:"embedded_int,optional"`
	DataObject     customfield.NestedObject[DoubleNestedStruct] `tfsdk:"tfsdk_data_object" json:"data_object,optional"`
}

type DoubleNestedStruct struct {
	NestedInt types.Int64 `tfsdk:"tfsdk_nested_int" json:"nested_int"`
}

type Primitives struct {
	A bool    `json:"a"`
	B int     `json:"b"`
	C uint    `json:"c"`
	D float64 `json:"d"`
	E float32 `json:"e"`
	F []int   `json:"f"`
	G int     `json:"b"`
}

type PrimitivePointers struct {
	A *bool    `json:"a"`
	B *int     `json:"b"`
	C *uint    `json:"c"`
	D *float64 `json:"d"`
	E *float32 `json:"e"`
	F *[]int   `json:"f"`
}

type Slices struct {
	Slice []Primitives `json:"slices"`
}

type DateTime struct {
	Date     time.Time `json:"date" format:"date"`
	DateTime time.Time `json:"date-time" format:"date-time"`
}

type DateTimePointer struct {
	Date     *time.Time `json:"date" format:"date"`
	DateTime *time.Time `json:"date-time" format:"date-time"`
}

type DateMap struct {
	Dates map[string]time.Time `json:"dates" format:"date"`
}

type DateTimeCustom struct {
	DateCustom     timetypes.RFC3339 `json:"date" format:"date"`
	DateTimeCustom timetypes.RFC3339 `json:"date-time" format:"date-time"`
}

type AdditionalProperties struct {
	A      bool           `json:"a"`
	Extras map[string]any `json:"-,extras"`
}

type TypedAdditionalProperties struct {
	A      bool           `json:"a"`
	Extras map[string]int `json:"-,extras"`
}

type EmbeddedStructs struct {
	AdditionalProperties
	A      *int           `json:"number2"`
	Extras map[string]any `json:"-,extras"`
}

type Recursive struct {
	Name  string     `json:"name"`
	Child *Recursive `json:"child"`
}

type UnknownStruct struct {
	Unknown any `json:"unknown"`
}

type Inline struct {
	InlineField Primitives `json:"-,inline"`
}

type InlineArray struct {
	InlineField []string `json:"-,inline"`
}

type EncodeStateForUnknownStruct struct {
	NormalField types.String `tfsdk:"normal_field" json:"normal_field"`
	// force_encode flag: don't skip this field even though it's computed
	ComputedWithForceEncode types.String `tfsdk:"computed_force_encode" json:"computed_force_encode,computed,force_encode"`
	// force_encode+encode_state_for_unknown: don't skip this field even though it's computed,
	// AND encode value from state if value from plan is unknown
	ComputedWithStateEncode types.String `tfsdk:"computed_state_encode" json:"computed_state_encode,computed,force_encode,encode_state_for_unknown"`
	// encode_state_for_unknown: encode value from state if value from plan is unknown
	ComputedOptionalWithStateEncode types.String `tfsdk:"computed_optional_state_encode" json:"computed_optional_state_encode,computed_optional,encode_state_for_unknown"`
	ComputedRegular                 types.String `tfsdk:"computed_regular" json:"computed_regular,computed"`
	ComputedOptionalRegular         types.String `tfsdk:"computed_optional_regular" json:"computed_optional_regular,computed_optional"`
}

type ReplacedWholeStruct struct {
	Claims customfield.Map[types.String] `tfsdk:"claims" json:"claims,optional,replaced_whole"`
}

func replacedWhole(claims map[string]types.String) ReplacedWholeStruct {
	return ReplacedWholeStruct{customfield.NewMapMust(ctx, claims)}
}

type ResultEnvelope struct {
	Result RecordsModel `json:"result"`
}

type RecordsModel struct {
	A types.String `tfsdk:"tfsdk_a" json:"a"`
	B types.String `tfsdk:"tfsdk_b" json:"b"`
	C types.String `tfsdk:"tfsdk_c" json:"c,computed"`
}

func DropDiagnostic[resType any](res resType, diags diag.Diagnostics) resType {
	for _, d := range diags {
		panic(fmt.Sprintf("%s: %s", d.Summary(), d.Detail()))
	}
	return res
}

type JsonModel struct {
	Arr  jsontypes.Normalized            `tfsdk:"tfsdk_arr" json:"arr"`
	Bol  jsontypes.Normalized            `tfsdk:"tfsdk_bol" json:"bol"`
	Map  jsontypes.Normalized            `tfsdk:"tfsdk_map" json:"map"`
	Nil  jsontypes.Normalized            `tfsdk:"tfsdk_nil" json:"nil"`
	Num  jsontypes.Normalized            `tfsdk:"tfsdk_num" json:"num"`
	Str  jsontypes.Normalized            `tfsdk:"tfsdk_str" json:"str"`
	Arr2 []jsontypes.Normalized          `tfsdk:"tfsdk_arr2" json:"arr2"`
	Map2 map[string]jsontypes.Normalized `tfsdk:"tfsdk_map2" json:"map2"`
}

func time2time(t time.Time) timetypes.RFC3339 {
	return timetypes.NewRFC3339TimePointerValue(&t)
}

var ctx = context.TODO()

var tests = map[string]struct {
	buf string
	val any
}{
	"true":               {"true", true},
	"false":              {"false", false},
	"int":                {"1", 1},
	"int_bigger":         {"12324", 12324},
	"int_string_coerce":  {`"65"`, 65},
	"int_boolean_coerce": {"true", 1},
	"int64":              {"1", int64(1)},
	"int64_huge":         {"123456789123456789", int64(123456789123456789)},
	"uint":               {"1", uint(1)},
	"uint_bigger":        {"12324", uint(12324)},
	"uint_coerce":        {`"65"`, uint(65)},
	"float_1.54":         {"1.54", float32(1.54)},
	"float_1.89":         {"1.89", float64(1.89)},
	"string":             {`"str"`, "str"},
	"string_int_coerce":  {`12`, "12"},
	"array_string":       {`["foo","bar"]`, []string{"foo", "bar"}},
	"array_int":          {`[1,2]`, []int{1, 2}},
	"array_int_coerce":   {`["1",2]`, []int{1, 2}},

	"ptr_true":               {"true", P(true)},
	"ptr_false":              {"false", P(false)},
	"ptr_int":                {"1", P(1)},
	"ptr_int_bigger":         {"12324", P(12324)},
	"ptr_int_string_coerce":  {`"65"`, P(65)},
	"ptr_int_boolean_coerce": {"true", P(1)},
	"ptr_int64":              {"1", P(int64(1))},
	"ptr_int64_huge":         {"123456789123456789", P(int64(123456789123456789))},
	"ptr_uint":               {"1", P(uint(1))},
	"ptr_uint_bigger":        {"12324", P(uint(12324))},
	"ptr_uint_coerce":        {`"65"`, P(uint(65))},
	"ptr_float_1.54":         {"1.54", P(float32(1.54))},
	"ptr_float_1.89":         {"1.89", P(float64(1.89))},

	"date_time":             {`"2007-03-01T13:00:00Z"`, time.Date(2007, time.March, 1, 13, 0, 0, 0, time.UTC)},
	"date_time_nano_coerce": {`"2007-03-01T13:03:05.123456789Z"`, time.Date(2007, time.March, 1, 13, 3, 5, 123456789, time.UTC)},

	"date_time_missing_t_coerce":              {`"2007-03-01 13:03:05Z"`, time.Date(2007, time.March, 1, 13, 3, 5, 0, time.UTC)},
	"date_time_missing_timezone_coerce":       {`"2007-03-01T13:03:05"`, time.Date(2007, time.March, 1, 13, 3, 5, 0, time.UTC)},
	"date_time_missing_timezone_colon_coerce": {`"2007-03-01T13:03:05+0100"`, time.Date(2007, time.March, 1, 13, 3, 5, 0, time.FixedZone("", 60*60))},
	"date_time_nano_missing_t_coerce":         {`"2007-03-01 13:03:05.123456789Z"`, time.Date(2007, time.March, 1, 13, 3, 5, 123456789, time.UTC)},

	"date_time_custom":             {`"2007-03-01T13:00:00Z"`, time2time(time.Date(2007, time.March, 1, 13, 0, 0, 0, time.UTC))},
	"date_time_custom_nano_coerce": {`"2007-03-01T13:03:05.123456789Z"`, timetypes.NewRFC3339ValueMust("2007-03-01T13:03:05.123456789Z")},

	"date_time_custom_missing_t_coerce":              {`"2007-03-01 13:03:05Z"`, time2time(time.Date(2007, time.March, 1, 13, 3, 5, 0, time.UTC))},
	"date_time_custom_missing_timezone_coerce":       {`"2007-03-01T13:03:05"`, time2time(time.Date(2007, time.March, 1, 13, 3, 5, 0, time.UTC))},
	"date_time_custom_missing_timezone_colon_coerce": {`"2007-03-01T13:03:05+0100"`, time2time(time.Date(2007, time.March, 1, 13, 3, 5, 0, time.FixedZone("", 60*60)))},
	"date_time_custom_nano_missing_t_coerce":         {`"2007-03-01 13:03:05.123456789Z"`, timetypes.NewRFC3339ValueMust("2007-03-01T13:03:05.123456789Z")},

	"map_string":                       {`{"foo":"bar"}`, map[string]string{"foo": "bar"}},
	"map_string_with_sjson_path_chars": {`{":a.b.c*:d*-1e.f":"bar"}`, map[string]string{":a.b.c*:d*-1e.f": "bar"}},
	"map_interface":                    {`{"a":1,"b":"str","c":false}`, map[string]any{"a": float64(1), "b": "str", "c": false}},

	"primitive_struct": {
		`{"a":false,"b":237628372683,"c":654,"d":9999.43,"e":43.76,"f":[1,2,3,4]}`,
		Primitives{A: false, B: 237628372683, C: uint(654), D: 9999.43, E: 43.76, F: []int{1, 2, 3, 4}, G: 237628372683},
	},

	"slices": {
		`{"slices":[{"a":false,"b":237628372683,"c":654,"d":9999.43,"e":43.76,"f":[1,2,3,4]}]}`,
		Slices{
			Slice: []Primitives{{A: false, B: 237628372683, C: uint(654), D: 9999.43, E: 43.76, F: []int{1, 2, 3, 4}, G: 237628372683}},
		},
	},

	"primitive_pointer_struct": {
		`{"a":false,"b":237628372683,"c":654,"d":9999.43,"e":43.76,"f":[1,2,3,4,5]}`,
		PrimitivePointers{
			A: P(false),
			B: P(237628372683),
			C: P(uint(654)),
			D: P(9999.43),
			E: P(float32(43.76)),
			F: &[]int{1, 2, 3, 4, 5},
		},
	},

	"datetime_struct": {
		`{"date":"2006-01-02","date-time":"2006-01-02T15:04:05Z"}`,
		DateTime{
			Date:     time.Date(2006, time.January, 2, 0, 0, 0, 0, time.UTC),
			DateTime: time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
		},
	},

	"datetime_custom_struct": {
		`{"date":"2006-01-02","date-time":"2006-01-02T15:04:05Z"}`,
		DateTimeCustom{
			DateCustom:     time2time(time.Date(2006, time.January, 2, 0, 0, 0, 0, time.UTC)),
			DateTimeCustom: time2time(time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)),
		},
	},

	"additional_properties": {
		`{"a":true,"bar":"value","foo":true}`,
		AdditionalProperties{
			A: true,
			Extras: map[string]any{
				"bar": "value",
				"foo": true,
			},
		},
	},

	"recursive_struct": {
		`{"child":{"name":"Alex"},"name":"Robert"}`,
		Recursive{Name: "Robert", Child: &Recursive{Name: "Alex"}},
	},

	"unknown_struct_number": {
		`{"unknown":12}`,
		UnknownStruct{
			Unknown: 12.,
		},
	},

	"unknown_struct_map": {
		`{"unknown":{"foo":"bar"}}`,
		UnknownStruct{
			Unknown: map[string]any{
				"foo": "bar",
			},
		},
	},

	"tfsdk_string":             {`"hey"`, types.StringValue("hey")},
	"tfsdk_true":               {"true", types.BoolValue(true)},
	"tfsdk_false":              {"false", types.BoolValue(false)},
	"tfsdk_int":                {"1", types.Int64Value(1)},
	"tfsdk_int_bigger":         {"12324", types.Int64Value(12324)},
	"tfsdk_int_string_coerce":  {`"65"`, types.Int64Value(65)},
	"tfsdk_int_boolean_coerce": {"true", types.BoolValue(true)},
	"tfsdk_float_1.54":         {"1.54", type_helpers.NewFloat64ValueFromStringUnsafe("1.54")},
	"tfsdk_float_1.89":         {"1.89", type_helpers.NewFloat64ValueFromStringUnsafe("1.89")},
	"tfsdk_array_ptr":          {"[\"hi\",null]", &[]types.String{types.StringValue("hi"), types.StringNull()}},
	"tfsdk_dynamic_string":     {`"hey"`, types.DynamicValue(types.StringValue("hey"))},
	"tfsdk_dynamic_int":        {"5", types.DynamicValue(types.Int64Value(5))},

	"tfsdk_list": {
		"[1,2,3]",
		types.ListValueMust(
			basetypes.Int64Type{},
			[]attr.Value{basetypes.NewInt64Value(1), basetypes.NewInt64Value(2), basetypes.NewInt64Value(3)},
		),
	},

	"tfsdk_object": {
		`{"baz":4,"foo":"bar"}`,
		types.ObjectValueMust(
			map[string]attr.Type{"baz": basetypes.Int64Type{}, "foo": basetypes.StringType{}},
			map[string]attr.Value{"baz": basetypes.NewInt64Value(4), "foo": basetypes.NewStringValue("bar")},
		),
	},

	"tfsdk_dynamic_object": {
		`{"baz":4,"foo":"bar"}`,
		types.DynamicValue(
			types.ObjectValueMust(
				map[string]attr.Type{"baz": basetypes.Int64Type{}, "foo": basetypes.StringType{}},
				map[string]attr.Value{"baz": basetypes.NewInt64Value(4), "foo": basetypes.NewStringValue("bar")},
			),
		),
	},

	"embedded_tfsdk_struct": {
		`{"bool_value":true,` +
			`"data":{"embedded_int":17,"embedded_string":"embedded_string_value"},` +
			`"data_object":{"data_object":{"nested_int":19},"embedded_int":18,"embedded_string":"embedded_data_string_value"},` +
			`"float_value":3.14,` +
			`"list_object":["hi_list","there_list"],` +
			`"map_object":{"hi_map":"there_map"},` +
			`"nested_object_list":[{"embedded_int":20,"embedded_string":"nested_object_string"}],` +
			`"nested_object_map":{"nested_object_map_key":{"embedded_int":21,"embedded_string":"nested_object_string_in_map"}},` +
			`"nested_object_set":[{"embedded_int":21,"embedded_string":"nested_object_string_in_set"}],` +
			`"optional_array":["hi","there"],` +
			`"set_object":["hi_set","there_set"],` +
			`"string_value":"string_value"}`,
		TfsdkStructs{
			BoolValue:   types.BoolValue(true),
			StringValue: types.StringValue("string_value"),
			Data: &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("embedded_string_value"),
				EmbeddedInt:    types.Int64Value(17),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			},
			DataObject: customfield.NewObjectMust(ctx, &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("embedded_data_string_value"),
				EmbeddedInt:    types.Int64Value(18),
				DataObject: customfield.NewObjectMust(ctx, &DoubleNestedStruct{
					NestedInt: types.Int64Value(19),
				}),
			}),
			ListObject: customfield.NewListMust[basetypes.StringValue](ctx, []attr.Value{types.StringValue("hi_list"), types.StringValue("there_list")}),
			NestedObjectList: customfield.NewObjectListMust(ctx, []EmbeddedTfsdkStruct{{
				EmbeddedString: types.StringValue("nested_object_string"),
				EmbeddedInt:    types.Int64Value(20),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			}}),
			SetObject: customfield.NewSetMust[basetypes.StringValue](ctx, []attr.Value{types.StringValue("hi_set"), types.StringValue("there_set")}),
			NestedObjectSet: customfield.NewObjectSetMust(ctx, []EmbeddedTfsdkStruct{{
				EmbeddedString: types.StringValue("nested_object_string_in_set"),
				EmbeddedInt:    types.Int64Value(21),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			}}),
			MapObject: customfield.NewMapMust[basetypes.StringValue](ctx, map[string]types.String{"hi_map": types.StringValue("there_map")}),
			NestedObjectMap: customfield.NewObjectMapMust(ctx, map[string]EmbeddedTfsdkStruct{"nested_object_map_key": {
				EmbeddedString: types.StringValue("nested_object_string_in_map"),
				EmbeddedInt:    types.Int64Value(21),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			}}),
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
		},
	},

	"json_struct_nil1": {`{}`, JsonModel{}},
	"json_struct_nil2": {`{}`, JsonModel{}},
}

type ListWithNestedObj struct {
	A customfield.NestedObjectList[Embedded2] `tfsdk:"tfsdk_a" json:"a"`
}

type Embedded2 struct {
	B types.String      `tfsdk:"tfsdk_b" json:"b"`
	C *Inner            `tfsdk:"tfsdk_c" json:"c"`
	D *[]*Inner         `tfsdk:"tfsdk_d" json:"d"`
	E []string          `tfsdk:"tfsdk_e" json:"e"`
	F *map[string]Inner `tfsdk:"tfsdk_f" json:"f"`
}

type Inner struct {
	D types.String `tfsdk:"tfsdk_d" json:"d"`
}

var decode_only_tests = map[string]struct {
	buf string
	val any
}{
	"tfsdk_struct_decode": {
		`{"result":{"c":"7887590e1967befa70f48ffe9f61ce80","a":"88281d6015751d6172e7313b0c665b5e","extra":"property","another":2,"b":"http://example.com/example.html\t20"}}`,
		ResultEnvelope{RecordsModel{
			A: types.StringValue("88281d6015751d6172e7313b0c665b5e"),
			B: types.StringValue("http://example.com/example.html\t20"),
			C: types.StringValue("7887590e1967befa70f48ffe9f61ce80"),
		}},
	},

	"embedded_tfsdk_struct_nil": {
		`{}`,
		TfsdkStructs{
			BoolValue:        types.BoolNull(),
			StringValue:      types.StringNull(),
			Data:             nil,
			DataObject:       customfield.NullObject[EmbeddedTfsdkStruct](ctx),
			ListObject:       customfield.NullList[basetypes.StringValue](ctx),
			NestedObjectList: customfield.NullObjectList[EmbeddedTfsdkStruct](ctx),
			SetObject:        customfield.NullSet[basetypes.StringValue](ctx),
			NestedObjectSet:  customfield.NullObjectSet[EmbeddedTfsdkStruct](ctx),
			MapObject:        customfield.NullMap[basetypes.StringValue](ctx),
			NestedObjectMap:  customfield.NullObjectMap[EmbeddedTfsdkStruct](ctx),
			FloatValue:       types.Float64Null(),
			OptionalArray:    nil,
		},
	},

	"json_struct_decode": {
		`{"arr":[true,1,"one"],"arr2":[true,1,"one"],"bol":false,"map":{"nil":null,"bol":false,"str":"two"},"map2":{"bol":false,"nil":null,"str":"two"},"nil":null,"num":2,"str":"two"}`,
		JsonModel{
			Arr:  jsontypes.NewNormalizedValue(`[true,1,"one"]`),
			Bol:  jsontypes.NewNormalizedValue("false"),
			Map:  jsontypes.NewNormalizedValue(`{"nil":null,"bol":false,"str":"two"}`),
			Nil:  jsontypes.NewNormalizedNull(),
			Num:  jsontypes.NewNormalizedValue("2"),
			Str:  jsontypes.NewNormalizedValue(`"two"`),
			Arr2: []jsontypes.Normalized{jsontypes.NewNormalizedValue("true"), jsontypes.NewNormalizedValue("1"), jsontypes.NewNormalizedValue(`"one"`)},
			Map2: map[string]jsontypes.Normalized{"nil": jsontypes.NewNormalizedNull(), "bol": jsontypes.NewNormalizedValue("false"), "str": jsontypes.NewNormalizedValue(`"two"`)},
		},
	},

	"json_struct_nil3": {`{"nil":null}`, JsonModel{}},

	"nested_object_list_missing_nested_field": {
		`{"a":[{"b":"foo"}]}`,
		ListWithNestedObj{
			A: customfield.NewObjectListMust(ctx, []Embedded2{
				{
					B: types.StringValue("foo"),
					C: nil,
					D: nil,
					E: nil,
					F: nil,
				},
			}),
		},
	},
}

var encodeOnlyTests = map[string]struct {
	buf string
	val any
}{
	"datetime_pointer_struct": {
		`{"date":"2006-01-02","date-time":"2006-01-02T15:04:05Z"}`,
		DateTimePointer{
			Date:     P(time.Date(2006, time.January, 2, 0, 0, 0, 0, time.UTC)),
			DateTime: P(time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)),
		},
	},

	"date_map_struct": {
		`{"dates":{"a":"2006-01-02"}}`,
		DateMap{Dates: map[string]time.Time{"a": time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)}},
	},

	"tfsdk_null_string":  {"", types.StringNull()},
	"tfsdk_null_int":     {"", types.Int64Null()},
	"tfsdk_null_float":   {"", types.Float64Null()},
	"tfsdk_null_bool":    {"", types.BoolNull()},
	"tfsdk_null_dynamic": {"", types.DynamicNull()},

	"customfield_null_object": {
		"",
		customfield.NullObject[DoubleNestedStruct](ctx),
	},

	"tfsdk_struct_encode": {
		`{"result":{"a":"88281d6015751d6172e7313b0c665b5e","b":"http://example.com/example.html\t20"}}`,
		ResultEnvelope{RecordsModel{
			A: types.StringValue("88281d6015751d6172e7313b0c665b5e"),
			B: types.StringValue("http://example.com/example.html\t20"),
			C: types.StringValue("7887590e1967befa70f48ffe9f61ce80"),
		}},
	},

	"embedded_tfsdk_struct_nil": {
		`{}`,
		TfsdkStructs{
			BoolValue:   types.BoolNull(),
			StringValue: types.StringNull(),
			FloatValue:  types.Float64Null(),
		},
	},

	"json_struct_encode": {
		`{"arr":[true,1,"one"],"arr2":[true,1,"one"],"bol":false,"map":{"nil":null,"bol":false,"str":"two"},"map2":{"bol":false,"nil":null,"str":"two"},"nil":null,"num":2,"str":"two"}`,
		JsonModel{
			Arr:  jsontypes.NewNormalizedValue(`[true,1,"one"]`),
			Bol:  jsontypes.NewNormalizedValue("false"),
			Map:  jsontypes.NewNormalizedValue(`{"nil":null,"bol":false,"str":"two"}`),
			Nil:  jsontypes.NewNormalizedValue("null"),
			Num:  jsontypes.NewNormalizedValue("2"),
			Str:  jsontypes.NewNormalizedValue(`"two"`),
			Arr2: []jsontypes.Normalized{jsontypes.NewNormalizedValue("true"), jsontypes.NewNormalizedValue("1"), jsontypes.NewNormalizedValue(`"one"`)},
			Map2: map[string]jsontypes.Normalized{"nil": jsontypes.NewNormalizedNull(), "bol": jsontypes.NewNormalizedValue("false"), "str": jsontypes.NewNormalizedValue(`"two"`)},
		},
	},

	"json_struct_nil3": {`{"nil":null}`, JsonModel{Nil: jsontypes.NewNormalizedValue("null")}},

	"tfsdk_dynamic_number": {"5", types.DynamicValue(type_helpers.NewNumberValueFromStringUnsafe("5"))},

	"tfsdk_dynamic_tuple": {
		`[5,"hi"]`,
		types.DynamicValue(types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
			[]attr.Value{basetypes.NewInt64Value(5), basetypes.NewStringValue("hi")},
		)),
	},

	"tfsdk_tuple": {
		`[5,"hi"]`,
		types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
			[]attr.Value{basetypes.NewInt64Value(5), basetypes.NewStringValue("hi")},
		),
	},

	"tfsdk_nested_tuple": {
		`[10,["hey","there"]]`,
		types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.ListType{ElemType: basetypes.StringType{}}},
			[]attr.Value{basetypes.NewInt64Value(10), types.ListValueMust(basetypes.StringType{}, []attr.Value{basetypes.NewStringValue("hey"), basetypes.NewStringValue("there")})},
		),
	},

	"complex_nested_list_object": {
		`{"a":[{"b":"foo","c":{"d":"pointer_inner"},"d":[{"d":"list_pointer_inner_1"},{"d":"list_pointer_inner_2"}],"e":["a","b"],"f":{"a_key":{"d":"a_value"}}}]}`,
		ListWithNestedObj{
			A: customfield.NewObjectListMust(ctx, []Embedded2{
				{
					B: types.StringValue("foo"),
					C: P(Inner{D: types.StringValue("pointer_inner")}),
					D: P([]*Inner{P(Inner{D: types.StringValue("list_pointer_inner_1")}), P(Inner{D: types.StringValue("list_pointer_inner_2")})}),
					E: []string{"a", "b"},
					F: P(map[string]Inner{
						"a_key": {D: types.StringValue("a_value")},
					}),
				},
			}),
		},
	},

	"nested_map_pointer": {
		`{"outer":[{"a":{"a.b.*":"*"}}]}`,
		struct {
			Outer *[]*structWithMap `json:"outer,required"`
		}{
			Outer: P([]*structWithMap{
				P(structWithMap{A: P(map[string]types.String{"a.b.*": types.StringValue("*")})}),
			}),
		},
	},
}

type structWithMap struct {
	A *map[string]types.String `json:"a,required"`
}

func TestDecode(t *testing.T) {
	spew.Config.SortKeys = true
	for name, test := range merge(tests, decode_only_tests) {
		t.Run(name, func(t *testing.T) {
			resultValue := reflect.New(reflect.TypeOf(test.val))
			if err := Unmarshal([]byte(test.buf), resultValue.Interface()); err != nil {
				t.Fatalf("deserialization of %v failed with error %v", resultValue, err)
			}
			result := resultValue.Elem().Interface()
			if !reflect.DeepEqual(result, test.val) {
				t.Fatalf("incorrect deserialization for '%s':\nexpected:\n%s\nactual:\n%s\n", test.buf, spew.Sdump(test.val), spew.Sdump(result))
			}
		})
	}
}

func TestEncode(t *testing.T) {
	for name, test := range merge(tests, encodeOnlyTests) {
		if strings.HasSuffix(name, "_coerce") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			raw, err := Marshal(test.val)
			if err != nil {
				t.Fatalf("serialization of %v failed with error %v", test.val, err)
			}
			if string(raw) != test.buf {
				var expected, actual string
				errExpected := formatJson(test.buf, &expected)
				if errExpected != nil {
					// invalid json in the expected string is a test error so we panic
					panic(fmt.Sprintf("invalid expected JSON:\n%s\n%v", test.buf, errExpected))
				}
				errActual := formatJson(string(raw), &actual)
				if errActual != nil {
					t.Fatalf("invalid actual JSON:\n%s\n%v", string(raw), errActual)
				}
				t.Fatalf("expected:\n%s\nto serialize to \n%s\n but got \n%s\n", spew.Sdump(test.val), expected, actual)
			}
		})

	}
}

var updateTests = map[string]struct {
	state         any
	plan          any
	expected      string
	expectedPatch string
}{
	"true":           {true, true, "true", ""},
	"terraform_true": {types.BoolValue(true), types.BoolValue(true), "true", ""},

	"null to true":   {types.BoolNull(), types.BoolValue(true), "true", "true"},
	"null to false":  {types.BoolNull(), types.BoolValue(false), "false", "false"},
	"false to true":  {types.BoolValue(false), types.BoolValue(true), "true", "true"},
	"unset bool":     {types.BoolValue(false), types.BoolNull(), "null", "null"},
	"omit null bool": {types.BoolNull(), types.BoolNull(), "", ""},

	"string set":           {types.StringNull(), types.StringValue("two"), `"two"`, `"two"`},
	"null to empty string": {types.StringNull(), types.StringValue(""), `""`, `""`},
	"string update":        {types.StringValue("one"), types.StringValue("two"), `"two"`, `"two"`},
	"unset string":         {types.StringValue("hey"), types.StringNull(), "null", "null"},
	"omit null string":     {types.StringNull(), types.StringNull(), "", ""},
	"string unchanged":     {types.StringValue("one"), types.StringValue("one"), `"one"`, ""},

	"null to zero int": {types.Int64Null(), types.Int64Value(0), "0", "0"},
	"int set":          {types.Int64Null(), types.Int64Value(42), "42", "42"},
	"int update":       {types.Int64Value(42), types.Int64Value(43), "43", "43"},
	"unset int":        {types.Int64Value(42), types.Int64Null(), "null", "null"},
	"omit null int":    {types.Int64Null(), types.Int64Null(), "", ""},
	"int unchanged":    {types.Int64Value(42), types.Int64Value(42), "42", ""},

	"tuple set": {
		types.TupleNull([]attr.Type{types.Int64Type, types.StringType}),
		types.TupleValueMust([]attr.Type{types.Int64Type, types.StringType}, []attr.Value{types.Int64Value(1), types.StringValue("two")}),
		`[1,"two"]`,
		`[1,"two"]`,
	},
	"tuple update": {
		types.TupleValueMust([]attr.Type{types.Int64Type, types.StringType}, []attr.Value{types.Int64Value(1), types.StringValue("two")}),
		types.TupleValueMust([]attr.Type{types.Int64Type, types.StringType}, []attr.Value{types.Int64Value(1), types.StringValue("three")}),
		`[1,"three"]`,
		`[1,"three"]`,
	},
	"tuple unset": {
		types.TupleValueMust([]attr.Type{types.Int64Type, types.StringType}, []attr.Value{types.Int64Value(1), types.StringValue("two")}),
		types.TupleNull([]attr.Type{types.Int64Type, types.StringType}),
		`null`,
		`null`,
	},
	"tuple omit null": {
		types.TupleNull([]attr.Type{types.Int64Type, types.StringType}),
		types.TupleNull([]attr.Type{types.Int64Type, types.StringType}),
		``,
		``,
	},
	"tuple unchanged": {
		types.TupleValueMust([]attr.Type{types.Int64Type, types.StringType}, []attr.Value{types.Int64Value(1), types.StringValue("two")}),
		types.TupleValueMust([]attr.Type{types.Int64Type, types.StringType}, []attr.Value{types.Int64Value(1), types.StringValue("two")}),
		`[1,"two"]`,
		``,
	},

	"dynamic omit null":                     {types.DynamicNull(), types.DynamicNull(), "", ""},
	"dynamic omit underlying null state":    {types.DynamicValue(types.Int64Null()), types.DynamicNull(), "", ""},
	"dynamic omit underlying null plan":     {types.DynamicNull(), types.DynamicValue(types.Int64Null()), "", ""},
	"dynamic omit unknown":                  {types.DynamicUnknown(), types.DynamicUnknown(), "", ""},
	"dynamic omit underlying unknown state": {types.DynamicValue(types.Int64Unknown()), types.DynamicUnknown(), "", ""},
	"dynamic omit underlying unknown plan":  {types.DynamicUnknown(), types.DynamicValue(types.Int64Unknown()), "", ""},
	"dynamic unset null":                    {types.DynamicValue(types.Int64Value(4)), types.DynamicNull(), "null", "null"},
	"dynamic int set":                       {types.DynamicNull(), types.DynamicValue(types.Int64Value(5)), "5", "5"},
	"dynamic int update":                    {types.DynamicValue(types.Int64Value(4)), types.DynamicValue(types.Int64Value(5)), "5", "5"},
	"dynamic int unchanged":                 {types.DynamicValue(types.Int64Value(4)), types.DynamicValue(types.Int64Value(4)), "4", ""},

	// Test case for dynamic type conversion: state has ListValue, plan has TupleValue
	"dynamic list to tuple conversion": {
		types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		types.DynamicValue(types.TupleValueMust([]attr.Type{types.StringType, types.StringType}, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		`["foo","bar"]`,
		``,
	},

	"normalized list to tuple conversion": {
		customfield.RawNormalizedDynamicValueFrom(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		customfield.RawNormalizedDynamicValueFrom(types.TupleValueMust([]attr.Type{types.StringType, types.StringType}, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		`["foo","bar"]`,
		``,
	},

	// Test case for reverse scenario: state has TupleValue, plan has ListValue
	"dynamic tuple to list conversion": {
		types.DynamicValue(types.TupleValueMust([]attr.Type{types.StringType, types.StringType}, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		`["foo","bar"]`,
		``,
	},

	"normalized dynamic tuple to list conversion": {
		customfield.RawNormalizedDynamicValueFrom(types.TupleValueMust([]attr.Type{types.StringType, types.StringType}, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		customfield.RawNormalizedDynamicValueFrom(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
		`["foo","bar"]`,
		``,
	},

	// Test case for heterogeneous tuple vs homogeneous list
	"dynamic list to heterogeneous tuple": {
		types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("hello"), types.StringValue("world")})),
		types.DynamicValue(types.TupleValueMust([]attr.Type{types.StringType, types.Int64Type}, []attr.Value{types.StringValue("hello"), types.Int64Value(42)})),
		`["hello",42]`,
		`["hello",42]`,
	},

	"normalized dynamic list to heterogeneous tuple": {
		customfield.RawNormalizedDynamicValueFrom(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("hello"), types.StringValue("world")})),
		customfield.RawNormalizedDynamicValueFrom(types.TupleValueMust([]attr.Type{types.StringType, types.Int64Type}, []attr.Value{types.StringValue("hello"), types.Int64Value(42)})),
		`["hello",42]`,
		`["hello",42]`,
	},

	"set struct fields": {
		TfsdkStructs{},
		TfsdkStructs{
			BoolValue:     types.BoolValue(true),
			StringValue:   types.StringValue("string_value"),
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("embedded_string_value"),
				EmbeddedInt:    types.Int64Value(17),
			},
		},
		`{"bool_value":true,"data":{"embedded_int":17,"embedded_string":"embedded_string_value"},"float_value":3.14,"optional_array":["hi","there"],"string_value":"string_value"}`,
		`{"bool_value":true,"data":{"embedded_int":17,"embedded_string":"embedded_string_value"},"float_value":3.14,"optional_array":["hi","there"],"string_value":"string_value"}`,
	},

	"update some struct fields": {
		TfsdkStructs{
			BoolValue:   types.BoolValue(true),
			StringValue: types.StringValue("string_value"),
			FloatValue:  type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
		},
		TfsdkStructs{
			BoolValue:   types.BoolValue(false),
			StringValue: types.StringValue("another_string"),
			FloatValue:  type_helpers.NewFloat64ValueFromStringUnsafe("1.14"),
		},
		`{"bool_value":false,"float_value":1.14,"string_value":"another_string"}`,
		`{"bool_value":false,"float_value":1.14,"string_value":"another_string"}`,
	},

	"unset nested struct fields": {
		TfsdkStructs{
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedInt: types.Int64Value(17),
			},
		},
		TfsdkStructs{
			OptionalArray: &[]types.String{types.StringValue("hi")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedInt: types.Int64Null(),
			},
		},
		`{"data":{"embedded_int":null},"optional_array":["hi"]}`,
		`{"data":{"embedded_int":null},"optional_array":["hi"]}`,
	},

	"unset struct fields": {
		TfsdkStructs{
			BoolValue:     types.BoolValue(true),
			StringValue:   types.StringValue("string_value"),
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("embedded_string_value"),
				EmbeddedInt:    types.Int64Value(17),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			},
		},
		TfsdkStructs{},
		`{"bool_value":null,"data":null,"float_value":null,"optional_array":null,"string_value":null}`,
		`{"bool_value":null,"data":null,"float_value":null,"optional_array":null,"string_value":null}`,
	},

	"nested object null to non-null": {
		TfsdkStructs{
			DataObject: customfield.NullObject[EmbeddedTfsdkStruct](ctx),
		},
		TfsdkStructs{
			DataObject: customfield.NewObjectMust(ctx, &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("new_value"),
				EmbeddedInt:    types.Int64Value(42),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			}),
		},
		`{"data_object":{"embedded_int":42,"embedded_string":"new_value"}}`,
		`{"data_object":{"embedded_int":42,"embedded_string":"new_value"}}`,
	},

	"nested object non-null to null": {
		TfsdkStructs{
			DataObject: customfield.NewObjectMust(ctx, &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("old_value"),
				EmbeddedInt:    types.Int64Value(10),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			}),
		},
		TfsdkStructs{
			DataObject: customfield.NullObject[EmbeddedTfsdkStruct](ctx),
		},
		`{"data_object":null}`,
		`{"data_object":null}`,
	},

	"nested object with null state preserves null": {
		customfield.NullObject[TfsdkStructs](ctx),
		customfield.NullObject[TfsdkStructs](ctx),
		``,
		``,
	},

	"nested object list null to non-null": {
		customfield.NullObjectList[TfsdkStructs](ctx),
		customfield.NewObjectListMust(ctx, []TfsdkStructs{
			{
				BoolValue:   types.BoolValue(true),
				StringValue: types.StringValue("test"),
			},
		}),
		`[{"bool_value":true,"string_value":"test"}]`,
		`[{"bool_value":true,"string_value":"test"}]`,
	},

	"nested object list non-null to null": {
		customfield.NewObjectListMust(ctx, []TfsdkStructs{
			{
				BoolValue:   types.BoolValue(true),
				StringValue: types.StringValue("test"),
			},
		}),
		customfield.NullObjectList[TfsdkStructs](ctx),
		`null`,
		`null`,
	},

	"nested object list with null state preserves null": {
		customfield.NullObjectList[TfsdkStructs](ctx),
		customfield.NullObjectList[TfsdkStructs](ctx),
		``,
		``,
	},

	"nested object map null to non-null": {
		customfield.NullObjectMap[TfsdkStructs](ctx),
		customfield.NewObjectMapMust(ctx, map[string]TfsdkStructs{
			"key1": {
				BoolValue:   types.BoolValue(true),
				StringValue: types.StringValue("test"),
			},
		}),
		`{"key1":{"bool_value":true,"string_value":"test"}}`,
		`{"key1":{"bool_value":true,"string_value":"test"}}`,
	},

	"nested object map non-null to null": {
		customfield.NewObjectMapMust(ctx, map[string]TfsdkStructs{
			"key1": {
				BoolValue:   types.BoolValue(true),
				StringValue: types.StringValue("test"),
			},
		}),
		customfield.NullObjectMap[TfsdkStructs](ctx),
		`null`,
		`null`,
	},

	"nested object map with null state preserves null": {
		customfield.NullObjectMap[TfsdkStructs](ctx),
		customfield.NullObjectMap[TfsdkStructs](ctx),
		``,
		``,
	},

	"nested object set null to non-null": {
		customfield.NullObjectSet[TfsdkStructs](ctx),
		customfield.NewObjectSetMust(ctx, []TfsdkStructs{
			{
				BoolValue:   types.BoolValue(true),
				StringValue: types.StringValue("test"),
			},
		}),
		`[{"bool_value":true,"string_value":"test"}]`,
		`[{"bool_value":true,"string_value":"test"}]`,
	},

	"nested object set non-null to null": {
		customfield.NewObjectSetMust(ctx, []TfsdkStructs{
			{
				BoolValue:   types.BoolValue(true),
				StringValue: types.StringValue("test"),
			},
		}),
		customfield.NullObjectSet[TfsdkStructs](ctx),
		`null`,
		`null`,
	},

	"nested object set with null state preserves null": {
		customfield.NullObjectSet[TfsdkStructs](ctx),
		customfield.NullObjectSet[TfsdkStructs](ctx),
		``,
		``,
	},

	"list null to non-null": {
		customfield.NullList[types.String](ctx),
		customfield.NewListMust[types.String](ctx, []attr.Value{
			types.StringValue("test1"),
			types.StringValue("test2"),
		}),
		`["test1","test2"]`,
		`["test1","test2"]`,
	},

	"list non-null to null": {
		customfield.NewListMust[types.String](ctx, []attr.Value{
			types.StringValue("test1"),
			types.StringValue("test2"),
		}),
		customfield.NullList[types.String](ctx),
		`null`,
		`null`,
	},

	"list with null state preserves null": {
		customfield.NullList[types.String](ctx),
		customfield.NullList[types.String](ctx),
		``,
		``,
	},

	"map null to non-null": {
		customfield.NullMap[types.String](ctx),
		customfield.NewMapMust[types.String](ctx, map[string]types.String{
			"key1": types.StringValue("value1"),
			"key2": types.StringValue("value2"),
		}),
		`{"key1":"value1","key2":"value2"}`,
		`{"key1":"value1","key2":"value2"}`,
	},

	"map non-null to null": {
		customfield.NewMapMust[types.String](ctx, map[string]types.String{
			"key1": types.StringValue("value1"),
			"key2": types.StringValue("value2"),
		}),
		customfield.NullMap[types.String](ctx),
		`{"key1":null,"key2":null}`,
		`{"key1":null,"key2":null}`,
	},

	"map with null state preserves null": {
		customfield.NullMap[types.String](ctx),
		customfield.NullMap[types.String](ctx),
		``,
		``,
	},

	"replaced_whole map with a key removed": {
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1"), "key2": types.StringValue("value2")}),
		replacedWhole(map[string]types.String{"key2": types.StringValue("value2")}),
		`{"claims":{"key2":"value2"}}`,
		`{"claims":{"key2":"value2"}}`,
	},

	"replaced_whole map with a key changed and a key added": {
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1"), "key2": types.StringValue("value2")}),
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1"), "key2": types.StringValue("changed"), "key3": types.StringValue("value3")}),
		`{"claims":{"key1":"value1","key2":"changed","key3":"value3"}}`,
		`{"claims":{"key1":"value1","key2":"changed","key3":"value3"}}`,
	},

	"replaced_whole map unchanged": {
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1")}),
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1")}),
		`{"claims":{"key1":"value1"}}`,
		`{}`,
	},

	"replaced_whole map non-null to empty": {
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1")}),
		replacedWhole(map[string]types.String{}),
		`{"claims":{}}`,
		`{"claims":{}}`,
	},

	"replaced_whole map non-null to null": {
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1")}),
		ReplacedWholeStruct{customfield.NullMap[types.String](ctx)},
		`{"claims":{}}`,
		`{"claims":{}}`,
	},

	"replaced_whole map empty to null": {
		replacedWhole(map[string]types.String{}),
		ReplacedWholeStruct{customfield.NullMap[types.String](ctx)},
		`{}`,
		`{}`,
	},

	"replaced_whole map non-null to unknown": {
		replacedWhole(map[string]types.String{"key1": types.StringValue("value1")}),
		ReplacedWholeStruct{customfield.UnknownMap[types.String](ctx)},
		`{}`,
		`{}`,
	},

	"set null to non-null": {
		customfield.NullSet[types.String](ctx),
		customfield.NewSetMust[types.String](ctx, []attr.Value{
			types.StringValue("test1"),
			types.StringValue("test2"),
		}),
		`["test1","test2"]`,
		`["test1","test2"]`,
	},

	"set non-null to null": {
		customfield.NewSetMust[types.String](ctx, []attr.Value{
			types.StringValue("test1"),
			types.StringValue("test2"),
		}),
		customfield.NullSet[types.String](ctx),
		`null`,
		`null`,
	},

	"set with null state preserves null": {
		customfield.NullSet[types.String](ctx),
		customfield.NullSet[types.String](ctx),
		``,
		``,
	},

	"set empty array": {
		TfsdkStructs{
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
		},
		TfsdkStructs{
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{},
		},
		`{"float_value":3.14,"optional_array":[]}`,
		`{"optional_array":[]}`,
	},

	"set nested map": {
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{}),
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
			"Key2": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value2")})),
		}),
		`{"Key1":["Value1"],"Key2":["Value2"]}`,
		`{"Key1":["Value1"],"Key2":["Value2"]}`,
	},

	"unchanged nested struct": {
		TfsdkStructs{
			BoolValue:     types.BoolValue(true),
			StringValue:   types.StringValue("string_value"),
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("embedded_string_value"),
				EmbeddedInt:    types.Int64Value(17),
			},
		},
		TfsdkStructs{
			BoolValue:     types.BoolValue(true),
			StringValue:   types.StringValue("string_value"),
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("embedded_string_value"),
				EmbeddedInt:    types.Int64Value(17),
			},
		},
		`{"bool_value":true,"data":{"embedded_int":17,"embedded_string":"embedded_string_value"},"float_value":3.14,"optional_array":["hi","there"],"string_value":"string_value"}`,
		// MarshalForPatch returns {} (not nil) at the root when nothing changed,
		// so the caller always has a valid JSON body to send.
		`{}`,
	},

	"nested value changed in nested struct": {
		TfsdkStructs{
			BoolValue:     types.BoolValue(true),
			StringValue:   types.StringValue("string_value"),
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("embedded_string_value"),
				EmbeddedInt:    types.Int64Value(17),
			},
		},
		TfsdkStructs{
			BoolValue:     types.BoolValue(true),
			StringValue:   types.StringValue("string_value"),
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
			Data: &EmbeddedTfsdkStruct{
				EmbeddedString: types.StringValue("changed_string_value"),
				EmbeddedInt:    types.Int64Value(17),
			},
		},
		`{"bool_value":true,"data":{"embedded_int":17,"embedded_string":"changed_string_value"},"float_value":3.14,"optional_array":["hi","there"],"string_value":"string_value"}`,
		`{"data":{"embedded_string":"changed_string_value"}}`,
	},

	"set array element": {
		TfsdkStructs{
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("one"), types.StringValue("two")},
			ListObject:    customfield.NewListMust[basetypes.StringValue](ctx, []attr.Value{types.StringValue("three"), types.StringValue("four")}),
		},
		TfsdkStructs{
			FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
			OptionalArray: &[]types.String{types.StringValue("five"), types.StringValue("two")},
			ListObject:    customfield.NewListMust[basetypes.StringValue](ctx, []attr.Value{types.StringValue("six"), types.StringValue("four")}),
		},
		`{"float_value":3.14,"list_object":["six","four"],"optional_array":["five","two"]}`,
		`{"list_object":["six","four"],"optional_array":["five","two"]}`,
	},

	"set nested array value": {
		customfield.NewObjectListMust(ctx, []EmbeddedTfsdkStruct{
			{
				EmbeddedString: types.StringValue("string value"),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			},
			{
				EmbeddedString: types.StringValue("string value2"),
				DataObject: customfield.NewObjectMust(ctx, &DoubleNestedStruct{
					NestedInt: types.Int64Value(19),
				}),
			},
		}),
		customfield.NewObjectListMust(ctx, []EmbeddedTfsdkStruct{
			{
				EmbeddedString: types.StringValue("string value"),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			},
			{
				EmbeddedString: types.StringValue("string value2"),
				DataObject: customfield.NewObjectMust(ctx, &DoubleNestedStruct{
					NestedInt: types.Int64Value(20), // only changed this property
				}),
			},
		}),
		`[{"embedded_string":"string value"},{"data_object":{"nested_int":20},"embedded_string":"string value2"}]`,
		`[{"embedded_string":"string value"},{"data_object":{"nested_int":20},"embedded_string":"string value2"}]`,
	},

	"remove array value encodes": {
		customfield.NewObjectListMust(ctx, []EmbeddedTfsdkStruct{
			{
				EmbeddedString: types.StringValue("string value"),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			},
			{
				EmbeddedString: types.StringValue("string value2"),
				DataObject: customfield.NewObjectMust(ctx, &DoubleNestedStruct{
					NestedInt: types.Int64Value(20),
				}),
			},
		}),
		customfield.NewObjectListMust(ctx, []EmbeddedTfsdkStruct{
			{
				EmbeddedString: types.StringValue("string value"),
				DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
			},
		}),
		`[{"embedded_string":"string value"}]`,
		`[{"embedded_string":"string value"}]`,
	},

	"set custom map list": {
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{}),
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
			"Key2": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value2")})),
		}),
		`{"Key1":["Value1"],"Key2":["Value2"]}`,
		`{"Key1":["Value1"],"Key2":["Value2"]}`,
	},

	"set built-in map list": {
		map[string][]*string{},
		map[string][]*string{
			"Key1": {P("Value1")},
			"Key2": {P("Value2")},
		},
		`{"Key1":["Value1"],"Key2":["Value2"]}`,
		`{"Key1":["Value1"],"Key2":["Value2"]}`,
	},

	"remove all keys from a custom map": {
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
			"Key2": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value2")})),
		}),
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{}),
		`{"Key1":null,"Key2":null}`,
		`{"Key1":null,"Key2":null}`,
	},

	"update to add a key to a custom map": {
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
		}),
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
			"Key2": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value2")})),
		}),
		`{"Key1":["Value1"],"Key2":["Value2"]}`,
		`{"Key2":["Value2"]}`,
	},

	"update a nested array in a custom map": {
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
			"Key2": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value2")})),
		}),
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
			"Key2": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value3"), basetypes.NewStringValue("Value2")})),
		}),
		`{"Key1":["Value1"],"Key2":["Value3","Value2"]}`,
		`{"Key2":["Value3","Value2"]}`,
	},

	"unset custom map": {
		customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
			"Key1": DropDiagnostic(customfield.NewList[types.String](ctx, []types.String{basetypes.NewStringValue("Value1")})),
		}),
		customfield.NullMap[customfield.List[types.String]](ctx),
		`{"Key1":null}`,
		`{"Key1":null}`,
	},

	"unset key in built-in map": {
		map[string]*string{
			"Key1": P("Value1"),
			"Key2": P("Value2"),
		},
		map[string]*string{
			"Key1": P("Value1"),
		},
		`{"Key1":"Value1","Key2":null}`,
		`{"Key2":null}`,
	},

	"set custom object map": {
		customfield.NullObjectMap[TfsdkStructs](ctx),
		customfield.NewObjectMapMust(ctx, map[string]TfsdkStructs{
			"Key1": {
				BoolValue:     types.BoolValue(true),
				StringValue:   types.StringValue("string_value"),
				FloatValue:    type_helpers.NewFloat64ValueFromStringUnsafe("3.14"),
				OptionalArray: &[]types.String{types.StringValue("hi"), types.StringValue("there")},
				Data: &EmbeddedTfsdkStruct{
					EmbeddedString: types.StringValue("embedded_string_value"),
					EmbeddedInt:    types.Int64Value(17),
				},
			},
		}),
		`{"Key1":{"bool_value":true,"data":{"embedded_int":17,"embedded_string":"embedded_string_value"},"float_value":3.14,"optional_array":["hi","there"],"string_value":"string_value"}}`,
		`{"Key1":{"bool_value":true,"data":{"embedded_int":17,"embedded_string":"embedded_string_value"},"float_value":3.14,"optional_array":["hi","there"],"string_value":"string_value"}}`,
	},

	"set nested value on custom object map": {
		customfield.NewObjectMapMust(ctx, map[string]TfsdkStructs{
			"OuterKey": {
				NestedObjectMap: customfield.NewObjectMapMust(ctx, map[string]EmbeddedTfsdkStruct{
					"NestedKey": {
						EmbeddedInt:    types.Int64Value(16),
						EmbeddedString: types.StringValue("nested_string_value"),
					},
				}),
			},
		}),
		customfield.NewObjectMapMust(ctx, map[string]TfsdkStructs{
			"OuterKey": {
				NestedObjectMap: customfield.NewObjectMapMust(ctx, map[string]EmbeddedTfsdkStruct{
					"NestedKey": {
						EmbeddedInt:    types.Int64Value(17),
						EmbeddedString: types.StringValue("nested_string_value"),
					},
				}),
			},
		}),
		`{"OuterKey":{"nested_object_map":{"NestedKey":{"embedded_int":17,"embedded_string":"nested_string_value"}}}}`,
		`{"OuterKey":{"nested_object_map":{"NestedKey":{"embedded_int":17}}}}`,
	},

	"encode_state_for_unknown with unknown plan": {
		EncodeStateForUnknownStruct{
			NormalField:                     types.StringValue("state_normal"),
			ComputedWithForceEncode:         types.StringValue("computed value from state"),
			ComputedWithStateEncode:         types.StringValue("computed value 2"),
			ComputedOptionalWithStateEncode: types.StringValue("computed optional from state"),
			ComputedOptionalRegular:         types.StringValue("computed optional regular"),
			ComputedRegular:                 types.StringValue("computed regular"),
		},
		EncodeStateForUnknownStruct{
			NormalField:                     types.StringUnknown(),
			ComputedWithForceEncode:         types.StringUnknown(),
			ComputedWithStateEncode:         types.StringUnknown(),
			ComputedOptionalWithStateEncode: types.StringUnknown(),
			ComputedOptionalRegular:         types.StringUnknown(),
			ComputedRegular:                 types.StringUnknown(),
		},
		// Expected result: only values with "encode_state_for_unknown" are encoded
		`{"computed_optional_state_encode":"computed optional from state","computed_state_encode":"computed value 2"}`,
		// MarshalForPatch returns {} (not nil) at the root when all fields are unknown,
		// so the caller always has a valid JSON body to send.
		// NOTE: force_encode should probably override patch behavior, but we don't support that for now
		`{}`,
	},

	"encode_state_for_unknown with known plan": {
		EncodeStateForUnknownStruct{
			NormalField:                     types.StringValue("state_normal"),
			ComputedWithForceEncode:         types.StringValue("computed value from state"),
			ComputedWithStateEncode:         types.StringValue("computed value 2"),
			ComputedOptionalWithStateEncode: types.StringValue("computed optional from state"),
			ComputedOptionalRegular:         types.StringValue("computed optional regular"),
			ComputedRegular:                 types.StringValue("computed regular"),
		},
		EncodeStateForUnknownStruct{
			NormalField:                     types.StringValue("plan normal"),
			ComputedWithForceEncode:         types.StringValue("plan A"),
			ComputedWithStateEncode:         types.StringValue("plan B"),
			ComputedOptionalWithStateEncode: types.StringValue("plan C"),
			ComputedOptionalRegular:         types.StringValue("plan D"),
			ComputedRegular:                 types.StringValue("plan E"),
		},
		// Expected result: we use value from plan for all computed optional fields
		// & for computed fields with force_encode state
		`{"computed_force_encode":"plan A","computed_optional_regular":"plan D","computed_optional_state_encode":"plan C","computed_state_encode":"plan B","normal_field":"plan normal"}`,
		// These show up even w/ patch b/c plan and state values are different; in reality, computed value shouldn't differ b/t plan and state
		`{"computed_force_encode":"plan A","computed_optional_regular":"plan D","computed_optional_state_encode":"plan C","computed_state_encode":"plan B","normal_field":"plan normal"}`},

	"encode_state_for_unknown with null state": {
		EncodeStateForUnknownStruct{
			NormalField:                     types.StringNull(),
			ComputedWithForceEncode:         types.StringNull(),
			ComputedWithStateEncode:         types.StringNull(),
			ComputedOptionalWithStateEncode: types.StringNull(),
			ComputedOptionalRegular:         types.StringNull(),
			ComputedRegular:                 types.StringNull(),
		},
		EncodeStateForUnknownStruct{
			NormalField:                     types.StringUnknown(),
			ComputedWithForceEncode:         types.StringUnknown(),
			ComputedWithStateEncode:         types.StringUnknown(),
			ComputedOptionalWithStateEncode: types.StringUnknown(),
			ComputedOptionalRegular:         types.StringUnknown(),
			ComputedRegular:                 types.StringUnknown(),
		},
		// Don't copy null fields from state
		`{}`,
		// MarshalForPatch returns {} (not nil) at the root when all fields are unknown,
		// so the caller always has a valid JSON body to send.
		`{}`,
	},
}

func TestUpdateEncoding(t *testing.T) {
	for name, test := range updateTests {
		t.Run(name, func(t *testing.T) {
			t.Run("MarshalForUpdate", func(t *testing.T) {
				raw, err := MarshalForUpdate(test.plan, test.state)
				if err != nil {
					t.Fatalf("serialization of %v, %v failed with error %v", test.plan, test.state, err)
				}
				if string(raw) != test.expected {
					t.Fatalf("expected %+#v, %+#v to serialize to \n%s\n but got \n%s\n", test.state, test.plan, test.expected, string(raw))
				}
			})
			t.Run("MarshalForPatch", func(t *testing.T) {
				raw, err := MarshalForPatch(test.plan, test.state)
				if err != nil {
					t.Fatalf("serialization of %v, %v failed with error %v", test.plan, test.state, err)
				}
				if string(raw) != test.expectedPatch {
					t.Fatalf("expected %+#v, %+#v to serialize to \n%s\n but got \n%s\n", test.state, test.plan, test.expectedPatch, string(raw))
				}
			})
		})
	}
}

// TestMarshalForPatch_AllFieldsUnknown tests that MarshalForPatch returns an
// empty JSON object (not nil) when every serializable field in the plan is
// unknown. This situation arises during Terraform applies where the only
// pending diff is a computed_optional field that is "known after apply" — no
// real user change has been made, but Terraform still calls Update. Returning
// nil bytes would produce an empty HTTP request body and cause a 400 from the
// API. Returning "{}" lets the server treat it as a no-op PATCH.
func TestMarshalForPatch_AllFieldsUnknown(t *testing.T) {
	// EncodeStateForUnknownStruct has computed_optional fields (ComputedOptionalRegular,
	// ComputedOptionalWithStateEncode) alongside a normal field and computed fields.
	// Set every field to unknown in the plan, leaving the state with real values.
	plan := EncodeStateForUnknownStruct{
		NormalField:                     types.StringUnknown(),
		ComputedWithForceEncode:         types.StringUnknown(),
		ComputedWithStateEncode:         types.StringUnknown(),
		ComputedOptionalWithStateEncode: types.StringUnknown(),
		ComputedOptionalRegular:         types.StringUnknown(),
		ComputedRegular:                 types.StringUnknown(),
	}
	state := EncodeStateForUnknownStruct{
		NormalField:                     types.StringValue("old normal"),
		ComputedWithForceEncode:         types.StringValue("old force"),
		ComputedWithStateEncode:         types.StringValue("old state encode"),
		ComputedOptionalWithStateEncode: types.StringValue("old opt state encode"),
		ComputedOptionalRegular:         types.StringValue("old opt regular"),
		ComputedRegular:                 types.StringValue("old computed"),
	}

	raw, err := MarshalForPatch(plan, state)
	if err != nil {
		t.Fatalf("MarshalForPatch failed: %v", err)
	}
	if raw == nil {
		t.Fatal("MarshalForPatch returned nil; expected '{}' so the caller has a valid request body")
	}
	if string(raw) != "{}" {
		t.Fatalf("expected '{}' but got %s", string(raw))
	}
}

var decode_from_value_tests = map[string]struct {
	buf      string
	starting any
	expected any
}{

	"tfsdk_dynamic_null": {
		`null`,
		types.DynamicNull(),
		types.DynamicNull(),
	},

	"tfsdk_dynamic_string_from_null": {
		`"hey"`,
		types.DynamicNull(),
		types.DynamicValue(types.StringValue("hey")),
	},

	"tfsdk_dynamic_string_from_unknown": {
		`"hey"`,
		types.DynamicUnknown(),
		types.DynamicValue(types.StringValue("hey")),
	},

	"tfsdk_dynamic_string_from_value": {
		`"hey"`,
		types.DynamicValue(types.StringValue("before_value")),
		types.DynamicValue(types.StringValue("hey")),
	},

	"tfsdk_dynamic_number": {
		"5",
		types.DynamicValue(basetypes.NewNumberNull()),
		types.DynamicValue(type_helpers.NewNumberValueFromStringUnsafe("5")),
	},

	"tfsdk_dynamic_int_from_null": {
		`14`,
		types.DynamicNull(),
		types.DynamicValue(types.Int64Value(14)),
	},

	"tfsdk_dynamic_int_from_unknown": {
		`14`,
		types.DynamicUnknown(),
		types.DynamicValue(types.Int64Value(14)),
	},

	"tfsdk_dynamic_int_from_value": {
		`14`,
		types.DynamicValue(types.Int64Value(5)),
		types.DynamicValue(types.Int64Value(14)),
	},

	"tfsdk_dynamic_tuple": {
		`[5,"hi"]`,
		types.DynamicValue(types.TupleNull(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
		)),
		types.DynamicValue(types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
			[]attr.Value{basetypes.NewInt64Value(5), basetypes.NewStringValue("hi")},
		)),
	},

	"tfsdk_map_value": {
		`{"foo":1,"bar":4}`,
		types.MapNull(types.Int64Type),
		types.MapValueMust(types.Int64Type, map[string]attr.Value{"foo": types.Int64Value(1), "bar": types.Int64Value(4)}),
	},

	"tfsdk_tuple": {
		`[5,"hi"]`,
		types.TupleNull(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
		),
		types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
			[]attr.Value{basetypes.NewInt64Value(5), basetypes.NewStringValue("hi")},
		),
	},

	"tfsdk_tuple_existing": {
		`[10,"hello there"]`,
		types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
			[]attr.Value{basetypes.NewInt64Value(5), basetypes.NewStringValue("hi")},
		),
		types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
			[]attr.Value{basetypes.NewInt64Value(10), basetypes.NewStringValue("hello there")},
		),
	},

	"tfsdk_tuple_missing_values": {
		`[]`,
		types.TupleNull(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
		),
		types.TupleValueMust(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
			[]attr.Value{basetypes.NewInt64Null(), basetypes.NewStringNull()},
		),
	},

	"tfsdk_tuple_single_object": {
		`[{"non":"array"}]`,
		types.TupleNull(
			[]attr.Type{basetypes.ObjectType{AttrTypes: map[string]attr.Type{"non": basetypes.StringType{}}}, basetypes.StringType{}},
		),
		types.TupleValueMust(
			[]attr.Type{basetypes.ObjectType{AttrTypes: map[string]attr.Type{"non": basetypes.StringType{}}}, basetypes.StringType{}},
			[]attr.Value{
				basetypes.NewObjectValueMust(
					map[string]attr.Type{"non": basetypes.StringType{}},
					map[string]attr.Value{"non": basetypes.NewStringValue("array")},
				),
				basetypes.NewStringNull(),
			},
		),
	},

	"tfsdk_tuple_non_array_num_error": {
		`5`,
		types.TupleNull(
			[]attr.Type{basetypes.Int64Type{}, basetypes.StringType{}},
		),
		fmt.Errorf("apijson: cannot deserialize unexpected type Number to types.TupleValue"),
	},

	"tfsdk_tuple_non_array_object_error": {
		`{"non":"array"}`,
		types.TupleNull(
			[]attr.Type{basetypes.ObjectType{AttrTypes: map[string]attr.Type{"non": basetypes.StringType{}}}, basetypes.StringType{}},
		),
		fmt.Errorf("apijson: cannot deserialize unexpected type JSON to types.TupleValue"),
	},

	"tfsdk_map_value_existing_data": {
		`{"foo":1,"bar":4}`,
		types.MapValueMust(types.Int64Type, map[string]attr.Value{"baz": types.Int64Value(2)}),
		types.MapValueMust(types.Int64Type, map[string]attr.Value{"foo": types.Int64Value(1), "bar": types.Int64Value(4)}),
	},

	"tfsdk_object_with_attributes": {
		`{"baz":4,"foo":["bar","baz"]}`,
		types.ObjectNull(
			map[string]attr.Type{"baz": types.Int64Type, "foo": types.SetType{ElemType: types.StringType}},
		),
		types.ObjectValueMust(
			map[string]attr.Type{"baz": types.Int64Type, "foo": types.SetType{ElemType: types.StringType}},
			map[string]attr.Value{"baz": types.Int64Value(4), "foo": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("bar"), types.StringValue("baz")})},
		),
	},

	"tfsdk_dynamic_object_with_attributes": {
		`{"baz":4,"foo":["bar","baz"]}`,
		types.DynamicValue(
			types.ObjectNull(
				map[string]attr.Type{"baz": types.Int64Type, "foo": types.SetType{ElemType: types.StringType}},
			),
		),
		types.DynamicValue(
			types.ObjectValueMust(
				map[string]attr.Type{"baz": types.Int64Type, "foo": types.SetType{ElemType: types.StringType}},
				map[string]attr.Value{"baz": types.Int64Value(4), "foo": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("bar"), types.StringValue("baz")})},
			),
		),
	},

	// note it creates a list this time because the dynamic doesn't contain type information
	"tfsdk_dynamic_object_without_attributes": {
		`{"baz":4,"foo":["bar","baz"]}`,
		types.DynamicNull(),
		types.DynamicValue(
			types.ObjectValueMust(
				map[string]attr.Type{"baz": types.Int64Type, "foo": types.ListType{ElemType: types.StringType}},
				map[string]attr.Value{"baz": types.Int64Value(4), "foo": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("bar"), types.StringValue("baz")})},
			),
		),
	},

	// Test case for heterogeneous JSON array inference - should create TupleValue, not ListValue
	"tfsdk_dynamic_heterogeneous_array_inference": {
		`["hello",42]`,
		types.DynamicNull(),
		types.DynamicValue(types.TupleValueMust(
			[]attr.Type{types.StringType, types.Int64Type},
			[]attr.Value{types.StringValue("hello"), types.Int64Value(42)},
		)),
	},

	"tfsdk_normalized_dynamic_heterogeneous_array_inference": {
		`["hello",42]`,
		customfield.RawNormalizedDynamicValue(basetypes.NewDynamicNull()),
		customfield.RawNormalizedDynamicValueFrom(types.TupleValueMust(
			[]attr.Type{types.StringType, types.Int64Type},
			[]attr.Value{types.StringValue("hello"), types.Int64Value(42)},
		)),
	},

	// Test case for homogeneous JSON array inference - should still create ListValue
	"tfsdk_dynamic_homogeneous_array_inference": {
		`["hello","world"]`,
		types.DynamicNull(),
		types.DynamicValue(types.ListValueMust(
			types.StringType,
			[]attr.Value{types.StringValue("hello"), types.StringValue("world")},
		)),
	},

	"tfsdk_normalized_dynamic_homogeneous_array_inference": {
		`["hello","world"]`,
		customfield.RawNormalizedDynamicValue(basetypes.NewDynamicNull()),
		customfield.RawNormalizedDynamicValueFrom(types.ListValueMust(
			types.StringType,
			[]attr.Value{types.StringValue("hello"), types.StringValue("world")},
		)),
	},

	"tfsdk_struct_populates_unknown_to_null_if_missing": {
		`{"embedded_string":"some_string","data_object":{}}`,
		EmbeddedTfsdkStruct{
			EmbeddedString: types.StringUnknown(),
			EmbeddedInt:    types.Int64Unknown(),
			DataObject:     customfield.UnknownObject[DoubleNestedStruct](ctx),
		},
		EmbeddedTfsdkStruct{
			EmbeddedString: types.StringValue("some_string"),
			EmbeddedInt:    types.Int64Null(),
			DataObject: customfield.NewObjectMust(ctx, &DoubleNestedStruct{
				NestedInt: types.Int64Null(),
			}),
		},
	},

	"tfsdk_struct_overwrites_from_json": {
		`{"embedded_string":"new_value"}`,
		EmbeddedTfsdkStruct{
			EmbeddedString: types.StringValue("existing_value"),
			EmbeddedInt:    types.Int64Value(5),
			DataObject:     customfield.UnknownObject[DoubleNestedStruct](ctx),
		},
		EmbeddedTfsdkStruct{
			EmbeddedString: types.StringValue("new_value"),
			EmbeddedInt:    types.Int64Null(),
			DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
		},
	},

	"tfsdk_date_time_populates_unknown_to_null_if_missing": {
		`{"date":"2006-01-02"}`,
		DateTimeCustom{
			DateCustom:     timetypes.NewRFC3339Unknown(),
			DateTimeCustom: timetypes.NewRFC3339Unknown(),
		},
		DateTimeCustom{
			DateCustom:     time2time(time.Date(2006, time.January, 2, 0, 0, 0, 0, time.UTC)),
			DateTimeCustom: timetypes.NewRFC3339Null(),
		},
	},
}

func TestDecodeFromValue(t *testing.T) {
	spew.Config.ContinueOnMethod = true
	for name, test := range decode_from_value_tests {
		t.Run(name, func(t *testing.T) {
			v := reflect.ValueOf(test.starting)
			starting := reflect.New(v.Type())
			starting.Elem().Set(v)

			expectedErr, errorIsExpected := test.expected.(error)

			err := Unmarshal([]byte(test.buf), starting.Interface())
			if errorIsExpected {
				if err == nil {
					t.Fatalf(`expected error "%s" but did not error`, expectedErr.Error())
				}
				if err.Error() != expectedErr.Error() {
					t.Fatalf(`expected error "%s" but got "%s"`, expectedErr.Error(), err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("deserialization of %v failed with error %v", test.buf, err)
				}
				startingIFace := starting.Elem().Interface()
				if !reflect.DeepEqual(startingIFace, test.expected) {
					t.Fatalf("expected '%s' to deserialize to \n%s\nbut got\n%s", test.buf, spew.Sdump(test.expected), spew.Sdump(startingIFace))
				}
			}
		})
	}
}

var decode_unset_tests = map[string]struct {
	buf string
	val any
}{
	"nested_object_list_is_omitted_null": {
		`{}`,
		ListWithNestedObj{
			A: customfield.NullObjectList[Embedded2](ctx),
		},
	},
	"nested_object_list_is_explicit_null": {
		`{"a": null}`,
		ListWithNestedObj{
			A: customfield.NullObjectList[Embedded2](ctx),
		},
	},
	"nested_object_list_is_empty": {
		`{"a": []}`,
		ListWithNestedObj{
			A: customfield.NewObjectListMust(ctx, []Embedded2{}),
		},
	},
}

func TestDecodeUnsetBehaviour(t *testing.T) {
	spew.Config.SortKeys = true
	for name, test := range merge(decode_unset_tests) {
		t.Run(name, func(t *testing.T) {
			resultValue := reflect.New(reflect.TypeOf(test.val))
			d := &decoderBuilder{
				dateFormat:            time.RFC3339,
				unmarshalComputedOnly: false,
				updateBehavior:        IfUnset,
			}
			if err := d.unmarshal([]byte(test.buf), resultValue.Interface()); err != nil {
				t.Fatalf("deserialization of %v failed with error %v", resultValue, err)
			}
			result := resultValue.Elem().Interface()
			if !reflect.DeepEqual(result, test.val) {
				t.Fatalf("incorrect deserialization for '%s':\nexpected:\n%s\nactual:\n%s\n", test.buf, spew.Sdump(test.val), spew.Sdump(result))
			}
		})
	}
}

type collectionFields struct {
	List    customfield.List[types.String]                  `tfsdk:"list" json:"list,computed_optional"`
	ObjList customfield.NestedObjectList[computedMapStruct] `tfsdk:"obj_list" json:"obj_list,computed_optional"`
	Map     customfield.Map[types.String]                   `tfsdk:"map" json:"map,computed_optional"`
	ObjMap  customfield.NestedObjectMap[computedMapStruct]  `tfsdk:"obj_map" json:"obj_map,computed_optional"`
}

func TestConcurrentDecodesShareNoState(t *testing.T) {
	raw := []byte(`{"list":["server"],"obj_list":[{"computed_map":{"server":1}}],"map":{"k":"server"},"obj_map":{"k":{"computed_map":{"server":1}}}}`)
	plannedObject := computedMapStruct{ComputedMap: map[string]types.Float64{"planned": types.Float64Value(2)}}
	starts := []collectionFields{
		{
			List:    customfield.NullList[types.String](ctx),
			ObjList: customfield.NullObjectList[computedMapStruct](ctx),
			Map:     customfield.NullMap[types.String](ctx),
			ObjMap:  customfield.NullObjectMap[computedMapStruct](ctx),
		},
		{
			List:    customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("planned")}),
			ObjList: customfield.NewObjectListMust(ctx, []computedMapStruct{plannedObject}),
			Map:     customfield.NewMapMust[types.String](ctx, map[string]types.String{"k": types.StringValue("planned")}),
			ObjMap:  customfield.NewObjectMapMust(ctx, map[string]computedMapStruct{"k": plannedObject}),
		},
	}
	decode := func(start collectionFields) (collectionFields, error) {
		err := UnmarshalComputed(raw, &start)
		return start, err
	}
	var wrong atomic.Int64
	var wg sync.WaitGroup

	for _, start := range starts {
		want, err := decode(start)
		if err != nil {
			t.Fatal(err)
		}
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 500 {
					if got, err := decode(start); err != nil || !reflect.DeepEqual(got, want) {
						wrong.Add(1)
					}
				}
			}()
		}
	}
	wg.Wait()

	if n := wrong.Load(); n != 0 {
		t.Fatalf("%d concurrent decodes failed or differed from a lone decode", n)
	}
}

type StructWithComputedFields struct {
	RegStr            types.String                                             `tfsdk:"str" json:"str,optional"`
	DerivedStr        types.String                                             `tfsdk:"str" json:"str,optional"`
	CompStr           types.String                                             `tfsdk:"comp_str" json:"comp_str,computed"`
	CompOptStr        types.String                                             `tfsdk:"opt_str" json:"opt_str,computed_optional"`
	CompTime          timetypes.RFC3339                                        `tfsdk:"time" json:"time,computed"`
	CompOptTime       timetypes.RFC3339                                        `tfsdk:"opt_time" json:"opt_time,computed_optional"`
	Nested            NestedStructWithComputedFields                           `tfsdk:"nested" json:"nested,optional"`
	NestedCust        customfield.NestedObject[NestedStructWithComputedFields] `tfsdk:"nested_obj" json:"nested_obj,optional"`
	CompOptNestedCust customfield.NestedObject[NestedStructWithComputedFields] `tfsdk:"opt_nested_obj" json:"opt_nested_obj,computed_optional"`
	NestedList        *[]*NestedStructWithComputedFields                       `tfsdk:"nested_list" json:"nested_list,optional"`
	MapCust           customfield.Map[customfield.List[types.String]]          `tfsdk:"map_cust" json:"map_cust,optional"`
	MapRegular        *map[string][]*NestedStructWithComputedFields            `tfsdk:"map_regular" json:"map_regular,optional"`
	CompMap           *map[string]*NestedStructWithComputedFields              `tfsdk:"comp_map" json:"comp_map,computed"`
	CompMapList       *map[string][]*NestedStructWithComputedFields            `tfsdk:"comp_map_list" json:"comp_map_list,computed"`
}

type NestedStructWithComputedFields struct {
	RegStr     types.String `tfsdk:"nested_str" json:"nested_str,required"`
	CompStr    types.String `tfsdk:"nested_comp_str" json:"nested_comp_str,computed"`
	CompOptInt types.Int64  `tfsdk:"nested_comp_opt_int" json:"nested_comp_opt_int,computed_optional"`
}

var exampleNestedJson = `{
	"str":"str",
	"comp_str":"comp_str",
	"opt_str":"opt_str",
	"time":"2006-01-02T15:04:05Z",
	"opt_time":"2006-01-02T15:04:05Z",
	"nested":{"nested_str":"nested_str","nested_comp_str":"nested_comp_str","nested_comp_opt_int":42},
	"nested_obj":{"nested_str":"nested_str","nested_comp_str":"nested_comp_str","nested_comp_opt_int":42},
	"opt_nested_obj":{"nested_str":"nested_str","nested_comp_str":"nested_comp_str","nested_comp_opt_int":42},
	"nested_list":[{"nested_str":"nested_str","nested_comp_str":"list_nested_comp_str_1","nested_comp_opt_int":43},{"nested_str":"nested_str","nested_comp_str":"list_nested_comp_str_2","nested_comp_opt_int":44}],
	"map_cust":{"key":["val1","val2"]},
	"map_regular":{"key":[{"nested_str":"nested_str","nested_comp_str":"nested_comp_str","nested_comp_opt_int":42}]},
	"comp_map":{"comp_key":{"nested_comp_str":"nested_comp_str"}},
	"comp_map_list":{"comp_list_key":[{"nested_comp_str":"nested_comp_str"}]}
}`

type nestedMapExample struct {
	SomeStruct customfield.NestedObject[nestedMapStruct] `tfsdk:"some_struct" json:"some_struct,computed_optional"`
}

type nestedMapStruct struct {
	NestedMap map[string]types.Float64 `tfsdk:"nested_map" json:"nested_map,optional"`
}

type computedMapStruct struct {
	ComputedMap map[string]types.Float64 `tfsdk:"computed_map" json:"computed_map,computed_optional"`
}

type primitiveListExample struct {
	StrList customfield.List[types.String] `tfsdk:"str_list" json:"str_list,computed_optional"`
}

type primitiveSetExample struct {
	StrSet customfield.Set[types.String] `tfsdk:"str_set" json:"str_set,computed_optional"`
}

type primitiveMapExample struct {
	StrMap customfield.Map[types.String] `tfsdk:"str_map" json:"str_map,computed_optional"`
}

type nestedObjectExample struct {
	NestedObj customfield.NestedObject[computedMapStruct] `tfsdk:"nested_obj" json:"nested_obj,computed_optional"`
}

type nestedObjectListExample struct {
	ObjList customfield.NestedObjectList[computedMapStruct] `tfsdk:"obj_list" json:"obj_list,computed_optional"`
}

type nestedObjectSetExample struct {
	ObjSet customfield.NestedObjectSet[computedMapStruct] `tfsdk:"obj_set" json:"obj_set,computed_optional"`
}

type listOfListsExample struct {
	ListOfLists customfield.List[customfield.List[types.String]] `tfsdk:"list_of_lists" json:"list_of_lists,computed_optional"`
}

type setOfSetsExample struct {
	SetOfSets customfield.Set[customfield.Set[types.Int64]] `tfsdk:"set_of_sets" json:"set_of_sets,computed_optional"`
}

type mapWithListExample struct {
	MapWithList customfield.Map[customfield.List[types.String]] `tfsdk:"map_with_list" json:"map_with_list,computed_optional"`
}

type tupleExample struct {
	TupleVal types.Tuple `tfsdk:"tuple_val" json:"tuple_val,computed_optional"`
}

// Test types for computed_optional collections bug reproduction
type ComputedOptionalCollectionsExample struct {
	Name        types.String                              `tfsdk:"name" json:"name,required"`
	Tags        customfield.List[types.String]            `tfsdk:"tags" json:"tags,computed_optional"`
	Metadata    customfield.Map[types.String]             `tfsdk:"metadata" json:"metadata,computed_optional"`
	Ports       customfield.Set[types.Int64]              `tfsdk:"ports" json:"ports,computed_optional"`
	Coordinates types.Tuple                               `tfsdk:"coordinates" json:"coordinates,computed_optional"`
	Rules       customfield.NestedObjectList[RuleExample] `tfsdk:"rules" json:"rules,computed_optional"`
	Status      types.String                              `tfsdk:"status" json:"status,computed_optional"`
}

type RuleExample struct {
	Priority types.Int64  `tfsdk:"priority" json:"priority,required"`
	Action   types.String `tfsdk:"action" json:"action,computed"`
}

var decode_computed_only_tests = map[string]struct {
	buf      string
	starting any
	expected any
}{
	"primitive_list_unchanged": {
		`{}`,
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("a"), types.StringValue("b"), types.StringValue("c")}),
		},
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("a"), types.StringValue("b"), types.StringValue("c")}),
		},
	},
	"computed_optional_list_from_null": {
		`{"str_list":["hello","world","test"]}`,
		primitiveListExample{
			StrList: customfield.NullList[types.String](ctx),
		},
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("hello"), types.StringValue("world"), types.StringValue("test")}),
		},
	},
	"computed_optional_set_from_null": {
		`{"str_set":["apple","banana","cherry"]}`,
		primitiveSetExample{
			StrSet: customfield.NullSet[types.String](ctx),
		},
		primitiveSetExample{
			StrSet: customfield.NewSetMust[types.String](ctx, []attr.Value{types.StringValue("apple"), types.StringValue("banana"), types.StringValue("cherry")}),
		},
	},
	"computed_optional_nested_object_from_null": {
		`{"nested_obj":{"computed_map":{"key1":1.5,"key2":2.5}}}`,
		nestedObjectExample{
			NestedObj: customfield.NullObject[computedMapStruct](ctx),
		},
		nestedObjectExample{
			NestedObj: customfield.NewObjectMust(ctx, &computedMapStruct{
				ComputedMap: map[string]types.Float64{"key1": type_helpers.NewFloat64ValueFromStringUnsafe("1.5"), "key2": type_helpers.NewFloat64ValueFromStringUnsafe("2.5")},
			}),
		},
	},
	"computed_optional_nested_object_list_from_null": {
		`{"obj_list":[{"computed_map":{"a":1.0}},{"computed_map":{"b":2.0}}]}`,
		nestedObjectListExample{
			ObjList: customfield.NullObjectList[computedMapStruct](ctx),
		},
		nestedObjectListExample{
			ObjList: customfield.NewObjectListMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"a": type_helpers.NewFloat64ValueFromStringUnsafe("1.0")}},
				{ComputedMap: map[string]types.Float64{"b": type_helpers.NewFloat64ValueFromStringUnsafe("2.0")}},
			}),
		},
	},
	"computed_optional_nested_object_set_from_null": {
		`{"obj_set":[{"computed_map":{"x":10.0}},{"computed_map":{"y":20.0}}]}`,
		nestedObjectSetExample{
			ObjSet: customfield.NullObjectSet[computedMapStruct](ctx),
		},
		nestedObjectSetExample{
			ObjSet: customfield.NewObjectSetMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"x": type_helpers.NewFloat64ValueFromStringUnsafe("10.0")}},
				{ComputedMap: map[string]types.Float64{"y": type_helpers.NewFloat64ValueFromStringUnsafe("20.0")}},
			}),
		},
	},
	"computed_optional_tuple_from_null": {
		`{"tuple_val":[42,"hello",true]}`,
		tupleExample{
			TupleVal: types.TupleNull([]attr.Type{types.Int64Type, types.StringType, types.BoolType}),
		},
		tupleExample{
			TupleVal: types.TupleValueMust(
				[]attr.Type{types.Int64Type, types.StringType, types.BoolType},
				[]attr.Value{types.Int64Value(42), types.StringValue("hello"), types.BoolValue(true)},
			),
		},
	},
	"computed_optional_list_preserves_existing": {
		`{"str_list":["new1","new2"]}`,
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("existing1"), types.StringValue("existing2")}),
		},
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("existing1"), types.StringValue("existing2")}),
		},
	},
	"computed_optional_set_preserves_existing": {
		`{"str_set":["new1","new2"]}`,
		primitiveSetExample{
			StrSet: customfield.NewSetMust[types.String](ctx, []attr.Value{types.StringValue("existing1"), types.StringValue("existing2")}),
		},
		primitiveSetExample{
			StrSet: customfield.NewSetMust[types.String](ctx, []attr.Value{types.StringValue("existing1"), types.StringValue("existing2")}),
		},
	},
	"computed_optional_nested_object_preserves_existing": {
		`{"nested_obj":{"computed_map":{"new":999.0}}}`,
		nestedObjectExample{
			NestedObj: customfield.NewObjectMust(ctx, &computedMapStruct{
				ComputedMap: map[string]types.Float64{"existing": type_helpers.NewFloat64ValueFromStringUnsafe("123.0")},
			}),
		},
		nestedObjectExample{
			NestedObj: customfield.NewObjectMust(ctx, &computedMapStruct{
				ComputedMap: map[string]types.Float64{"existing": type_helpers.NewFloat64ValueFromStringUnsafe("123.0")},
			}),
		},
	},
	"computed_optional_nested_object_list_preserves_existing": {
		`{"obj_list":[{"computed_map":{"new":999.0}}]}`,
		nestedObjectListExample{
			ObjList: customfield.NewObjectListMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"existing": type_helpers.NewFloat64ValueFromStringUnsafe("456.0")}},
			}),
		},
		nestedObjectListExample{
			ObjList: customfield.NewObjectListMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"existing": type_helpers.NewFloat64ValueFromStringUnsafe("456.0")}},
			}),
		},
	},
	"computed_optional_nested_object_set_preserves_existing": {
		`{"obj_set":[{"computed_map":{"new":999.0}}]}`,
		nestedObjectSetExample{
			ObjSet: customfield.NewObjectSetMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"existing": type_helpers.NewFloat64ValueFromStringUnsafe("789.0")}},
			}),
		},
		nestedObjectSetExample{
			ObjSet: customfield.NewObjectSetMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"existing": type_helpers.NewFloat64ValueFromStringUnsafe("789.0")}},
			}),
		},
	},
	"computed_optional_tuple_preserves_existing": {
		`{"tuple_val":[999,"new",false]}`,
		tupleExample{
			TupleVal: types.TupleValueMust(
				[]attr.Type{types.Int64Type, types.StringType, types.BoolType},
				[]attr.Value{types.Int64Value(123), types.StringValue("existing"), types.BoolValue(true)},
			),
		},
		tupleExample{
			TupleVal: types.TupleValueMust(
				[]attr.Type{types.Int64Type, types.StringType, types.BoolType},
				[]attr.Value{types.Int64Value(123), types.StringValue("existing"), types.BoolValue(true)},
			),
		},
	},
	// Tests for collections starting from unknown state
	"computed_optional_list_from_unknown": {
		`{"str_list":["alpha","beta","gamma"]}`,
		primitiveListExample{
			StrList: customfield.UnknownList[types.String](ctx),
		},
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("alpha"), types.StringValue("beta"), types.StringValue("gamma")}),
		},
	},
	"computed_optional_set_from_unknown": {
		`{"str_set":["one","two","three"]}`,
		primitiveSetExample{
			StrSet: customfield.UnknownSet[types.String](ctx),
		},
		primitiveSetExample{
			StrSet: customfield.NewSetMust[types.String](ctx, []attr.Value{types.StringValue("one"), types.StringValue("two"), types.StringValue("three")}),
		},
	},
	"computed_optional_map_from_unknown": {
		`{"str_map":{"key1":"value1","key2":"value2","key3":"value3"}}`,
		primitiveMapExample{
			StrMap: customfield.UnknownMap[types.String](ctx),
		},
		primitiveMapExample{
			StrMap: customfield.NewMapMust[types.String](ctx, map[string]types.String{
				"key1": types.StringValue("value1"),
				"key2": types.StringValue("value2"),
				"key3": types.StringValue("value3"),
			}),
		},
	},
	"computed_optional_nested_object_from_unknown": {
		`{"nested_obj":{"computed_map":{"unknown1":3.5,"unknown2":4.5}}}`,
		nestedObjectExample{
			NestedObj: customfield.UnknownObject[computedMapStruct](ctx),
		},
		nestedObjectExample{
			NestedObj: customfield.NewObjectMust(ctx, &computedMapStruct{
				ComputedMap: map[string]types.Float64{"unknown1": type_helpers.NewFloat64ValueFromStringUnsafe("3.5"), "unknown2": type_helpers.NewFloat64ValueFromStringUnsafe("4.5")},
			}),
		},
	},
	"computed_optional_nested_object_list_from_unknown": {
		`{"obj_list":[{"computed_map":{"u1":5.0}},{"computed_map":{"u2":6.0}}]}`,
		nestedObjectListExample{
			ObjList: customfield.UnknownObjectList[computedMapStruct](ctx),
		},
		nestedObjectListExample{
			ObjList: customfield.NewObjectListMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"u1": type_helpers.NewFloat64ValueFromStringUnsafe("5.0")}},
				{ComputedMap: map[string]types.Float64{"u2": type_helpers.NewFloat64ValueFromStringUnsafe("6.0")}},
			}),
		},
	},
	"computed_optional_nested_object_set_from_unknown": {
		`{"obj_set":[{"computed_map":{"ux":30.0}},{"computed_map":{"uy":40.0}}]}`,
		nestedObjectSetExample{
			ObjSet: customfield.UnknownObjectSet[computedMapStruct](ctx),
		},
		nestedObjectSetExample{
			ObjSet: customfield.NewObjectSetMust(ctx, []computedMapStruct{
				{ComputedMap: map[string]types.Float64{"ux": type_helpers.NewFloat64ValueFromStringUnsafe("30.0")}},
				{ComputedMap: map[string]types.Float64{"uy": type_helpers.NewFloat64ValueFromStringUnsafe("40.0")}},
			}),
		},
	},
	"computed_optional_tuple_from_unknown": {
		`{"tuple_val":[99,"unknown",false]}`,
		tupleExample{
			TupleVal: types.TupleUnknown([]attr.Type{types.Int64Type, types.StringType, types.BoolType}),
		},
		tupleExample{
			TupleVal: types.TupleValueMust(
				[]attr.Type{types.Int64Type, types.StringType, types.BoolType},
				[]attr.Value{types.Int64Value(99), types.StringValue("unknown"), types.BoolValue(false)},
			),
		},
	},
	// Nested collections from unknown
	"computed_optional_list_of_lists_from_unknown": {
		`{"list_of_lists":[["a","b"],["c","d","e"],["f"]]}`,
		listOfListsExample{
			ListOfLists: customfield.UnknownList[customfield.List[types.String]](ctx),
		},
		listOfListsExample{
			ListOfLists: customfield.NewListMust[customfield.List[types.String]](ctx, []attr.Value{
				customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("a"), types.StringValue("b")}),
				customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("c"), types.StringValue("d"), types.StringValue("e")}),
				customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("f")}),
			}),
		},
	},
	"computed_optional_set_of_sets_from_unknown": {
		`{"set_of_sets":[[1,2],[3,4,5],[6]]}`,
		setOfSetsExample{
			SetOfSets: customfield.UnknownSet[customfield.Set[types.Int64]](ctx),
		},
		setOfSetsExample{
			SetOfSets: customfield.NewSetMust[customfield.Set[types.Int64]](ctx, []attr.Value{
				customfield.NewSetMust[types.Int64](ctx, []attr.Value{types.Int64Value(1), types.Int64Value(2)}),
				customfield.NewSetMust[types.Int64](ctx, []attr.Value{types.Int64Value(3), types.Int64Value(4), types.Int64Value(5)}),
				customfield.NewSetMust[types.Int64](ctx, []attr.Value{types.Int64Value(6)}),
			}),
		},
	},
	"computed_optional_map_with_list_from_unknown": {
		`{"map_with_list":{"key1":["val1","val2"],"key2":["val3","val4","val5"],"key3":["val6"]}}`,
		mapWithListExample{
			MapWithList: customfield.UnknownMap[customfield.List[types.String]](ctx),
		},
		mapWithListExample{
			MapWithList: customfield.NewMapMust[customfield.List[types.String]](ctx, map[string]customfield.List[types.String]{
				"key1": customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("val1"), types.StringValue("val2")}),
				"key2": customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("val3"), types.StringValue("val4"), types.StringValue("val5")}),
				"key3": customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("val6")}),
			}),
		},
	},
	// Complex test: all collections starting from unknown
	"computed_optional_all_collections_from_unknown": {
		`{"name":"test-unknown","tags":["tag-u1","tag-u2","tag-u3"],"metadata":{"env":"prod","tier":"premium"},"ports":[3000,3001,3002],"coordinates":[51.5074,-0.1278],"rules":[{"priority":10,"action":"deny"},{"priority":20,"action":"allow"}],"status":"pending"}`,
		ComputedOptionalCollectionsExample{
			Name:        types.StringValue("test-unknown"),
			Tags:        customfield.UnknownList[types.String](ctx),
			Metadata:    customfield.UnknownMap[types.String](ctx),
			Ports:       customfield.UnknownSet[types.Int64](ctx),
			Coordinates: types.TupleUnknown([]attr.Type{types.Float64Type, types.Float64Type}),
			Rules:       customfield.UnknownObjectList[RuleExample](ctx),
			Status:      types.StringUnknown(),
		},
		ComputedOptionalCollectionsExample{
			Name: types.StringValue("test-unknown"),
			// BUG: These should be populated from the API response when starting from unknown
			Tags:        customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("tag-u1"), types.StringValue("tag-u2"), types.StringValue("tag-u3")}),
			Metadata:    customfield.NewMapMust[types.String](ctx, map[string]types.String{"env": types.StringValue("prod"), "tier": types.StringValue("premium")}),
			Ports:       customfield.NewSetMust[types.Int64](ctx, []attr.Value{types.Int64Value(3000), types.Int64Value(3001), types.Int64Value(3002)}),
			Coordinates: types.TupleValueMust([]attr.Type{types.Float64Type, types.Float64Type}, []attr.Value{type_helpers.NewFloat64ValueFromStringUnsafe("51.5074"), type_helpers.NewFloat64ValueFromStringUnsafe("-0.1278")}),
			Rules: customfield.NewObjectListMust(ctx, []RuleExample{
				{
					Priority: types.Int64Value(10),
					Action:   types.StringValue("deny"),
				},
				{
					Priority: types.Int64Value(20),
					Action:   types.StringValue("allow"),
				},
			}),
			Status: types.StringValue("pending"), // Primitive computed_optional works correctly from unknown
		},
	},
	// Mixed test: some fields unknown, some configured, some null
	"computed_optional_mixed_unknown_configured_null": {
		`{"name":"test-mixed","tags":["api-tag1","api-tag2"],"metadata":{"source":"api"},"ports":[9000,9001],"coordinates":[35.6762,139.6503],"rules":[{"priority":5,"action":"log"}],"status":"processing"}`,
		ComputedOptionalCollectionsExample{
			Name:        types.StringValue("test-mixed"),
			Tags:        customfield.UnknownList[types.String](ctx),                                                                                                              // Unknown - should be populated
			Metadata:    customfield.NewMapMust[types.String](ctx, map[string]types.String{"user": types.StringValue("admin")}),                                                  // User configured - should be preserved
			Ports:       customfield.UnknownSet[types.Int64](ctx),                                                                                                                // Unknown - should be populated
			Coordinates: types.TupleValueMust([]attr.Type{types.Float64Type, types.Float64Type}, []attr.Value{type_helpers.NewFloat64Value(0), type_helpers.NewFloat64Value(0)}), // User configured - should be preserved
			Rules:       customfield.NullObjectList[RuleExample](ctx),                                                                                                            // Null - should be populated
			Status:      types.StringUnknown(),                                                                                                                                   // Unknown - should be populated
		},
		ComputedOptionalCollectionsExample{
			Name:        types.StringValue("test-mixed"),
			Tags:        customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("api-tag1"), types.StringValue("api-tag2")}),                                  // Should populate from API
			Metadata:    customfield.NewMapMust[types.String](ctx, map[string]types.String{"user": types.StringValue("admin")}),                                                  // Should preserve user value
			Ports:       customfield.NewSetMust[types.Int64](ctx, []attr.Value{types.Int64Value(9000), types.Int64Value(9001)}),                                                  // Should populate from API
			Coordinates: types.TupleValueMust([]attr.Type{types.Float64Type, types.Float64Type}, []attr.Value{type_helpers.NewFloat64Value(0), type_helpers.NewFloat64Value(0)}), // Should preserve user value
			Rules: customfield.NewObjectListMust(ctx, []RuleExample{ // Should populate from API
				{
					Priority: types.Int64Value(5),
					Action:   types.StringValue("log"),
				},
			}),
			Status: types.StringValue("processing"), // Should populate from API
		},
	},
	// Bug reproduction: computed_optional collection fields should be populated from API when null
	"computed_optional_collections_bug_list": {
		`{"name":"test-instance","tags":["auto-tag1","auto-tag2"],"metadata":{"created_by":"system","version":"1.0"},"ports":[8080,8443],"coordinates":[40.7128,-74.006],"rules":[{"priority":1,"action":"allow"}],"status":"active"}`,
		ComputedOptionalCollectionsExample{
			Name:        types.StringValue("test-instance"),
			Tags:        customfield.NullList[types.String](ctx),
			Metadata:    customfield.NullMap[types.String](ctx),
			Ports:       customfield.NullSet[types.Int64](ctx),
			Coordinates: types.TupleNull([]attr.Type{types.Float64Type, types.Float64Type}),
			Rules:       customfield.NullObjectList[RuleExample](ctx),
			Status:      types.StringNull(),
		},
		ComputedOptionalCollectionsExample{
			Name: types.StringValue("test-instance"),
			// BUG: These should be populated from the API response
			Tags:        customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("auto-tag1"), types.StringValue("auto-tag2")}),
			Metadata:    customfield.NewMapMust[types.String](ctx, map[string]types.String{"created_by": types.StringValue("system"), "version": types.StringValue("1.0")}),
			Ports:       customfield.NewSetMust[types.Int64](ctx, []attr.Value{types.Int64Value(8080), types.Int64Value(8443)}),
			Coordinates: types.TupleValueMust([]attr.Type{types.Float64Type, types.Float64Type}, []attr.Value{type_helpers.NewFloat64ValueFromStringUnsafe("40.7128"), type_helpers.NewFloat64ValueFromStringUnsafe("-74.006")}),
			Rules: customfield.NewObjectListMust(ctx, []RuleExample{
				{
					Priority: types.Int64Value(1),
					Action:   types.StringValue("allow"),
				},
			}),
			Status: types.StringValue("active"), // Primitive computed_optional works correctly
		},
	},
	// Test with some fields configured by user, others should be computed
	"computed_optional_collections_mixed": {
		`{"name":"test-instance","tags":["user-tag"],"metadata":{"created_by":"system","version":"1.0"},"ports":[8080,8443],"coordinates":[40.7128,-74.006],"rules":[{"priority":1,"action":"allow"}],"status":"active"}`,
		ComputedOptionalCollectionsExample{
			Name:        types.StringValue("test-instance"),
			Tags:        customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("user-tag")}), // User configured
			Metadata:    customfield.NullMap[types.String](ctx),
			Ports:       customfield.NullSet[types.Int64](ctx),
			Coordinates: types.TupleNull([]attr.Type{types.Float64Type, types.Float64Type}),
			Rules:       customfield.NullObjectList[RuleExample](ctx),
			Status:      types.StringNull(),
		},
		ComputedOptionalCollectionsExample{
			Name: types.StringValue("test-instance"),
			Tags: customfield.NewListMust[types.String](ctx, []attr.Value{types.StringValue("user-tag")}), // Should preserve user value
			// BUG: These unconfigured fields should be populated from API
			Metadata:    customfield.NewMapMust[types.String](ctx, map[string]types.String{"created_by": types.StringValue("system"), "version": types.StringValue("1.0")}),
			Ports:       customfield.NewSetMust[types.Int64](ctx, []attr.Value{types.Int64Value(8080), types.Int64Value(8443)}),
			Coordinates: types.TupleValueMust([]attr.Type{types.Float64Type, types.Float64Type}, []attr.Value{type_helpers.NewFloat64ValueFromStringUnsafe("40.7128"), type_helpers.NewFloat64ValueFromStringUnsafe("-74.006")}),
			Rules: customfield.NewObjectListMust(ctx, []RuleExample{
				{
					Priority: types.Int64Value(1),
					Action:   types.StringValue("allow"),
				},
			}),
			Status: types.StringValue("active"),
		},
	},
	// Tests for empty collections (not null) - should NOT be overwritten by JSON
	"computed_optional_empty_list_preserved": {
		`{"str_list":["from","api","response"]}`,
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{}), // Empty list
		},
		primitiveListExample{
			StrList: customfield.NewListMust[types.String](ctx, []attr.Value{}), // Should remain empty, not overwritten
		},
	},
	"computed_optional_empty_set_preserved": {
		`{"str_set":["api","values","here"]}`,
		primitiveSetExample{
			StrSet: customfield.NewSetMust[types.String](ctx, []attr.Value{}), // Empty set
		},
		primitiveSetExample{
			StrSet: customfield.NewSetMust[types.String](ctx, []attr.Value{}), // Should remain empty, not overwritten
		},
	},
	"computed_optional_empty_map_preserved": {
		`{"str_map":{"api_key":"api_value","another":"value"}}`,
		primitiveMapExample{
			StrMap: customfield.NewMapMust[types.String](ctx, map[string]types.String{}), // Empty map
		},
		primitiveMapExample{
			StrMap: customfield.NewMapMust[types.String](ctx, map[string]types.String{}), // Should remain empty, not overwritten
		},
	},
	"computed_optional_empty_nested_object_list_preserved": {
		`{"obj_list":[{"computed_map":{"from_api":1.0}},{"computed_map":{"also_api":2.0}}]}`,
		nestedObjectListExample{
			ObjList: customfield.NewObjectListMust(ctx, []computedMapStruct{}), // Empty object list
		},
		nestedObjectListExample{
			ObjList: customfield.NewObjectListMust(ctx, []computedMapStruct{}), // Should remain empty, not overwritten
		},
	},
	"computed_optional_empty_nested_object_set_preserved": {
		`{"obj_set":[{"computed_map":{"api_x":10.0}},{"computed_map":{"api_y":20.0}}]}`,
		nestedObjectSetExample{
			ObjSet: customfield.NewObjectSetMust(ctx, []computedMapStruct{}), // Empty object set
		},
		nestedObjectSetExample{
			ObjSet: customfield.NewObjectSetMust(ctx, []computedMapStruct{}), // Should remain empty, not overwritten
		},
	},
	"computed_optional_empty_nested_list_of_lists_preserved": {
		`{"list_of_lists":[["api1","api2"],["api3","api4","api5"],["api6"]]}`,
		listOfListsExample{
			ListOfLists: customfield.NewListMust[customfield.List[types.String]](ctx, []attr.Value{}), // Empty list of lists
		},
		listOfListsExample{
			ListOfLists: customfield.NewListMust[customfield.List[types.String]](ctx, []attr.Value{}), // Should remain empty, not overwritten
		},
	},
	"computed_optional_empty_nested_set_of_sets_preserved": {
		`{"set_of_sets":[[10,20],[30,40,50],[60]]}`,
		setOfSetsExample{
			SetOfSets: customfield.NewSetMust[customfield.Set[types.Int64]](ctx, []attr.Value{}), // Empty set of sets
		},
		setOfSetsExample{
			SetOfSets: customfield.NewSetMust[customfield.Set[types.Int64]](ctx, []attr.Value{}), // Should remain empty, not overwritten
		},
	},
	"computed_optional_empty_map_with_list_preserved": {
		`{"map_with_list":{"api_key1":["api_val1","api_val2"],"api_key2":["api_val3","api_val4","api_val5"]}}`,
		mapWithListExample{
			MapWithList: customfield.NewMapMust[customfield.List[types.String]](ctx, map[string]customfield.List[types.String]{}), // Empty map with lists
		},
		mapWithListExample{
			MapWithList: customfield.NewMapMust[customfield.List[types.String]](ctx, map[string]customfield.List[types.String]{}), // Should remain empty, not overwritten
		},
	},
	// Test with all collections empty (not null) - comprehensive test
	"computed_optional_all_empty_collections_preserved": {
		`{"name":"test-empty","tags":["api-tag1","api-tag2","api-tag3"],"metadata":{"api":"data","more":"stuff"},"ports":[4000,4001,4002],"coordinates":[12.34,56.78],"rules":[{"priority":100,"action":"block"},{"priority":200,"action":"permit"}],"status":"running"}`,
		ComputedOptionalCollectionsExample{
			Name:        types.StringValue("test-empty"),
			Tags:        customfield.NewListMust[types.String](ctx, []attr.Value{}),                                                                                              // Empty list
			Metadata:    customfield.NewMapMust[types.String](ctx, map[string]types.String{}),                                                                                    // Empty map
			Ports:       customfield.NewSetMust[types.Int64](ctx, []attr.Value{}),                                                                                                // Empty set
			Coordinates: types.TupleValueMust([]attr.Type{types.Float64Type, types.Float64Type}, []attr.Value{type_helpers.NewFloat64Value(0), type_helpers.NewFloat64Value(0)}), // User configured tuple
			Rules:       customfield.NewObjectListMust(ctx, []RuleExample{}),                                                                                                     // Empty object list
			Status:      types.StringValue("configured"),                                                                                                                         // User configured
		},
		ComputedOptionalCollectionsExample{
			Name:        types.StringValue("test-empty"),
			Tags:        customfield.NewListMust[types.String](ctx, []attr.Value{}),                                                                                              // Should remain empty
			Metadata:    customfield.NewMapMust[types.String](ctx, map[string]types.String{}),                                                                                    // Should remain empty
			Ports:       customfield.NewSetMust[types.Int64](ctx, []attr.Value{}),                                                                                                // Should remain empty
			Coordinates: types.TupleValueMust([]attr.Type{types.Float64Type, types.Float64Type}, []attr.Value{type_helpers.NewFloat64Value(0), type_helpers.NewFloat64Value(0)}), // Should remain as configured
			Rules:       customfield.NewObjectListMust(ctx, []RuleExample{}),                                                                                                     // Should remain empty
			Status:      types.StringValue("configured"),                                                                                                                         // Should remain as configured
		},
	},
	"nested_map_unchanged": {
		`{"some_struct": {"nested_map":{"example_key":3.14}}}`,
		nestedMapExample{
			SomeStruct: customfield.NewObjectMust(ctx, &nestedMapStruct{
				NestedMap: map[string]types.Float64{"example_key": type_helpers.NewFloat64ValueFromStringUnsafe("3.14")},
			}),
		},
		nestedMapExample{
			SomeStruct: customfield.NewObjectMust(ctx, &nestedMapStruct{
				NestedMap: map[string]types.Float64{"example_key": type_helpers.NewFloat64ValueFromStringUnsafe("3.14")},
			}),
		},
	},
	"nested_optional_map_avoids_updates": {
		`{"some_struct": {"nested_map":{"example_key":0.123,"new_key":456.7}}}`,
		nestedMapExample{
			SomeStruct: customfield.NewObjectMust(ctx, &nestedMapStruct{
				NestedMap: map[string]types.Float64{"example_key": type_helpers.NewFloat64ValueFromStringUnsafe("3.14")},
			}),
		},
		nestedMapExample{
			SomeStruct: customfield.NewObjectMust(ctx, &nestedMapStruct{
				NestedMap: map[string]types.Float64{"example_key": type_helpers.NewFloat64ValueFromStringUnsafe("3.14")},
			}),
		},
	},
	"only_updates_computed_props": {
		exampleNestedJson,
		StructWithComputedFields{
			RegStr:      types.StringNull(),
			DerivedStr:  types.StringNull(),
			CompStr:     types.StringNull(),
			CompOptStr:  types.StringNull(),
			CompTime:    timetypes.NewRFC3339Null(),
			CompOptTime: timetypes.NewRFC3339Null(),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringNull(),
				CompStr:    types.StringNull(),
				CompOptInt: types.Int64Null(),
			},
			NestedCust:        customfield.NullObject[NestedStructWithComputedFields](ctx),
			CompOptNestedCust: customfield.NullObject[NestedStructWithComputedFields](ctx),
			MapRegular: P(map[string][]*NestedStructWithComputedFields{"key": {
				&NestedStructWithComputedFields{
					RegStr:     types.StringNull(),
					CompStr:    types.StringNull(),
					CompOptInt: types.Int64Null(),
				},
			}}),
		},
		StructWithComputedFields{
			RegStr:      types.StringNull(),
			DerivedStr:  types.StringNull(),
			CompStr:     types.StringValue("comp_str"),
			CompOptStr:  types.StringValue("opt_str"),
			CompTime:    timetypes.NewRFC3339TimeValue(time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)),
			CompOptTime: timetypes.NewRFC3339TimeValue(time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringNull(),
				CompStr:    types.StringValue("nested_comp_str"),
				CompOptInt: types.Int64Value(42),
			},
			NestedCust: customfield.NullObject[NestedStructWithComputedFields](ctx),
			CompOptNestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringNull(),
				CompStr:    types.StringValue("nested_comp_str"),
				CompOptInt: types.Int64Value(42),
			}),
			MapRegular: P(map[string][]*NestedStructWithComputedFields{"key": {
				&NestedStructWithComputedFields{
					RegStr:     types.StringNull(),
					CompStr:    types.StringValue("nested_comp_str"),
					CompOptInt: types.Int64Value(42),
				},
			}}),
			CompMap: P(map[string]*NestedStructWithComputedFields{"comp_key": {
				CompStr: types.StringValue("nested_comp_str"),
			}}),
			CompMapList: P(map[string][]*NestedStructWithComputedFields{"comp_list_key": {
				&NestedStructWithComputedFields{
					CompStr: types.StringValue("nested_comp_str"),
				},
			}}),
		},
	},
	"only_updates_computed_props_from_unknown": {
		exampleNestedJson,
		StructWithComputedFields{
			RegStr:      types.StringUnknown(),
			DerivedStr:  types.StringUnknown(),
			CompStr:     types.StringUnknown(),
			CompOptStr:  types.StringUnknown(),
			CompTime:    timetypes.NewRFC3339Unknown(),
			CompOptTime: timetypes.NewRFC3339Unknown(),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringUnknown(),
				CompStr:    types.StringUnknown(),
				CompOptInt: types.Int64Unknown(),
			},
			// when the value is nested and optional/required, we don't currently convert from unknown to null
			// this is because optional/required properties cannot be unknown
			NestedCust:        customfield.NullObject[NestedStructWithComputedFields](ctx),
			CompOptNestedCust: customfield.UnknownObject[NestedStructWithComputedFields](ctx),
		},
		StructWithComputedFields{
			RegStr:      types.StringUnknown(),
			DerivedStr:  types.StringUnknown(),
			CompStr:     types.StringValue("comp_str"),
			CompOptStr:  types.StringValue("opt_str"),
			CompTime:    timetypes.NewRFC3339TimeValue(time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)),
			CompOptTime: timetypes.NewRFC3339TimeValue(time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringUnknown(),
				CompStr:    types.StringValue("nested_comp_str"),
				CompOptInt: types.Int64Value(42),
			},
			NestedCust: customfield.NullObject[NestedStructWithComputedFields](ctx),
			CompOptNestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringNull(),
				CompStr:    types.StringValue("nested_comp_str"),
				CompOptInt: types.Int64Value(42),
			}),
			CompMap: P(map[string]*NestedStructWithComputedFields{"comp_key": {
				CompStr: types.StringValue("nested_comp_str"),
			}}),
			CompMapList: P(map[string][]*NestedStructWithComputedFields{"comp_list_key": {
				&NestedStructWithComputedFields{
					CompStr: types.StringValue("nested_comp_str"),
				},
			}}),
		},
	},

	"doesnt_update_computed_optional_if_set": {
		exampleNestedJson,
		StructWithComputedFields{
			RegStr:      types.StringValue("existing_str"),
			DerivedStr:  types.StringValue("existing_str"),
			CompStr:     types.StringValue("existing_comp_str"),
			CompOptStr:  types.StringValue("existing_opt_str"),
			CompTime:    timetypes.NewRFC3339TimeValue(time.Date(1970, time.January, 2, 15, 4, 5, 0, time.UTC)),
			CompOptTime: timetypes.NewRFC3339TimeValue(time.Date(1970, time.January, 2, 15, 4, 5, 0, time.UTC)),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringValue("existing_nested_comp_str"),
				CompOptInt: types.Int64Value(10),
			},
			NestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringValue("existing_nested_comp_str"),
				CompOptInt: types.Int64Value(10),
			}),
			CompOptNestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringValue("existing_nested_comp_str"),
				CompOptInt: types.Int64Value(10),
			}),
			NestedList: &[]*NestedStructWithComputedFields{{
				RegStr:     types.StringValue("existing_list_nested_str_1"),
				CompStr:    types.StringValue("existing_list_nested_comp_str_1"),
				CompOptInt: types.Int64Value(11),
			}, {
				RegStr:     types.StringValue("existing_list_nested_str_2"),
				CompStr:    types.StringValue("existing_list_nested_comp_str_2"),
				CompOptInt: types.Int64Value(12),
			}},
		},
		StructWithComputedFields{
			RegStr:      types.StringValue("existing_str"),
			DerivedStr:  types.StringValue("existing_str"),
			CompStr:     types.StringValue("comp_str"),
			CompOptStr:  types.StringValue("existing_opt_str"),
			CompTime:    timetypes.NewRFC3339TimeValue(time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)),
			CompOptTime: timetypes.NewRFC3339TimeValue(time.Date(1970, time.January, 2, 15, 4, 5, 0, time.UTC)),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringValue("nested_comp_str"),
				CompOptInt: types.Int64Value(10),
			},
			NestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringValue("nested_comp_str"),
				CompOptInt: types.Int64Value(10),
			}),
			CompOptNestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringValue("nested_comp_str"),
				CompOptInt: types.Int64Value(10),
			}),
			NestedList: &[]*NestedStructWithComputedFields{{
				RegStr:     types.StringValue("existing_list_nested_str_1"),
				CompStr:    types.StringValue("list_nested_comp_str_1"),
				CompOptInt: types.Int64Value(11),
			}, {
				RegStr:     types.StringValue("existing_list_nested_str_2"),
				CompStr:    types.StringValue("list_nested_comp_str_2"),
				CompOptInt: types.Int64Value(12),
			}},
			CompMap: P(map[string]*NestedStructWithComputedFields{"comp_key": {
				CompStr: types.StringValue("nested_comp_str"),
			}}),
			CompMapList: P(map[string][]*NestedStructWithComputedFields{"comp_list_key": {
				&NestedStructWithComputedFields{
					CompStr: types.StringValue("nested_comp_str"),
				},
			}}),
		},
	},

	"updates_computed_if_JSON_properties_are_missing": {
		`{}`,
		StructWithComputedFields{
			RegStr:      types.StringValue("existing_str"),
			DerivedStr:  types.StringValue("existing_str"),
			CompStr:     types.StringValue("existing_comp_str"),
			CompOptStr:  types.StringValue("existing_opt_str"),
			CompTime:    timetypes.NewRFC3339TimeValue(time.Date(1970, time.January, 2, 15, 4, 5, 0, time.UTC)),
			CompOptTime: timetypes.NewRFC3339TimeValue(time.Date(1970, time.January, 2, 15, 4, 5, 0, time.UTC)),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringUnknown(),
				CompOptInt: types.Int64Value(10),
			},
			NestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringUnknown(),
				CompOptInt: types.Int64Value(10),
			}),
			CompOptNestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringUnknown(),
				CompOptInt: types.Int64Value(10),
			}),
			NestedList: &[]*NestedStructWithComputedFields{{
				RegStr:     types.StringValue("existing_list_nested_str_1"),
				CompStr:    types.StringUnknown(),
				CompOptInt: types.Int64Unknown(),
			}, {
				RegStr:     types.StringValue("existing_list_nested_str_2"),
				CompStr:    types.StringValue("existing_list_nested_comp_str_2"),
				CompOptInt: types.Int64Value(12),
			}},
			MapCust: customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
				"key": customfield.NewListMust[types.String](ctx, []attr.Value{types.StringUnknown(), types.StringValue("val2")}),
			}),
		},
		StructWithComputedFields{
			RegStr:      types.StringValue("existing_str"),
			DerivedStr:  types.StringValue("existing_str"),
			CompStr:     types.StringNull(),
			CompOptStr:  types.StringValue("existing_opt_str"),
			CompTime:    timetypes.NewRFC3339Null(),
			CompOptTime: timetypes.NewRFC3339TimeValue(time.Date(1970, time.January, 2, 15, 4, 5, 0, time.UTC)),
			Nested: NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringNull(),
				CompOptInt: types.Int64Value(10),
			},
			NestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringNull(),
				CompOptInt: types.Int64Value(10),
			}),
			CompOptNestedCust: customfield.NewObjectMust(ctx, &NestedStructWithComputedFields{
				RegStr:     types.StringValue("existing_nested_str"),
				CompStr:    types.StringNull(),
				CompOptInt: types.Int64Value(10),
			}),
			NestedList: &[]*NestedStructWithComputedFields{{
				RegStr:     types.StringValue("existing_list_nested_str_1"),
				CompStr:    types.StringNull(),
				CompOptInt: types.Int64Null(),
			}, {
				RegStr:     types.StringValue("existing_list_nested_str_2"),
				CompStr:    types.StringNull(),
				CompOptInt: types.Int64Value(12),
			}},
			MapCust: customfield.NewMapMust(ctx, map[string]customfield.List[types.String]{
				"key": customfield.NewListMust[types.String](ctx, []attr.Value{types.StringNull(), types.StringValue("val2")}),
			}),
		},
	},

	"tfsdk_struct_only_overwrites_computed_from_json": {
		`{"embedded_string":"new_value"}`,
		EmbeddedTfsdkStruct{
			EmbeddedString: types.StringValue("existing_value"),
			EmbeddedInt:    types.Int64Value(5),
			DataObject:     customfield.UnknownObject[DoubleNestedStruct](ctx),
		},
		EmbeddedTfsdkStruct{
			EmbeddedString: types.StringValue("existing_value"),
			EmbeddedInt:    types.Int64Value(5),
			DataObject:     customfield.NullObject[DoubleNestedStruct](ctx),
		},
	},
}

var test_semantic_equivalence = map[string][]attr.Value{
	"nulls": {
		basetypes.NewBoolNull(),
		basetypes.NewBoolNull(),
		basetypes.NewInt32Null(),
		basetypes.NewMapNull(basetypes.BoolType{}),
		basetypes.NewSetNull(basetypes.StringType{}),
		basetypes.NewListNull(basetypes.NumberType{}),
		basetypes.NewTupleNull([]attr.Type{}),
		basetypes.NewObjectNull(map[string]attr.Type{"hi": basetypes.StringType{}}),
	},
	"unknowns": {
		basetypes.NewBoolUnknown(),
		basetypes.NewBoolUnknown(),
		basetypes.NewInt32Unknown(),
		basetypes.NewMapUnknown(basetypes.BoolType{}),
		basetypes.NewSetUnknown(basetypes.StringType{}),
		basetypes.NewListUnknown(basetypes.NumberType{}),
		basetypes.NewTupleUnknown([]attr.Type{}),
		basetypes.NewObjectUnknown(map[string]attr.Type{"hi": basetypes.StringType{}}),
	},
	"floats": {
		basetypes.NewFloat32Value(12.0),
		basetypes.NewFloat64Value(12.0),
		type_helpers.NewFloat64ValueFromStringUnsafe("12.0"),
		basetypes.NewNumberValue(big.NewFloat(12.0)),
		type_helpers.NewNumberValueFromStringUnsafe("12.0"),
	},
	"ints": {
		basetypes.NewInt32Value(12),
		basetypes.NewInt64Value(12),
		basetypes.NewNumberValue(big.NewFloat(12)),
	},
	"sequences": {
		basetypes.NewSetValueMust(basetypes.DynamicType{}, []attr.Value{
			basetypes.NewDynamicValue(basetypes.NewInt64Value(12)),
		}),
		basetypes.NewListValueMust(basetypes.DynamicType{}, []attr.Value{
			basetypes.NewDynamicValue(basetypes.NewInt32Value(12)),
		}),
		basetypes.NewTupleValueMust([]attr.Type{customfield.NormalizedDynamicType{}}, []attr.Value{
			customfield.RawNormalizedDynamicValueFrom(basetypes.NewInt64Value(12)),
		}),
	},
	"maps": {
		basetypes.NewMapValueMust(basetypes.DynamicType{}, map[string]attr.Value{
			"12": basetypes.NewDynamicValue(basetypes.NewNumberValue(big.NewFloat(12.0))),
			"14": basetypes.NewDynamicValue(basetypes.NewNumberValue(big.NewFloat(14.0))),
		}),
		basetypes.NewObjectValueMust(map[string]attr.Type{"12": basetypes.DynamicType{}, "14": basetypes.DynamicType{}}, map[string]attr.Value{
			"12": basetypes.NewDynamicValue(basetypes.NewInt32Value(12)),
			"14": basetypes.NewDynamicValue(basetypes.NewInt64Value(14)),
		}),
	},
	"nested": {
		basetypes.NewObjectValueMust(
			map[string]attr.Type{
				"inner": basetypes.DynamicType{},
			},
			map[string]attr.Value{
				"inner": basetypes.NewDynamicValue(basetypes.NewListValueMust(basetypes.DynamicType{}, []attr.Value{
					basetypes.NewDynamicValue(basetypes.NewStringValue("hi")),
					basetypes.NewDynamicValue(basetypes.NewStringValue("mom")),
				})),
			},
		),
		basetypes.NewObjectValueMust(
			map[string]attr.Type{
				"inner": basetypes.DynamicType{},
			},
			map[string]attr.Value{
				"inner": basetypes.NewDynamicValue(basetypes.NewListValueMust(customfield.NormalizedDynamicType{}, []attr.Value{
					customfield.RawNormalizedDynamicValueFrom(basetypes.NewStringValue("hi")),
					customfield.RawNormalizedDynamicValueFrom(basetypes.NewStringValue("mom")),
				})),
			},
		),
		basetypes.NewMapValueMust(basetypes.DynamicType{}, map[string]attr.Value{
			"inner": basetypes.NewDynamicValue(basetypes.NewListValueMust(basetypes.DynamicType{}, []attr.Value{
				basetypes.NewDynamicValue(basetypes.NewStringValue("hi")),
				basetypes.NewDynamicValue(basetypes.NewStringValue("mom")),
			})),
		}),
	},
}

func TestDecodeComputedOnly(t *testing.T) {
	spew.Config.ContinueOnMethod = false
	for name, test := range decode_computed_only_tests {
		t.Run(name, func(t *testing.T) {
			v := reflect.ValueOf(test.starting)
			starting := reflect.New(v.Type())
			starting.Elem().Set(v)

			if err := UnmarshalComputed([]byte(test.buf), starting.Interface()); err != nil {
				t.Fatalf("deserialization of %v failed with error %v", test.buf, err)
			}
			startingIFace := starting.Elem().Interface()
			if !reflect.DeepEqual(startingIFace, test.expected) {
				t.Fatalf("expected '%s' to deserialize to \n%s\nbut got\n%s", test.buf, spew.Sdump(test.expected), spew.Sdump(startingIFace))
			}
		})
	}
}

func TestDecodeRefusesInputThatIsNotJSON(t *testing.T) {
	entryPoints := map[string]func([]byte, any) error{
		"full":     Unmarshal,
		"computed": UnmarshalComputed,
		"root":     UnmarshalRoot,
	}
	inputs := map[string]string{
		"empty":   "",
		"html":    "<html><body>Sign in</body></html>",
		"cut_off": `{"nested_comp_str": "fro`,
	}
	for entryPoint, decode := range entryPoints {
		for inputName, input := range inputs {
			t.Run(entryPoint+"/"+inputName, func(t *testing.T) {
				got := NestedStructWithComputedFields{CompStr: types.StringValue("from state")}

				err := decode([]byte(input), &got)

				if !errors.Is(err, ErrNotJSON) {
					t.Errorf("got error %v, want ErrNotJSON", err)
				}
				if want := types.StringValue("from state"); !got.CompStr.Equal(want) {
					t.Errorf("the value changed to %s", got.CompStr)
				}
			})
		}
	}
}

func TestNoStateBetweenDecoders(t *testing.T) {
	// If there is global state between the decoders, these tests will pass individually but fail when run in the same
	// test here. This can happen if our cache key does not capture all the information needed to make these two decoders unique.
	TestDecodeComputedOnly(t)
	TestDecodeFromValue(t)
}

func TestSemanticEquivalence(t *testing.T) {
	ctx := context.TODO()
	for name, values := range test_semantic_equivalence {
		t.Run(name, func(t *testing.T) {
			for i, pair := range pairwise(values) {
				lhs := customfield.RawNormalizedDynamicValueFrom(pair[0])
				rhs := customfield.RawNormalizedDynamicValueFrom(pair[1])

				eq, d := lhs.DynamicSemanticEquals(ctx, rhs)
				if len(d) != 0 {
					t.Fatalf("unexpected Diagnostics: %v", d)
				}
				if !eq {
					t.Fatalf("unexpected inequality index: %d, %v <> %v", i, lhs, rhs)

				}
			}
		})
	}
}

func pairwise[T any](input []T) [][]T {
	pairs := [][]T{}
	if len(input) < 2 {
		return [][]T{input}
	}
	a := input[0]
	for _, b := range input[1:] {
		pairs = append(pairs, []T{a, b})
		a = b
	}
	return pairs
}

func merge[T any](test_array ...map[string]T) map[string]T {
	out := make(map[string]T)
	for _, tests := range test_array {
		for name, t := range tests {
			// panic if there are duplicates because otherwise we'd silently
			// skip some tests
			if _, existing := out[name]; existing {
				//panic(fmt.Sprintf("duplicate test name: %s", name))
				fmt.Printf("duplicate test name: %s", name)
			}
			out[name] = t
		}
	}
	return out
}

func formatJson(jsonString string, out *string) error {
	var prettyJSON bytes.Buffer
	err := json.Indent(&prettyJSON, []byte(jsonString), "", "    ")
	if err != nil {
		return err
	}

	*out = prettyJSON.String()
	return nil
}

// Test types for CustomMarshaler interface
type customMarshalerBasic struct {
	Value string
	State string
}

func (c customMarshalerBasic) MarshalJSONWithState(plan any, state any) ([]byte, error) {
	// Transform the value based on whether state exists
	planVal, ok := plan.(customMarshalerBasic)
	if !ok {
		if ptr, ok := plan.(*customMarshalerBasic); ok && ptr != nil {
			planVal = *ptr
		} else {
			return json.Marshal(plan)
		}
	}

	result := map[string]string{"value": planVal.Value}
	if state != nil {
		result["had_state"] = "true"
	} else {
		result["had_state"] = "false"
	}
	return json.Marshal(result)
}

// Test type with nested JSON transformation (similar to PolicyResources)
type customMarshalerNested map[string]string

func (c customMarshalerNested) MarshalJSONWithState(plan any, state any) ([]byte, error) {
	planMap, ok := plan.(customMarshalerNested)
	if !ok {
		if ptr, ok := plan.(*customMarshalerNested); ok && ptr != nil {
			planMap = *ptr
		} else {
			return json.Marshal(plan)
		}
	}

	result := make(map[string]any)
	for key, val := range planMap {
		// Try to unmarshal as JSON object
		var nestedObj map[string]string
		if err := json.Unmarshal([]byte(val), &nestedObj); err == nil {
			result[key] = nestedObj
		} else {
			result[key] = val
		}
	}
	return json.Marshal(result)
}

// Test struct containing a CustomMarshaler field
type structWithCustomField struct {
	Name   string                 `json:"name"`
	Custom customMarshalerBasic   `json:"custom"`
	Nested *customMarshalerNested `json:"nested,omitempty"`
}

// TestCustomMarshaler tests the CustomMarshaler interface implementation
func TestCustomMarshaler(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		expected string
	}{
		{
			name:     "basic custom marshaler with MarshalRoot",
			value:    customMarshalerBasic{Value: "test"},
			expected: `{"value":"test","had_state":"false"}`, // MarshalRoot is a full marshal: no prior state (create semantics)
		},
		{
			name:     "pointer to custom marshaler",
			value:    &customMarshalerBasic{Value: "ptr_test"},
			expected: `{"value":"ptr_test","had_state":"false"}`, // MarshalRoot is a full marshal: no prior state (create semantics)
		},
		{
			name: "nested JSON transformation",
			value: customMarshalerNested{
				"flat":   "simple_value",
				"nested": `{"inner_key":"inner_value"}`,
			},
			expected: `{"flat":"simple_value","nested":{"inner_key":"inner_value"}}`,
		},
		{
			name: "struct with custom marshaler field",
			value: structWithCustomField{
				Name:   "test_struct",
				Custom: customMarshalerBasic{Value: "embedded"},
			},
			expected: `{"name":"test_struct","custom":{"value":"embedded","had_state":"false"}}`,
		},
		{
			name: "struct with nested custom marshaler",
			value: structWithCustomField{
				Name:   "test_nested",
				Custom: customMarshalerBasic{Value: "embedded"},
				Nested: &customMarshalerNested{
					"key1": "value1",
					"key2": `{"nested":"object"}`,
				},
			},
			expected: `{"name":"test_nested","custom":{"value":"embedded","had_state":"false"},"nested":{"key1":"value1","key2":{"nested":"object"}}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test MarshalRoot (which passes same value for plan and state)
			result, err := MarshalRoot(tt.value)
			if err != nil {
				t.Fatalf("MarshalRoot failed: %v", err)
			}

			// Compare JSON output (order-independent)
			var expectedJSON, actualJSON any
			if err := json.Unmarshal([]byte(tt.expected), &expectedJSON); err != nil {
				t.Fatalf("Failed to unmarshal expected JSON: %v", err)
			}
			if err := json.Unmarshal(result, &actualJSON); err != nil {
				t.Fatalf("Failed to unmarshal actual JSON: %v", err)
			}

			// Re-marshal both to normalize order
			expectedBytes, _ := json.MarshalIndent(expectedJSON, "", "  ")
			actualBytes, _ := json.MarshalIndent(actualJSON, "", "  ")

			if string(expectedBytes) != string(actualBytes) {
				t.Errorf("Expected:\n%s\nGot:\n%s", string(expectedBytes), string(actualBytes))
			}
		})
	}
}

// TestCustomMarshalerForUpdate tests CustomMarshaler with MarshalForUpdate
func TestCustomMarshalerForUpdate(t *testing.T) {
	tests := []struct {
		name     string
		plan     any
		state    any
		expected string
	}{
		{
			name:     "custom marshaler gets state in ForUpdate",
			plan:     customMarshalerBasic{Value: "new"},
			state:    customMarshalerBasic{Value: "old"},
			expected: `{"value":"new","had_state":"true"}`,
		},
		{
			name:     "nil state passed correctly",
			plan:     customMarshalerBasic{Value: "new"},
			state:    customMarshalerBasic{},
			expected: `{"value":"new","had_state":"true"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MarshalForUpdate(tt.plan, tt.state)
			if err != nil {
				t.Fatalf("MarshalForUpdate failed: %v", err)
			}

			// Compare JSON output
			var expectedJSON, actualJSON any
			if err := json.Unmarshal([]byte(tt.expected), &expectedJSON); err != nil {
				t.Fatalf("Failed to unmarshal expected JSON: %v", err)
			}
			if err := json.Unmarshal(result, &actualJSON); err != nil {
				t.Fatalf("Failed to unmarshal actual JSON: %v", err)
			}

			expectedBytes, _ := json.Marshal(expectedJSON)
			actualBytes, _ := json.Marshal(actualJSON)

			if string(expectedBytes) != string(actualBytes) {
				t.Errorf("Expected: %s\nGot: %s", tt.expected, string(result))
			}
		})
	}
}

// A union attribute is a pointer to a model with MarshalJSONWithState. When
// the configuration removes the block, an update must clear it with an
// explicit null, as it does for a plain object; leaving the field out of the
// body would keep the server's value while Terraform records null.
type clearableUnionHolder struct {
	Name     string                `json:"name"`
	Schedule *customMarshalerBasic `json:"schedule,omitempty"`
}

func TestUpdateClearsRemovedUnionBlock(t *testing.T) {
	prior := clearableUnionHolder{Name: "job", Schedule: &customMarshalerBasic{Value: "cron"}}

	removed, err := MarshalForUpdate(clearableUnionHolder{Name: "job"}, prior)
	if err != nil {
		t.Fatalf("MarshalForUpdate: %v", err)
	}
	if !strings.Contains(string(removed), `"schedule":null`) {
		t.Fatalf("removing the block must send an explicit null, got %s", removed)
	}

	// Absent before and after: nothing to send for it.
	untouched, err := MarshalForUpdate(clearableUnionHolder{Name: "job"}, clearableUnionHolder{Name: "job"})
	if err != nil {
		t.Fatalf("MarshalForUpdate: %v", err)
	}
	if strings.Contains(string(untouched), `"schedule"`) {
		t.Fatalf("an absent block that stays absent must be left out, got %s", untouched)
	}

	// A create body never carries the null.
	created, err := Marshal(clearableUnionHolder{Name: "job"})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if strings.Contains(string(created), `"schedule"`) {
		t.Fatalf("create must leave the absent block out, got %s", created)
	}
}

// --- Regression coverage for the 2026-08 review findings -------------------

type reviewBagModel struct {
	Metadata customfield.Map[types.String]  `tfsdk:"metadata" json:"metadata,optional"`
	Tags     customfield.List[types.String] `tfsdk:"tags" json:"tags,optional"`
	Secret   types.String                   `tfsdk:"secret" json:"secret,optional,no_refresh,sensitive"`
	Cas      types.String                   `tfsdk:"cas" json:"cas,optional,update_only"`
	Name     types.String                   `tfsdk:"name" json:"name,optional"`
}

// An empty state map with a null plan has nothing to clear: the field is
// omitted, never sent as a bare null (which these APIs reject).
func TestUpdateOmitsEmptyStateMap(t *testing.T) {
	ctx := context.Background()
	state := reviewBagModel{
		Metadata: customfield.NewMapMust[basetypes.StringValue](ctx, map[string]types.String{}),
		Tags:     customfield.NullList[basetypes.StringValue](ctx),
		Name:     types.StringValue("n"),
	}
	plan := reviewBagModel{
		Metadata: customfield.NullMap[basetypes.StringValue](ctx),
		Tags:     customfield.NullList[basetypes.StringValue](ctx),
		Name:     types.StringValue("n"),
	}
	raw, err := MarshalForUpdate(plan, state)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "metadata") {
		t.Fatalf("expected metadata to be omitted, got %s", raw)
	}
}

// A map emptied outside Terraform comes back as {}: refresh records the empty
// map so the plan shows the drift, and a create/update response keeps what the
// plan chose.
func TestRefreshClearsEmptiedMap(t *testing.T) {
	ctx := context.Background()
	held := reviewBagModel{
		Metadata: customfield.NewMapMust[basetypes.StringValue](ctx, map[string]types.String{"env": types.StringValue("prod")}),
	}
	refreshed := held
	if err := Unmarshal([]byte(`{"metadata":{}}`), &refreshed); err != nil {
		t.Fatal(err)
	}
	if refreshed.Metadata.IsNull() || refreshed.Metadata.IsUnknown() || len(refreshed.Metadata.Elements()) != 0 {
		t.Fatalf("expected a known, empty map, got %v", refreshed.Metadata)
	}
	applied := held
	if err := UnmarshalComputed([]byte(`{"metadata":{}}`), &applied); err != nil {
		t.Fatal(err)
	}
	if !applied.Metadata.Equal(held.Metadata) {
		t.Fatalf("expected the planned entries to be kept, got %v", applied.Metadata)
	}
}

// Secrets are re-sent on update only when they changed; update_only fields
// never appear on create and do appear on update.
func TestSensitiveAndUpdateOnlyEncoding(t *testing.T) {
	ctx := context.Background()
	base := reviewBagModel{
		Metadata: customfield.NullMap[basetypes.StringValue](ctx),
		Tags:     customfield.NullList[basetypes.StringValue](ctx),
		Secret:   types.StringValue("s3cret"),
		Cas:      types.StringValue("abc"),
		Name:     types.StringValue("before"),
	}
	created, err := Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(created), `"cas"`) || !strings.Contains(string(created), `"secret":"s3cret"`) {
		t.Fatalf("create body wrong: %s", created)
	}
	plan := base
	plan.Name = types.StringValue("after")
	updated, err := MarshalForUpdate(plan, base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(updated), "secret") {
		t.Fatalf("unchanged secret must not be replayed on update: %s", updated)
	}
	if !strings.Contains(string(updated), `"cas":"abc"`) || !strings.Contains(string(updated), `"name":"after"`) {
		t.Fatalf("update body wrong: %s", updated)
	}
	plan.Secret = types.StringValue("rotated")
	updated, err = MarshalForUpdate(plan, base)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), `"secret":"rotated"`) {
		t.Fatalf("changed secret must be sent: %s", updated)
	}
}

// Empty-string ELEMENTS are real values; the omitted==empty rule applies to the
// user-owned field itself, never to what is inside it.
func TestEmptyStringElementsSurvive(t *testing.T) {
	ctx := context.Background()
	m := reviewBagModel{
		Metadata: customfield.NullMap[basetypes.StringValue](ctx),
		Tags:     customfield.NullList[basetypes.StringValue](ctx),
	}
	if err := Unmarshal([]byte(`{"metadata":{"team":"","k":"v"},"tags":["","x"]}`), &m); err != nil {
		t.Fatal(err)
	}
	if m.Metadata.Elements()["team"].(types.String).IsNull() {
		t.Fatalf("empty-string map element decoded as null: %#v", m.Metadata)
	}
	if m.Tags.Elements()[0].(types.String).IsNull() {
		t.Fatalf("empty-string list element decoded as null: %#v", m.Tags)
	}
}

// Import decodes into an untyped zero value; an empty optional collection must
// still come out as a TYPED null, exactly like create/refresh, so the imported
// resource does not plan a spurious [] -> null update.
func TestImportShapeMatchesCreateShape(t *testing.T) {
	var fresh reviewBagModel // untyped zero values, as in ImportState
	if err := Unmarshal([]byte(`{"metadata":{},"tags":[]}`), &fresh); err != nil {
		t.Fatal(err)
	}
	if !fresh.Metadata.IsNull() || !fresh.Tags.IsNull() {
		t.Fatalf("expected typed nulls, got metadata=%v tags=%v", fresh.Metadata, fresh.Tags)
	}
	ctx := context.Background()
	if fresh.Tags.ElementType(ctx) == nil || fresh.Metadata.ElementType(ctx) == nil {
		t.Fatalf("null collections lost their element type")
	}
}

// A choice object with a custom UnmarshalJSON: null/absent never materializes
// a phantom value, and UnmarshalComputed keeps the arm the plan chose.
type reviewArmA struct {
	ID   types.String `tfsdk:"id" json:"id,computed"`
	Name types.String `tfsdk:"name" json:"name,optional"`
}
type reviewArmB struct {
	ID types.String `tfsdk:"id" json:"id,computed"`
}
type reviewUnion struct {
	A *reviewArmA `tfsdk:"a" json:"a,optional,no_refresh"`
	B *reviewArmB `tfsdk:"b" json:"b,optional"`
}

func (u *reviewUnion) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	if u.A != nil { // no_refresh arm: what the user chose is kept
		return nil
	}
	switch gjson.GetBytes(raw, "type").String() {
	case "a":
		u.B = nil
		if u.A == nil {
			u.A = new(reviewArmA)
		}
		return Unmarshal(raw, u.A)
	case "b":
		u.A = nil
		if u.B == nil {
			u.B = new(reviewArmB)
		}
		return Unmarshal(raw, u.B)
	default:
		u.A, u.B = nil, nil
	}
	return nil
}

func (u *reviewUnion) UnmarshalComputedJSON(raw []byte) error {
	switch {
	case u.A != nil:
		return UnmarshalComputed(raw, u.A)
	case u.B != nil:
		return UnmarshalComputed(raw, u.B)
	}
	return u.UnmarshalJSON(raw)
}

type reviewHolder struct {
	ID    types.String    `tfsdk:"id" json:"id,computed"`
	Auth  *reviewUnion    `tfsdk:"auth" json:"auth,optional"`
	Items *[]*reviewUnion `tfsdk:"items" json:"items,optional"`
}

func TestUnionDecodeSemantics(t *testing.T) {
	// null / absent: no phantom arm holder
	var h reviewHolder
	if err := Unmarshal([]byte(`{"id":"x","auth":null}`), &h); err != nil {
		t.Fatal(err)
	}
	if h.Auth != nil {
		t.Fatalf("null auth materialized a value: %#v", h.Auth)
	}
	if err := Unmarshal([]byte(`{"id":"x"}`), &h); err != nil {
		t.Fatal(err)
	}
	if h.Auth != nil {
		t.Fatalf("absent auth materialized a value: %#v", h.Auth)
	}
	// computed-only: the planned arm survives a response naming another arm,
	// and computed fields inside it are grounded
	planned := reviewHolder{
		Auth:  &reviewUnion{A: &reviewArmA{Name: types.StringValue("mine"), ID: types.StringUnknown()}},
		Items: &[]*reviewUnion{{A: &reviewArmA{Name: types.StringValue("e0"), ID: types.StringUnknown()}}},
	}
	if err := UnmarshalComputed([]byte(`{"id":"srv","auth":{"type":"b","id":"auth_1"},"items":[{"type":"b","id":"item_1"}]}`), &planned); err != nil {
		t.Fatal(err)
	}
	if planned.Auth.A == nil || planned.Auth.B != nil || planned.Auth.A.Name.ValueString() != "mine" || planned.Auth.A.ID.ValueString() != "auth_1" {
		t.Fatalf("computed decode switched or lost the planned arm: %#v", planned.Auth)
	}
	if e := (*planned.Items)[0]; e.A == nil || e.A.ID.ValueString() != "item_1" {
		t.Fatalf("computed decode of list element wrong: %#v", e)
	}
	// refresh: a no_refresh arm is kept; otherwise the wire type wins
	if err := Unmarshal([]byte(`{"id":"srv","auth":{"type":"b","id":"auth_1"}}`), &planned); err != nil {
		t.Fatal(err)
	}
	if planned.Auth.A == nil {
		t.Fatalf("no_refresh arm was replaced on refresh: %#v", planned.Auth)
	}
	other := reviewHolder{Auth: &reviewUnion{B: &reviewArmB{}}}
	if err := Unmarshal([]byte(`{"id":"srv","auth":{"type":"zzz"}}`), &other); err != nil {
		t.Fatal(err)
	}
	if other.Auth.A != nil || other.Auth.B != nil {
		t.Fatalf("unknown discriminator must clear every arm: %#v", other.Auth)
	}
}

func TestResolveUnknownsWalksGoMaps(t *testing.T) {
	type env struct {
		Version types.String `tfsdk:"version" json:"version,computed_optional"`
	}
	type holder struct {
		Envs map[string]env `tfsdk:"envs" json:"envs,optional"`
	}
	h := holder{Envs: map[string]env{"k": {Version: types.StringUnknown()}}}
	ResolveUnknowns(context.Background(), &h)
	if h.Envs["k"].Version.IsUnknown() {
		t.Fatal("unknown inside a Go map value was not grounded")
	}
	if !h.Envs["k"].Version.IsNull() {
		t.Fatalf("expected typed null, got %v", h.Envs["k"].Version)
	}
}

// An API can read blank text back as null.
func TestNormalizedStringNull(t *testing.T) {
	type Model struct {
		Optional customfield.TrimmedString `tfsdk:"optional" json:"optional,optional"`
		Computed customfield.TrimmedString `tfsdk:"computed" json:"computed,computed"`
	}
	text := customfield.NewNormalizedStringValue[customfield.TrimNormalizer]
	null := customfield.NewNormalizedStringNull[customfield.TrimNormalizer]()
	cases := map[string]struct{ prior, want Model }{
		"empty":      {Model{text(""), text("")}, Model{text(""), null}},
		"whitespace": {Model{text(" \n"), text(" \n")}, Model{text(" \n"), null}},
		"text":       {Model{text("a"), text("a")}, Model{null, null}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := c.prior
			if err := UnmarshalRoot([]byte(`{"optional":null,"computed":null}`), &got); err != nil {
				t.Fatal(err)
			}
			if !got.Optional.Equal(c.want.Optional) || !got.Computed.Equal(c.want.Computed) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

// A server-canonicalized string decodes into the field's own
// NormalizedString instantiation, keeps the omitted==empty rule of plain
// user-owned strings, and encodes exactly what the user wrote.
func TestNormalizedStringRoundTrip(t *testing.T) {
	type Model struct {
		URL   customfield.URLString                `tfsdk:"url" json:"url,required"`
		Hosts *[]customfield.CaseInsensitiveString `tfsdk:"hosts" json:"hosts,optional"`
		Note  customfield.URLString                `tfsdk:"note" json:"note,optional"`
	}
	var m Model
	m.Note = customfield.NewNormalizedStringNull[customfield.URLNormalizer]()
	if err := UnmarshalRoot([]byte(`{"url":"https://mcp.example.com/v1","hosts":["github.com"],"note":""}`), &m); err != nil {
		t.Fatal(err)
	}
	if m.URL.ValueString() != "https://mcp.example.com/v1" {
		t.Fatalf("url decoded as %#v", m.URL)
	}
	if m.Hosts == nil || len(*m.Hosts) != 1 || (*m.Hosts)[0].ValueString() != "github.com" {
		t.Fatalf("hosts decoded as %#v", m.Hosts)
	}
	if !m.Note.IsNull() {
		t.Fatalf(`"" into a null user-owned normalized string must stay null, got %#v`, m.Note)
	}

	m.URL = customfield.NewNormalizedStringValue[customfield.URLNormalizer]("https://MCP.example.com/v1/")
	b, err := MarshalRoot(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"url":"https://MCP.example.com/v1/"`) {
		t.Fatalf("encode must send the value as written, got %s", b)
	}
}

func TestNormalizedJSONNumberSpelling(t *testing.T) {
	type Model struct {
		Schema jsontypes.Normalized `tfsdk:"schema" json:"schema,optional"`
	}
	cases := map[string]struct{ prior, api, want string }{
		"trailing zero dropped":   {`{"max":2.0}`, `{"max":2}`, `{"max":2.0}`},
		"trailing zero added":     {`[{"exp":1700000000}]`, `[{"exp":1700000000.0}]`, `[{"exp":1700000000}]`},
		"exponent expanded":       {`{"min":1e-05}`, `{"min":0.00001}`, `{"min":1e-05}`},
		"rounded to a double":     {`{"max":18446744073709551615}`, `{"max":18446744073709552000}`, `{"max":18446744073709551615}`},
		"different number":        {`{"max":2.0}`, `{"max":3}`, `{"max":3}`},
		"string against a number": {`{"max":"2"}`, `{"max":2}`, `{"max":2}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			m := Model{Schema: jsontypes.NewNormalizedValue(c.prior)}
			if err := UnmarshalRoot([]byte(`{"schema":`+c.api+`}`), &m); err != nil {
				t.Fatal(err)
			}
			if got := m.Schema.ValueString(); got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}

// A discriminator-only union is a string in the model and {"<key>": <value>}
// on the wire, for the default key and for a named one; null stays null.
func TestDiscriminatorOnlyRoundTrip(t *testing.T) {
	type Model struct {
		Effort types.String `tfsdk:"effort" json:"effort,optional,discriminator_only"`
		Mode   types.String `tfsdk:"mode" json:"mode,optional,discriminator_only=kind"`
		Unset  types.String `tfsdk:"unset" json:"unset,optional,discriminator_only"`
	}
	in := Model{Effort: types.StringValue("high"), Mode: types.StringValue("fast"), Unset: types.StringNull()}
	b, err := MarshalRoot(in)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"effort":{"type":"high"},"mode":{"kind":"fast"}}` {
		t.Fatalf("encoded %s", got)
	}
	var out Model
	if err := UnmarshalRoot([]byte(`{"effort":{"type":"max"},"mode":{"kind":"slow"},"unset":null}`), &out); err != nil {
		t.Fatal(err)
	}
	if out.Effort.ValueString() != "max" || out.Mode.ValueString() != "slow" || !out.Unset.IsNull() {
		t.Fatalf("decoded %#v", out)
	}
}

func TestBareConstantRoundTrip(t *testing.T) {
	type Inner struct {
		Geos customfield.List[types.String] `tfsdk:"geos" json:"geos,computed_optional,bare_constant=unrestricted"`
	}
	type Model struct {
		Inner Inner `tfsdk:"inner" json:"inner,computed_optional"`
	}
	list := func(values ...string) Model {
		elements := make([]attr.Value, len(values))
		for i, v := range values {
			elements[i] = types.StringValue(v)
		}
		return Model{Inner{customfield.NewListMust[types.String](context.TODO(), elements)}}
	}

	for _, tc := range []struct {
		name string
		in   Model
		want string
	}{
		{"constant", list("unrestricted"), `{"inner":{"geos":"unrestricted"}}`},
		{"one element", list("us"), `{"inner":{"geos":["us"]}}`},
		{"many elements", list("us", "eu"), `{"inner":{"geos":["us","eu"]}}`},
		{"unknown", Model{Inner{customfield.UnknownList[types.String](context.TODO())}}, `{"inner":{}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := MarshalRoot(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(b); got != tc.want {
				t.Fatalf("encoded %s, want %s", got, tc.want)
			}
		})
	}

	b, err := MarshalForPatch(list("unrestricted"), list("us"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"inner":{"geos":"unrestricted"}}` {
		t.Fatalf("a change must send the constant bare, got %s", got)
	}
	b, err = MarshalForPatch(list("unrestricted"), list("unrestricted"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{}` {
		t.Fatalf("an unchanged list must not be sent, got %s", got)
	}

	for raw, want := range map[string]Model{
		`{"inner":{"geos":"unrestricted"}}`: list("unrestricted"),
		`{"inner":{"geos":["us","eu"]}}`:    list("us", "eu"),
	} {
		var out Model
		if err := Unmarshal([]byte(raw), &out); err != nil {
			t.Fatal(err)
		}
		if !out.Inner.Geos.Equal(want.Inner.Geos) {
			t.Fatalf("decoded %s as %s", raw, out.Inner.Geos)
		}
		var computed Model
		computed.Inner.Geos = customfield.UnknownList[types.String](context.TODO())
		if err := UnmarshalComputed([]byte(raw), &computed); err != nil {
			t.Fatal(err)
		}
		if !computed.Inner.Geos.Equal(want.Inner.Geos) {
			t.Fatalf("decoded %s into an unknown as %s", raw, computed.Inner.Geos)
		}
	}
}

// A map entry added on update is new to the server: it must marshal in full,
// including sensitive and create-only children that update semantics would
// otherwise drop as "unchanged".
func TestNewMapEntryOnUpdateMarshalsInFull(t *testing.T) {
	type Cred struct {
		Name   types.String `tfsdk:"name" json:"name,required"`
		Secret types.String `tfsdk:"secret" json:"secret,optional,sensitive"`
		Kind   types.String `tfsdk:"kind" json:"kind,optional,create_only"`
	}
	type Model struct {
		Creds map[string]Cred `tfsdk:"creds" json:"creds,optional"`
	}
	state := Model{Creds: map[string]Cred{"a": {Name: types.StringValue("a"), Secret: types.StringValue("s-a"), Kind: types.StringValue("k")}}}
	plan := Model{Creds: map[string]Cred{
		"a": {Name: types.StringValue("a"), Secret: types.StringValue("s-a"), Kind: types.StringValue("k")},
		"b": {Name: types.StringValue("b"), Secret: types.StringValue("s-b"), Kind: types.StringValue("k")},
	}}
	b, err := MarshalForUpdate(plan, state)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, `"b":{"kind":"k","name":"b","secret":"s-b"}`) {
		t.Fatalf("new entry must carry its secret and create-only field: %s", got)
	}
	// The unchanged existing entry still follows update semantics (secret not replayed).
	if strings.Contains(got, `"s-a"`) {
		t.Fatalf("unchanged entry replayed its secret: %s", got)
	}
	// Encoder funcs are cached process-wide by (type, mode). Marshalling the
	// new entry must not have poisoned the create-mode cache: a later plain
	// create of the same element type still sends its secret.
	created, err := Marshal(Model{Creds: map[string]Cred{"c": {Name: types.StringValue("c"), Secret: types.StringValue("s-c"), Kind: types.StringValue("k")}}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(created), `"secret":"s-c"`) {
		t.Fatalf("create after update lost the secret (cache poisoned): %s", created)
	}
}

type listSecretRepo struct {
	URL    types.String `tfsdk:"url" json:"url,required"`
	Token  types.String `tfsdk:"token" json:"token,optional,sensitive"`
	Seed   types.String `tfsdk:"seed" json:"seed,optional,create_only"`
	Reason types.String `tfsdk:"reason" json:"reason,optional,update_only"`
}

type listSecretItem struct {
	Repo *listSecretRepo `tfsdk:"repo" json:"repo,optional"`
}

// listSecretUnion marshals its arm the way the generated union models do.
type listSecretUnion struct {
	Repo *listSecretRepo `tfsdk:"repo" json:"-"`
}

func (u listSecretUnion) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := UnionPrior[listSecretUnion](state)
	if u.Repo != nil {
		return MarshalVariant(u.Repo, prior, "Repo", update)
	}
	return nil, nil
}

type listSecretModel struct {
	Name    types.String                                  `tfsdk:"name" json:"name,optional"`
	Primary *listSecretRepo                               `tfsdk:"primary" json:"primary,optional"`
	Items   customfield.NestedObjectList[listSecretItem]  `tfsdk:"items" json:"items,optional"`
	Arms    customfield.NestedObjectList[listSecretUnion] `tfsdk:"arms" json:"arms,optional"`
	Added   *listSecretUnion                              `tfsdk:"added" json:"added,optional"`
}

// A list is sent whole on update and its items have no prior state to compare
// with, so a secret inside an item is always sent, in a union arm too; leaving
// it out would drop a required field. The same struct outside a list keeps the update rule (an
// unchanged secret is not replayed): encoders are cached per mode, and the
// list mode must not leak into it.
func TestUpdateSendsSecretsInsideListItems(t *testing.T) {
	ctx := context.Background()
	state := listSecretModel{
		Name:    types.StringValue("before"),
		Primary: &listSecretRepo{URL: types.StringValue("https://p"), Token: types.StringValue("tok-p")},
		Items: customfield.NewObjectListMust(ctx, []listSecretItem{
			{Repo: &listSecretRepo{URL: types.StringValue("https://one"), Token: types.StringValue("tok-1")}},
		}),
		Arms: customfield.NewObjectListMust(ctx, []listSecretUnion{
			{Repo: &listSecretRepo{URL: types.StringValue("https://two"), Token: types.StringValue("tok-2"), Seed: types.StringValue("s"), Reason: types.StringValue("why")}},
		}),
	}
	plan := state
	plan.Name = types.StringValue("after")
	// A union block the prior state did not hold, added by this update.
	plan.Added = &listSecretUnion{Repo: &listSecretRepo{URL: types.StringValue("https://three"), Token: types.StringValue("tok-3"), Seed: types.StringValue("s"), Reason: types.StringValue("why")}}

	for range 2 { // the second pass runs on cached encoders
		b, err := MarshalForUpdate(plan, state)
		if err != nil {
			t.Fatal(err)
		}
		got := string(b)
		if !strings.Contains(got, `"items":[{"repo":{"token":"tok-1","url":"https://one"}}]`) {
			t.Fatalf("list item must carry its secret: %s", got)
		}
		// The arm is still an update body: its secret and update-only field
		// are sent, its create-only field is not.
		if !strings.Contains(got, `"arms":[{"reason":"why","token":"tok-2","url":"https://two"}]`) {
			t.Fatalf("union list item must carry its secret and update-only field, without the create-only one: %s", got)
		}
		// So is a block added on update (its prior is a typed nil).
		if !strings.Contains(got, `"added":{"reason":"why","token":"tok-3","url":"https://three"}`) {
			t.Fatalf("a union block added on update must be an update body: %s", got)
		}
		if strings.Contains(got, "tok-p") {
			t.Fatalf("unchanged secret outside the list was replayed: %s", got)
		}
	}

	// On create the same arm is sent in full: create-only field in, update-only out.
	created, err := Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(created), `"arms":[{"seed":"s","token":"tok-2","url":"https://two"}]`) {
		t.Fatalf("create must send the arm in full: %s", created)
	}
}

// Encoders are cached process-wide, so these types belong to this test alone:
// a type another test has already encoded would hide a mode leaking between
// calls.
type modeLeakURL string

type modeLeakItem struct {
	URL  modeLeakURL `tfsdk:"url" json:"url"`
	Kind string      `tfsdk:"-" json:"kind" default:"repo"`
}

type modeLeakModel struct {
	Name  string         `tfsdk:"name" json:"name"`
	Items []modeLeakItem `tfsdk:"items" json:"items"`
}

type modeLeakLabel string

type modeLeakMapItem struct {
	Labels map[string]modeLeakLabel `tfsdk:"labels" json:"labels"`
}

type modeLeakMapModel struct {
	Name  string            `tfsdk:"name" json:"name"`
	Items []modeLeakMapItem `tfsdk:"items" json:"items"`
}

// List items share a cache entry between a patch and an update, and items are
// encoded against themselves. An update that follows a patch must still send
// them whole, not compare each one with itself and find nothing changed.
func TestMarshalForUpdateAfterPatchListItems(t *testing.T) {
	tests := map[string]struct {
		plan  any
		state any
		want  string
	}{
		"struct_item": {
			plan:  modeLeakModel{Name: "n2", Items: []modeLeakItem{{URL: "https://a"}, {URL: "https://b"}}},
			state: modeLeakModel{Name: "n1", Items: []modeLeakItem{{URL: "https://a"}}},
			want:  `{"items":[{"kind":"repo","url":"https://a"},{"kind":"repo","url":"https://b"}],"name":"n2"}`,
		},
		"map_in_item": {
			plan: modeLeakMapModel{Name: "n2", Items: []modeLeakMapItem{
				{Labels: map[string]modeLeakLabel{"a": "1"}},
				{Labels: map[string]modeLeakLabel{"b": "2"}},
			}},
			state: modeLeakMapModel{Name: "n1", Items: []modeLeakMapItem{{Labels: map[string]modeLeakLabel{"a": "1"}}}},
			want:  `{"items":[{"labels":{"a":"1"}},{"labels":{"b":"2"}}],"name":"n2"}`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			patched, err := MarshalForPatch(test.plan, test.state)
			if err != nil {
				t.Fatalf("MarshalForPatch: %v", err)
			}
			if string(patched) != test.want {
				t.Fatalf("patch body: expected %s, got %s", test.want, patched)
			}
			updated, err := MarshalForUpdate(test.plan, test.state)
			if err != nil {
				t.Fatalf("MarshalForUpdate: %v", err)
			}
			if string(updated) != test.want {
				t.Fatalf("update body after a patch: expected %s, got %s", test.want, updated)
			}
		})
	}
}

// patchKeyAWS and patchKeyGCP are the arms of patchKeyConfig, a union block
// that marshals the way the generated union models do: the held arm as a flat
// object plus the discriminator that choosing it implies.
type patchKeyAWS struct {
	KMSARN types.String `tfsdk:"kms_arn" json:"kms_arn,optional"`
	Region types.String `tfsdk:"region" json:"region,computed_optional"`
}

type patchKeyGCP struct {
	KeyName types.String `tfsdk:"key_name" json:"key_name,optional"`
}

type patchKeyConfig struct {
	AWS *patchKeyAWS `tfsdk:"aws" json:"-"`
	GCP *patchKeyGCP `tfsdk:"gcp" json:"-"`
}

func (u patchKeyConfig) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := UnionPrior[patchKeyConfig](state)
	switch {
	case u.AWS != nil:
		return MarshalVariant(u.AWS, prior, "AWS", update, "type", "aws")
	case u.GCP != nil:
		return MarshalVariant(u.GCP, prior, "GCP", update, "type", "gcp")
	}
	return nil, nil
}

type patchKeyModel struct {
	Name   types.String                                 `tfsdk:"name" json:"name,computed_optional"`
	Geo    types.String                                 `tfsdk:"geo" json:"geo,computed_optional"`
	Config *patchKeyConfig                              `tfsdk:"config" json:"config,required"`
	Extra  customfield.NestedObjectList[patchKeyConfig] `tfsdk:"extra" json:"extra,optional"`
}

// A patch body leaves out a union block equal to its prior state and sends a
// changed one with its discriminator; a full update body sends it either way.
func TestPatchOmitsUnchangedUnionBlock(t *testing.T) {
	ctx := context.Background()
	aws := func(arn, region string) *patchKeyConfig {
		return &patchKeyConfig{AWS: &patchKeyAWS{KMSARN: types.StringValue(arn), Region: types.StringValue(region)}}
	}
	unknownRegion := &patchKeyConfig{AWS: &patchKeyAWS{KMSARN: types.StringValue("arn:a"), Region: types.StringUnknown()}}
	model := func(name string, config *patchKeyConfig) patchKeyModel {
		return patchKeyModel{
			Name:   types.StringValue(name),
			Geo:    types.StringValue("us"),
			Config: config,
			Extra:  customfield.NullObjectList[patchKeyConfig](ctx),
		}
	}
	state := model("k1", aws("arn:a", "us-east-1"))

	for range 2 { // the second pass runs on cached encoders
		renamed, err := MarshalForPatch(model("k2", aws("arn:a", "us-east-1")), state)
		if err != nil {
			t.Fatal(err)
		}
		if string(renamed) != `{"name":"k2"}` {
			t.Fatalf("a rename must send only the name, got %s", renamed)
		}

		rekeyed, err := MarshalForPatch(model("k1", aws("arn:b", "us-east-1")), state)
		if err != nil {
			t.Fatal(err)
		}
		if string(rekeyed) != `{"config":{"kms_arn":"arn:b","region":"us-east-1","type":"aws"}}` {
			t.Fatalf("a changed arm must be sent whole with its discriminator, got %s", rekeyed)
		}

		replanned, err := MarshalForPatch(model("k1", unknownRegion), state)
		if err != nil {
			t.Fatal(err)
		}
		if string(replanned) != `{"config":{"kms_arn":"arn:a","type":"aws"}}` {
			t.Fatalf("an arm with a value unknown at plan time must be sent, without that value, got %s", replanned)
		}

		switched, err := MarshalForPatch(model("k1", &patchKeyConfig{GCP: &patchKeyGCP{KeyName: types.StringValue("projects/p/k")}}), state)
		if err != nil {
			t.Fatal(err)
		}
		if string(switched) != `{"config":{"key_name":"projects/p/k","type":"gcp"}}` {
			t.Fatalf("a switched arm must be sent whole with its discriminator, got %s", switched)
		}

		added, err := MarshalForPatch(model("k1", aws("arn:a", "us-east-1")), model("k1", nil))
		if err != nil {
			t.Fatal(err)
		}
		if string(added) != `{"config":{"kms_arn":"arn:a","region":"us-east-1","type":"aws"}}` {
			t.Fatalf("a block the prior lacked must be sent whole, got %s", added)
		}

		removed, err := MarshalForPatch(model("k1", nil), state)
		if err != nil {
			t.Fatal(err)
		}
		if string(removed) != `{"config":null}` {
			t.Fatalf("a removed block must be cleared with null, got %s", removed)
		}

		unchanged, err := MarshalForPatch(state, state)
		if err != nil {
			t.Fatal(err)
		}
		if string(unchanged) != `{}` {
			t.Fatalf("an unchanged object must patch as an empty body, got %s", unchanged)
		}

		withItems := model("k1", aws("arn:a", "us-east-1"))
		withItems.Extra = customfield.NewObjectListMust(ctx, []patchKeyConfig{*aws("arn:x", "r"), *aws("arn:y", "r")})
		moreItems := model("k1", aws("arn:a", "us-east-1"))
		moreItems.Extra = customfield.NewObjectListMust(ctx, []patchKeyConfig{*aws("arn:x", "r"), *aws("arn:z", "r")})
		listed, err := MarshalForPatch(moreItems, withItems)
		if err != nil {
			t.Fatal(err)
		}
		if string(listed) != `{"extra":[{"kms_arn":"arn:x","region":"r","type":"aws"},{"kms_arn":"arn:z","region":"r","type":"aws"}]}` {
			t.Fatalf("a changed list must be sent whole, unchanged union items included, got %s", listed)
		}
		listedFull, err := MarshalForUpdate(moreItems, withItems)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(listedFull), `"extra":[{"kms_arn":"arn:x","region":"r","type":"aws"},{"kms_arn":"arn:z","region":"r","type":"aws"}]`) {
			t.Fatalf("a full update after a patch must still send every list item, got %s", listedFull)
		}

		full, err := MarshalForUpdate(model("k2", aws("arn:a", "us-east-1")), state)
		if err != nil {
			t.Fatal(err)
		}
		if string(full) != `{"config":{"kms_arn":"arn:a","region":"us-east-1","type":"aws"},"geo":"us","name":"k2"}` {
			t.Fatalf("a full update must send the unchanged block, got %s", full)
		}
	}
}

// A required constant of the API is a hidden model field (`tfsdk:"-"`) whose
// `default` tag the encoder writes on create and on update; nothing reads it
// back, and on its own it does not make a patch body.
type constantAgent struct {
	ID   types.String `tfsdk:"id" json:"id,required"`
	Type string       `tfsdk:"-" json:"type" default:"agent"`
}

type constantHolder struct {
	Name    types.String   `tfsdk:"name" json:"name,required"`
	Type    string         `tfsdk:"-" json:"type" default:"job"`
	Retries int64          `tfsdk:"-" json:"retries" default:"3"`
	Strict  bool           `tfsdk:"-" json:"strict" default:"true"`
	Seed    string         `tfsdk:"-" json:"seed,create_only" default:"initial"`
	Agent   *constantAgent `tfsdk:"agent" json:"agent,optional"`
}

func TestConstantDefaultsAreSent(t *testing.T) {
	plan := constantHolder{
		Name:  types.StringValue("nightly"),
		Agent: &constantAgent{ID: types.StringValue("agent_1")},
	}

	created, err := Marshal(plan)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	for _, want := range []string{`"type":"job"`, `"retries":3`, `"strict":true`, `"seed":"initial"`, `"agent":{"id":"agent_1","type":"agent"}`} {
		if !strings.Contains(string(created), want) {
			t.Fatalf("create body must carry %s, got %s", want, created)
		}
	}

	prior := constantHolder{
		Name:  types.StringValue("weekly"),
		Agent: &constantAgent{ID: types.StringValue("agent_1")},
	}
	updated, err := MarshalForUpdate(plan, prior)
	if err != nil {
		t.Fatalf("MarshalForUpdate: %v", err)
	}
	for _, want := range []string{`"type":"job"`, `"agent":{"id":"agent_1","type":"agent"}`} {
		if !strings.Contains(string(updated), want) {
			t.Fatalf("update body must carry %s, got %s", want, updated)
		}
	}
	// A constant only the create body declares keeps out of updates.
	if strings.Contains(string(updated), `"seed"`) {
		t.Fatalf("update body must not carry a create-only constant, got %s", updated)
	}

	// A value the field does carry wins over its default.
	explicit, err := Marshal(constantHolder{Name: types.StringValue("n"), Type: "task"})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !strings.Contains(string(explicit), `"type":"task"`) {
		t.Fatalf("a set field must be sent as is, got %s", explicit)
	}

	// Constants alone are not a change: a patch of an unchanged object sends
	// nothing for it.
	patched, err := MarshalForPatch(prior, prior)
	if err != nil {
		t.Fatalf("MarshalForPatch: %v", err)
	}
	if strings.Contains(string(patched), `"agent"`) || strings.Contains(string(patched), `"type"`) {
		t.Fatalf("an unchanged patch must not carry constants, got %s", patched)
	}

	// The response's copy decodes into the hidden field and bothers nothing.
	var decoded constantHolder
	if err := Unmarshal([]byte(`{"name":"nightly","type":"job","agent":{"id":"agent_1","type":"agent"}}`), &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if decoded.Name.ValueString() != "nightly" || decoded.Agent == nil || decoded.Agent.ID.ValueString() != "agent_1" {
		t.Fatalf("decoded %+v", decoded)
	}
}

type takeoverNested struct {
	Label types.String `tfsdk:"label" json:"label,optional"`
}

// A create that may write to an object that already stores values sends null
// only for what clearable allows.
func TestTakeoverClearsWhatThePlanLeavesNull(t *testing.T) {
	tests := map[string]struct {
		plan any
		want string
	}{
		"a null optional value is cleared and a set one is sent": {
			struct {
				Name types.String `tfsdk:"name" json:"name,optional"`
				Note types.String `tfsdk:"note" json:"note,optional"`
			}{Name: types.StringValue("n"), Note: types.StringNull()},
			`{"name":"n","note":null}`,
		},
		"a null discriminator-only value is a plain null": {
			struct {
				Policy types.String `tfsdk:"policy" json:"policy,optional,discriminator_only"`
			}{Policy: types.StringNull()},
			`{"policy":null}`,
		},
		"a null optional list is cleared": {
			struct {
				Tags customfield.List[types.String] `tfsdk:"tags" json:"tags,optional"`
			}{Tags: customfield.NullList[types.String](ctx)},
			`{"tags":null}`,
		},
		"a null optional object is cleared": {
			struct {
				Window *takeoverNested `tfsdk:"window" json:"window,optional"`
			}{},
			`{"window":null}`,
		},
		"an empty required object clears its optional members": {
			struct {
				Settings *takeoverNested `tfsdk:"settings" json:"settings,required"`
			}{Settings: &takeoverNested{Label: types.StringNull()}},
			`{"settings":{"label":null}}`,
		},
		"a list item has nothing stored to clear": {
			struct {
				Rules *[]*takeoverNested `tfsdk:"rules" json:"rules,optional"`
			}{Rules: &[]*takeoverNested{{Label: types.StringNull()}}},
			`{"rules":[{}]}`,
		},
		"an unknown computed_optional value is left to the API": {
			struct {
				Mode types.String `tfsdk:"mode" json:"mode,computed_optional,discriminator_only"`
			}{Mode: types.StringUnknown()},
			`{}`,
		},
		"a null create-only value is left out": {
			struct {
				Region types.String `tfsdk:"region" json:"region,optional,create_only"`
			}{Region: types.StringNull()},
			`{}`,
		},
		"a null write-only value is left out": {
			struct {
				Token types.String `tfsdk:"token" json:"token,optional,write_only"`
			}{Token: types.StringNull()},
			`{}`,
		},
		"a null header parameter is no part of the body": {
			struct {
				Betas customfield.List[types.String] `tfsdk:"betas" header:"betas,optional"`
			}{Betas: customfield.NullList[types.String](ctx)},
			`{}`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := MarshalForTakeover(test.plan)

			if err != nil {
				t.Fatalf("MarshalForTakeover: %v", err)
			}
			if string(got) != test.want {
				t.Fatalf("expected %s, got %s", test.want, got)
			}
		})
	}
}

// Encoders are cached per type: a takeover must not change what a plain create
// of the same type sends afterwards.
func TestMarshalRootAfterTakeoverOmitsNull(t *testing.T) {
	plan := takeoverNested{Label: types.StringNull()}
	if _, err := MarshalForTakeover(plan); err != nil {
		t.Fatalf("MarshalForTakeover: %v", err)
	}

	got, err := MarshalRoot(plan)

	if err != nil {
		t.Fatalf("MarshalRoot: %v", err)
	}
	if string(got) != `{}` {
		t.Fatalf("expected {}, got %s", got)
	}
}
