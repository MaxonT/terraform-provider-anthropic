// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Includes modified code from terraform-provider-cloudflare, Copyright 2026 Cloudflare, Apache-2.0.

package apijson

import (
	"bytes"
	"context"
	stdjson "encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

var explicitJsonNull = []byte("null")

// If we want to set a literal key value into JSON using sjson, we need to make sure it doesn't have
// special characters that sjson interprets as a path.
var EscapeSJSONKey = strings.NewReplacer("\\", "\\\\", "|", "\\|", "#", "\\#", "@", "\\@", "*", "\\*", ".", "\\.", ":", "\\:", "?", "\\?").Replace

// NoPrior is the state a CustomMarshaler receives in an update body when its
// value has no prior of its own to diff against: an item of a list, which is
// sent whole. The value still marshals for update (create-only fields left
// out, update-only fields and secrets sent), against an empty prior.
type NoPrior struct{}

// CustomMarshaler allows types to override their JSON encoding behavior while supporting
// plan/state diffing for Terraform operations. This is checked before standard encoding.
type CustomMarshaler interface {
	MarshalJSONWithState(plan any, state any) ([]byte, error)
}

// Marshals the given data to a JSON string.
// For null values, omits the property entirely.
func Marshal(value any) ([]byte, error) {
	e := &encoder{dateFormat: time.RFC3339}
	return e.marshal(value, value)
}

// Marshals the given plan data to a JSON string.
// For null values, omits the property unless the corresponding state value was set.
func MarshalForUpdate(plan any, state any) ([]byte, error) {
	e := &encoder{root: true, forUpdate: true, dateFormat: time.RFC3339}
	return e.marshal(plan, state)
}

// Marshals the given plan data to a JSON string.
// Only serializes properties that changed from the state.
// https://datatracker.ietf.org/doc/html/rfc7386
func MarshalForPatch(plan any, state any) ([]byte, error) {
	e := &encoder{root: true, forUpdate: true, dateFormat: time.RFC3339, patch: true}
	return e.marshal(plan, state)
}

func MarshalRoot(value any) ([]byte, error) {
	e := &encoder{root: true, dateFormat: time.RFC3339}
	return e.marshal(value, value)
}

// Marshals a create body for an object that may already exist and store values.
// A null optional property is sent as an explicit null, so that the API clears
// what it stores and the object matches the plan.
func MarshalForTakeover(value any) ([]byte, error) {
	e := &encoder{root: true, dateFormat: time.RFC3339, takeover: true}
	return e.marshal(value, value)
}

type encoder struct {
	dateFormat string
	root       bool
	// patch is set when marshalling a patch body, which leaves out what state
	// already holds. Like forUpdate it is part of the cache key, so an encoder
	// that needs another value builds from a copy.
	patch bool
	// forUpdate is set when marshalling an update/patch body (diffing plan
	// against state); create-only fields are omitted in this mode. It never
	// changes after construction: built encoder funcs are cached process-wide
	// under a key that includes it and capture it at build time, so a
	// per-call toggle would poison the cache for other encoders.
	forUpdate bool
	// unpaired is set while building the encoder for list items. A list item
	// has no prior state of its own (the item encoder receives the plan
	// twice), so nothing beneath it can be judged unchanged. Like patch, it
	// is fixed at build time and part of the cache key.
	unpaired bool
	// takeover is set when marshalling a create body that clears what the plan
	// leaves null (see MarshalForTakeover). Like patch, it is fixed at build
	// time and part of the cache key.
	takeover bool
}

type encoderFunc func(plan reflect.Value, state reflect.Value) ([]byte, error)

type encoderField struct {
	tag parsedStructTag
	fn  encoderFunc
	idx []int
	// constant is the JSON to write when the field carries no value of its
	// own: its `default` tag, typed by the field (see defaultStructTag).
	constant []byte
}

type encoderEntry struct {
	reflect.Type
	dateFormat string
	root       bool
	patch      bool
	forUpdate  bool
	unpaired   bool
	takeover   bool
}

func errorFromDiagnostics(diags diag.Diagnostics) error {
	if diags == nil {
		return nil
	}
	messages := []string{}
	for _, err := range diags {
		messages = append(messages, err.Summary())
		messages = append(messages, err.Detail())
	}
	return errors.New(strings.Join(messages, " "))
}

func (e *encoder) marshal(plan any, state any) ([]byte, error) {
	planVal := reflect.ValueOf(plan)
	stateVal := reflect.ValueOf(state)
	if !planVal.IsValid() {
		return nil, nil
	}
	if !stateVal.IsValid() {
		return nil, nil
	}
	typ := planVal.Type()
	enc := e.typeEncoder(typ)
	return enc(planVal, stateVal)
}

func (e *encoder) newTypeEncoder(t reflect.Type) encoderFunc {
	forUpdate := e.forUpdate // fixed for this encoder; see the field doc
	unpaired := e.unpaired   // fixed for this encoder; see the field doc
	patch := e.patch         // fixed for this encoder; see the field doc
	// Capture root first: e.root is set to false below, before the switch
	// dispatches to newStructTypeEncoder.
	isRoot := e.root

	// Check if type implements CustomMarshaler interface
	customMarshalerType := reflect.TypeOf((*CustomMarshaler)(nil)).Elem()
	if t.Implements(customMarshalerType) {
		return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
			if !plan.IsValid() || (plan.Kind() == reflect.Ptr && plan.IsNil()) {
				// A union block removed from the configuration is cleared on
				// update with an explicit null, as any other removed object is
				// (the pointer encoder below); left out of the body, the server
				// would keep it. A list item has no prior to clear (unpaired).
				if forUpdate && !unpaired && state.IsValid() && state.Kind() == reflect.Ptr && !state.IsNil() {
					return explicitJsonNull, nil
				}
				return nil, nil
			}
			marshaler := plan.Interface().(CustomMarshaler)
			// A patch body leaves out a union equal to its prior state, like an
			// unchanged list or map. List items are built with patch off, so they
			// always reach the marshaler.
			if patch && state.IsValid() && reflect.DeepEqual(plan.Interface(), state.Interface()) {
				return nil, nil
			}
			// Only a real update carries prior state. On create (and any full
			// marshal) MarshalRoot passes the plan as its own state, so hand the
			// custom marshaler NO prior — otherwise it diffs the plan against
			// itself as an "update" and drops create-only fields. A list item
			// in an update body has no prior of its own (see unpaired) and says
			// so with NoPrior: the marshaler still builds an update body, with
			// every secret in it, against an empty prior.
			var stateVal any
			if forUpdate {
				if unpaired || !state.IsValid() {
					stateVal = NoPrior{}
				} else {
					stateVal = state.Interface() // a typed nil when the prior lacks the block
				}
			}
			return marshaler.MarshalJSONWithState(plan.Interface(), stateVal)
		}
	}

	if t.ConvertibleTo(reflect.TypeOf(time.Time{})) {
		return e.newTimeTypeEncoder()
	}
	if t != reflect.TypeOf(jsontypes.Normalized{}) && !t.Implements(reflect.TypeOf((*customfield.NormalizedStringValuable)(nil)).Elem()) && t.ConvertibleTo(reflect.TypeOf(timetypes.RFC3339{})) {
		return e.newCustomTimeTypeEncoder()
	}
	if t == reflect.TypeOf((*big.Float)(nil)) {
		return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
			return []byte(plan.Interface().(*big.Float).Text('g', 10)), nil
		}
	}

	e.root = false
	switch t.Kind() {
	case reflect.Pointer:
		inner := t.Elem()

		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			// if we end up accessing missing fields/properties, we might end up with an invalid
			// reflect value. In that case, we just initialize it to a nil pointer of that type.
			if !s.IsValid() {
				s = reflect.Zero(reflect.PointerTo(inner))
			}
			if !p.IsValid() {
				p = reflect.Zero(reflect.PointerTo(inner))
			}
			// if state and plan are both nil, then don't marshal the field
			if s.IsNil() && p.IsNil() {
				return nil, nil
			}

			// if plan is nil but state isn't, then marshal the field as an explicit null
			if !s.IsNil() && p.IsNil() {
				return explicitJsonNull, nil
			}

			enc := *e

			// If state is nil, then there is no value to unset. We still have to pass some value in for state, so
			// we pass in the plan value so it marshals as-is.
			if s.IsNil() {
				s = reflect.New(p.Type().Elem())

				// If we're patching, then we force serializing the plan as a non-patch. Otherwise, if the plan is the
				// zero value of the inner type, then it wouldn't be included (because we are setting a zero value
				// state above) when it should be.
				enc.patch = false
			}

			innerEncoder := enc.typeEncoder(inner)
			return innerEncoder(p.Elem(), s.Elem())
		}
	case reflect.Struct:
		attrType := reflect.TypeOf((*attr.Value)(nil)).Elem()
		if t.Implements(attrType) {
			return e.newTerraformTypeEncoder(t)
		}
		return e.newStructTypeEncoder(t, isRoot)
	case reflect.Array:
		fallthrough
	case reflect.Slice:
		return e.newArrayTypeEncoder(t)
	case reflect.Map:
		return e.newMapEncoder(t)
	case reflect.Interface:
		return e.newInterfaceEncoder()
	default:
		return e.newPrimitiveTypeEncoder(t)
	}
}

func (e *encoder) newPrimitiveTypeEncoder(t reflect.Type) encoderFunc {
	switch t.Kind() {
	// Note that we could use `gjson` to encode these types but it would complicate our
	// code more and this current code shouldn't cause any issues
	case reflect.String:
		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			if e.patch && s.IsValid() && p.String() == s.String() {
				return nil, nil
			}
			return stdjson.Marshal(p.String())
		}
	case reflect.Bool:
		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			if e.patch && s.IsValid() && p.Bool() == s.Bool() {
				return nil, nil
			}
			if p.Bool() {
				return []byte("true"), nil
			}
			return []byte("false"), nil
		}
	case reflect.Int, reflect.Int16, reflect.Int32, reflect.Int64:
		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			if e.patch && s.IsValid() && p.Int() == s.Int() {
				return nil, nil
			}
			return []byte(strconv.FormatInt(p.Int(), 10)), nil
		}
	case reflect.Uint, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			if e.patch && s.IsValid() && p.Uint() == s.Uint() {
				return nil, nil
			}
			return []byte(strconv.FormatUint(p.Uint(), 10)), nil
		}
	case reflect.Float32:
		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			if e.patch && s.IsValid() && p.Float() == s.Float() {
				return nil, nil
			}
			return []byte(strconv.FormatFloat(p.Float(), 'f', -1, 32)), nil
		}
	case reflect.Float64:
		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			if e.patch && s.IsValid() && p.Float() == s.Float() {
				return nil, nil
			}
			return []byte(strconv.FormatFloat(p.Float(), 'f', -1, 64)), nil
		}
	default:
		return func(p reflect.Value, s reflect.Value) ([]byte, error) {
			return nil, fmt.Errorf("unknown type received at primitive encoder: %s", t.String())
		}
	}
}

func (e *encoder) newArrayTypeEncoder(t reflect.Type) encoderFunc {
	// patch behavior for arrays is that the whole thing gets encoded if there are any updates within it, so
	// we set patch to false for the inner encoder.
	arrayPatch := e.patch
	item := *e
	item.patch = false
	// Items are encoded against themselves (see unpaired).
	item.unpaired = true

	itemEncoder := item.typeEncoder(t.Elem())

	return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
		stateNil := !state.IsValid() || state.IsNil()
		planNil := !plan.IsValid() || plan.IsNil()
		if stateNil && planNil {
			return nil, nil
		} else if planNil {
			return explicitJsonNull, nil
		} else if !stateNil && arrayPatch && reflect.DeepEqual(plan.Interface(), state.Interface()) {
			// if they are equal, then omit the whole array from the output
			return nil, nil
		}

		json := []byte("[]")
		for i := 0; i < plan.Len(); i++ {
			planItem := plan.Index(i)

			var value, err = itemEncoder(planItem, planItem)

			if err != nil {
				return nil, err
			}
			if value == nil {
				// Assume that empty items should be inserted as `null` so that the output array
				// will be the same length as the input array
				value = explicitJsonNull
			}
			json, err = sjson.SetRawBytes(json, "-1", value)
			if err != nil {
				return nil, err
			}
		}

		return json, nil
	}
}

type terraformUnwrappingFunc func(val attr.Value) (any, diag.Diagnostics)

func (e *encoder) terraformUnwrappedEncoder(underlyingType reflect.Type, unwrap terraformUnwrappingFunc) encoderFunc {
	enc := e.typeEncoder(underlyingType)
	return e.handleNullAndUndefined(func(plan attr.Value, state attr.Value) ([]byte, error) {
		var unwrappedPlan, unwrappedState any
		var diags diag.Diagnostics
		if plan != nil {
			unwrappedPlan, diags = unwrap(plan)
			if diags.HasError() {
				return nil, errorFromDiagnostics(diags)
			}
		}

		if state != nil {
			unwrappedState, diags = unwrap(state)
			if diags.HasError() {
				return nil, errorFromDiagnostics(diags)
			}
		}
		return enc(reflect.ValueOf(unwrappedPlan), reflect.ValueOf(unwrappedState))
	})
}

func (e *encoder) terraformUnwrappedDynamicEncoder(unwrap terraformUnwrappingFunc) encoderFunc {
	return e.handleNullAndUndefined(func(plan attr.Value, state attr.Value) ([]byte, error) {
		var unwrappedPlan, unwrappedState any
		var diags diag.Diagnostics
		if plan != nil {
			unwrappedPlan, diags = unwrap(plan)
			if diags.HasError() {
				return nil, errorFromDiagnostics(diags)
			}
		}
		if state != nil {
			unwrappedState, diags = unwrap(state)
			if diags.HasError() {
				return nil, errorFromDiagnostics(diags)
			}
		}
		enc := e.typeEncoder(reflect.TypeOf(unwrappedPlan))
		return enc(reflect.ValueOf(unwrappedPlan), reflect.ValueOf(unwrappedState))
	})
}

func (e encoder) handleNullAndUndefined(innerFunc func(attr.Value, attr.Value) ([]byte, error)) encoderFunc {
	return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
		var tfPlan attr.Value
		var tfState attr.Value
		if plan.IsValid() {
			tfPlan = plan.Interface().(attr.Value)
		}
		if state.IsValid() {
			tfState = state.Interface().(attr.Value)
		}
		planNull := !plan.IsValid() || tfPlan.IsNull()
		stateNull := !state.IsValid() || tfState.IsNull()
		planUnknown := plan.IsValid() && tfPlan.IsUnknown()
		stateUnknown := state.IsValid() && tfState.IsUnknown()

		if stateNull && planNull {
			return nil, nil
		} else if planNull {
			// A removed patch-bag map on update: a bare null is rejected by
			// these APIs and an empty object is a no-op, so clear it by nulling
			// every key state still holds. Non-map values still send null.
			if e.forUpdate && !stateNull && !stateUnknown {
				if cleared, ok := clearPatchBagKeys(tfState); ok {
					return cleared, nil
				}
			}
			return explicitJsonNull, nil
		} else if planUnknown {
			return nil, nil
		} else if e.patch && !stateNull && !stateUnknown && tfPlan.Equal(tfState) {
			return nil, nil
		} else {
			return innerFunc(tfPlan, tfState)
		}
	}
}

// clearPatchBagKeys renders a scalar state map as {"k1":null,"k2":null,...} —
// the only body that clears a patch-bag map (metadata etc.), since these APIs
// reject a bare null and treat {} as a no-op. An empty state map has nothing
// to clear, so it renders as "omit" (nil, true). Reports ok=false for anything
// that is not a scalar-valued map so those still send null: nested-object
// maps are structured attributes, not key bags, and clear wholesale.
func clearPatchBagKeys(state attr.Value) ([]byte, bool) {
	if _, isObjectMap := state.(customfield.NestedObjectMapLike); isObjectMap {
		return nil, false
	}
	m, ok := state.(basetypes.MapValuable)
	if !ok {
		return nil, false
	}
	mv, diags := m.ToMapValue(context.Background())
	if diags.HasError() {
		return nil, false
	}
	if len(mv.Elements()) == 0 {
		return nil, true
	}
	keys := make([]string, 0, len(mv.Elements()))
	for k := range mv.Elements() {
		keys = append(keys, k)
	}
	sort.Strings(keys) // deterministic body; map order would shuffle every request
	out := []byte("{}")
	for _, k := range keys {
		var err error
		out, err = sjson.SetBytes(out, EscapeSJSONKey(k), nil)
		if err != nil {
			return nil, false
		}
	}
	return out, true
}

// safeCollectionElements safely extracts elements from List, Tuple, or Set values
// This prevents panics when plan and state have different collection types
func UnwrapTerraformAttrValue(ctx context.Context, value attr.Value) (out any, diags diag.Diagnostics) {
	if value == nil {
		return nil, diags
	}

	switch val := value.(type) {
	case basetypes.DynamicValuable:
		v, d := val.ToDynamicValue(ctx)
		o, ds := UnwrapTerraformAttrValue(ctx, v.UnderlyingValue())
		d.Append(ds...)
		return o, d
	case basetypes.BoolValuable:
		v, d := val.ToBoolValue(ctx)
		return v.ValueBoolPointer(), d
	case basetypes.Int32Valuable:
		v, d := val.ToInt32Value(ctx)
		return v.ValueInt32Pointer(), d
	case basetypes.Int64Valuable:
		v, d := val.ToInt64Value(ctx)
		return v.ValueInt64Pointer(), d
	case basetypes.Float32Valuable:
		v, d := val.ToFloat32Value(ctx)
		return v.ValueFloat32Pointer(), d
	case basetypes.Float64Valuable:
		v, d := val.ToFloat64Value(ctx)
		return v.ValueFloat64Pointer(), d
	case basetypes.NumberValue:
		v, d := val.ToNumberValue(ctx)
		return v.ValueBigFloat(), d
	case basetypes.StringValue:
		v, d := val.ToStringValue(ctx)
		return v.ValueStringPointer(), d
	case customfield.NormalizedStringValuable:
		v, d := val.ToStringValue(ctx)
		return v.ValueStringPointer(), d
	case basetypes.TupleValue:
		return val.Elements(), nil
	case basetypes.ListValuable:
		v, d := val.ToListValue(ctx)
		return v.Elements(), d
	case basetypes.SetValuable:
		v, d := val.ToSetValue(ctx)
		return v.Elements(), d
	case basetypes.MapValuable:
		v, d := val.ToMapValue(ctx)
		return v.Elements(), d
	case basetypes.ObjectValuable:
		v, d := val.ToObjectValue(ctx)
		return v.Attributes(), d
	default:
		diags.AddError("unknown type received at unwrap terraform encoder", fmt.Sprintf("received: %s", value.Type(context.TODO())))
		return nil, diags
	}
}

func (e encoder) newTerraformTypeEncoder(t reflect.Type) encoderFunc {
	ctx := context.TODO()

	// Note that we use pointers for primitives so that we can distinguish between a zero and omitted value.
	if t == reflect.TypeOf(basetypes.BoolValue{}) {
		return e.terraformUnwrappedEncoder(reflect.PointerTo(reflect.TypeOf(true)), func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.Int64Value{}) {
		return e.terraformUnwrappedEncoder(reflect.PointerTo(reflect.TypeOf(int64(0))), func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.Float64Value{}) {
		return e.terraformUnwrappedEncoder(reflect.PointerTo(reflect.TypeOf(float64(0))), func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.NumberValue{}) {
		return e.terraformUnwrappedEncoder(reflect.TypeOf(big.NewFloat(0)), func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.StringValue{}) {
		return e.terraformUnwrappedEncoder(reflect.PointerTo(reflect.TypeOf("")), func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(timetypes.RFC3339{}) {
		return e.terraformUnwrappedEncoder(reflect.TypeOf(time.Time{}), func(value attr.Value) (any, diag.Diagnostics) {
			return value.(timetypes.RFC3339).ValueRFC3339Time()
		})
	} else if t.Implements(reflect.TypeOf((*customfield.NormalizedStringValuable)(nil)).Elem()) {
		// Sent as written; normalization only decides equality on read.
		return e.terraformUnwrappedEncoder(reflect.PointerTo(reflect.TypeOf("")), func(value attr.Value) (any, diag.Diagnostics) {
			v, d := value.(customfield.NormalizedStringValuable).ToStringValue(ctx)
			return v.ValueStringPointer(), d
		})
	} else if t == reflect.TypeOf(basetypes.ListValue{}) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.TupleValue{}) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.SetValue{}) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.MapValue{}) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t == reflect.TypeOf(basetypes.ObjectValue{}) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return UnwrapTerraformAttrValue(ctx, value)
		})
	} else if t.Implements(reflect.TypeOf((*basetypes.DynamicValuable)(nil)).Elem()) {
		return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
			tfPlan, _ := plan.Interface().(basetypes.DynamicValuable).ToDynamicValue(ctx)
			tfState, _ := state.Interface().(basetypes.DynamicValuable).ToDynamicValue(ctx)

			planNull := tfPlan.IsNull() || tfPlan.IsUnderlyingValueNull()
			stateMissing := tfState.IsNull() || tfState.IsUnderlyingValueNull() || tfState.IsUnderlyingValueNull() || tfState.IsUnderlyingValueUnknown()
			if stateMissing && planNull {
				return nil, nil
			} else if planNull {
				return explicitJsonNull, nil
			} else if tfPlan.IsUnknown() || tfPlan.IsUnderlyingValueUnknown() {
				return nil, nil
			} else {
				unwrappedPlan := tfPlan.UnderlyingValue()
				unwrappedState := tfState.UnderlyingValue()
				enc := e.typeEncoder(reflect.TypeOf(unwrappedPlan))
				return enc(reflect.ValueOf(unwrappedPlan), reflect.ValueOf(unwrappedState))
			}
		}
	} else if t.Implements(reflect.TypeOf((*customfield.NestedObjectLike)(nil)).Elem()) {
		structType := reflect.PointerTo(t.Field(0).Type)
		return e.terraformUnwrappedEncoder(structType, func(value attr.Value) (any, diag.Diagnostics) {
			return value.(customfield.NestedObjectLike).ValueAny(ctx)
		})
	} else if t.Implements(reflect.TypeOf((*customfield.NestedObjectListLike)(nil)).Elem()) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return value.(customfield.NestedObjectListLike).AsStructSlice(ctx)
		})
	} else if t.Implements(reflect.TypeOf((*customfield.ListLike)(nil)).Elem()) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return value.(customfield.ListLike).ValueAttr(ctx)
		})
	} else if t.Implements(reflect.TypeOf((*customfield.NestedObjectMapLike)(nil)).Elem()) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return value.(customfield.NestedObjectMapLike).AsStructMap(ctx)
		})
	} else if t.Implements(reflect.TypeOf((*customfield.MapLike)(nil)).Elem()) {
		return e.terraformUnwrappedDynamicEncoder(func(value attr.Value) (any, diag.Diagnostics) {
			return value.(customfield.MapLike).ValueAttr(ctx)
		})
	} else if t == reflect.TypeOf(jsontypes.Normalized{}) {
		return e.handleNullAndUndefined(func(plan attr.Value, state attr.Value) ([]byte, error) {
			return []byte(plan.(jsontypes.Normalized).ValueString()), nil
		})
	}

	return func(plan reflect.Value, state reflect.Value) (json []byte, err error) {
		return nil, fmt.Errorf("unknown type received at terraform encoder: %s", t.String())
	}
}

func (e *encoder) newStructTypeEncoder(t reflect.Type, isRoot bool) encoderFunc {
	forUpdate := e.forUpdate // fixed for this encoder; see the field doc
	unpaired := e.unpaired   // fixed for this encoder; see the field doc
	// A list is sent whole, so its items have nothing stored to clear.
	clearsNull := e.takeover && !unpaired
	encoderFields := []encoderField{}
	extraEncoder := (*encoderField)(nil)

	// This helper allows us to recursively collect field encoders into a flat
	// array. The parameter `index` keeps track of the access patterns necessary
	// to get to some field.
	var collectEncoderFields func(r reflect.Type, index []int)
	collectEncoderFields = func(r reflect.Type, index []int) {
		for i := 0; i < r.NumField(); i++ {
			idx := append(index, i)
			field := t.FieldByIndex(idx)
			if !field.IsExported() {
				continue
			}
			// If this is an embedded struct, traverse one level deeper to extract
			// the field and get their encoders as well.
			if field.Anonymous {
				collectEncoderFields(field.Type, idx)
				continue
			}
			// If json tag is not present, then we skip, which is intentionally
			// different behavior from the stdlib.
			ptag, ok := parseJSONStructTag(field)
			if !ok {
				continue
			}
			// We only want to support unexported field if they're tagged with
			// `extras` because that field shouldn't be part of the public API. We
			// also want to only keep the top level extras
			if ptag.extras && len(index) == 0 {
				extraEncoder = &encoderField{ptag, e.typeEncoder(field.Type.Elem()), idx, nil}
				continue
			}
			if ptag.name == "-" {
				continue
			}
			// Computed fields come from the server
			if ptag.computed && !ptag.forceEncode {
				continue
			}
			// Create-only fields are accepted only on create; never send them
			// in an update/patch body (the API rejects them there). Update-only
			// fields are the mirror image.
			if ptag.createOnly && forUpdate {
				continue
			}
			if ptag.updateOnly && !forUpdate {
				continue
			}

			dateFormat, ok := parseFormatStructTag(field)
			oldFormat := e.dateFormat
			if ok {
				switch dateFormat {
				case "date-time":
					e.dateFormat = time.RFC3339
				case "date":
					e.dateFormat = "2006-01-02"
				}
			}
			var constant []byte
			if raw, ok := parseDefaultStructTag(field); ok {
				constant = defaultJSON(field.Type, raw)
			}
			fn := e.typeEncoder(field.Type)
			if ptag.replacedWhole && forUpdate {
				fn = e.newReplacedWholeEncoder(field.Type)
			}
			encoderFields = append(encoderFields, encoderField{ptag, fn, idx, constant})
			e.dateFormat = oldFormat
		}
	}
	collectEncoderFields(t, []int{})

	// Ensure deterministic output by sorting by lexicographic order
	sort.Slice(encoderFields, func(i, j int) bool {
		return encoderFields[i].tag.name < encoderFields[j].tag.name
	})

	return func(plan reflect.Value, state reflect.Value) (json []byte, err error) {
		json = []byte("{}")

		someFieldsSet := false
		for _, ef := range encoderFields {
			planField := plan.FieldByIndex(ef.idx)
			stateField, err := state.FieldByIndexErr(ef.idx)
			if err != nil {
				stateField = planField
			}

			planFieldUnknown := false
			if planField.IsValid() {
				attrType := reflect.TypeOf((*attr.Value)(nil)).Elem()
				if planField.Type().Implements(attrType) {
					planFieldUnknown = planField.Interface().(attr.Value).IsUnknown()
				}
			}

			if planFieldUnknown && ef.tag.encodeStateValueWhenPlanUnknown && stateField.IsValid() {
				planField = stateField
			}
			// A secret is re-sent on update only when it changed: replaying an
			// unchanged credential on an unrelated edit would clobber a token
			// the server has rotated since it was written. Inside a list item
			// there is no prior value to compare with, and the list is sent
			// whole, so the secret is always sent there.
			if forUpdate && !unpaired && (ef.tag.sensitive || ef.tag.writeOnly) && unchangedAttr(planField, stateField) {
				continue
			}
			// A field with a `default` and no value of its own sends the
			// default: a constant of the API, on create and update alike. It is
			// nothing the user set, so on its own it does not make a patch
			// body worth sending.
			if ef.constant != nil && !hasValue(planField) {
				json, err = sjson.SetRawBytes(json, EscapeSJSONKey(ef.tag.name), ef.constant)
				if err != nil {
					return nil, err
				}
				continue
			}
			encoded, err := ef.fn(planField, stateField)
			if err != nil {
				return nil, err
			}
			if encoded == nil && clearsNull && clearable(ef.tag) {
				encoded = explicitJsonNull
			}
			if encoded == nil {
				continue
			}
			if ef.tag.discriminatorOnly != "" && string(encoded) != "null" {
				// A discriminator-only union travels as {"<key>": <value>}; a
				// cleared value must stay a plain null, never {"<key>": null}.
				encoded, err = sjson.SetRawBytes([]byte("{}"), EscapeSJSONKey(ef.tag.discriminatorOnly), encoded)
				if err != nil {
					return nil, err
				}
			}
			if ef.tag.bareConstant != "" {
				if items := gjson.ParseBytes(encoded).Array(); len(items) == 1 && items[0].Str == ef.tag.bareConstant {
					encoded = []byte(items[0].Raw)
				}
			}
			someFieldsSet = true
			json, err = sjson.SetRawBytes(json, EscapeSJSONKey(ef.tag.name), encoded)
			if err != nil {
				return nil, err
			}
		}

		if !someFieldsSet && e.patch {
			// At the root level, return an empty object rather than nil so the
			// caller always has a valid JSON body to send. This matters when all
			// serializable fields are either unchanged (omitted by patch diffing)
			// or computed_optional unknowns (omitted by handleNullAndUndefined).
			// Returning nil here would produce an empty request body which most
			// APIs reject with 400. Nested sub-objects still return nil so they
			// are omitted from the parent object as expected.
			if isRoot {
				return []byte("{}"), nil
			}
			return nil, nil
		}

		if extraEncoder != nil {
			json, err = e.encodeMapEntries(json, plan.FieldByIndex(extraEncoder.idx), state.FieldByIndex(extraEncoder.idx))
			if err != nil {
				return nil, err
			}
		}
		return
	}
}

func (e *encoder) newTimeTypeEncoder() encoderFunc {
	format := e.dateFormat
	return func(value reflect.Value, state reflect.Value) (json []byte, err error) {
		return []byte(`"` + value.Convert(reflect.TypeOf(time.Time{})).Interface().(time.Time).Format(format) + `"`), nil
	}
}

func (e *encoder) newCustomTimeTypeEncoder() encoderFunc {
	format := e.dateFormat
	return e.handleNullAndUndefined(func(value attr.Value, state attr.Value) (json []byte, err error) {
		val, errs := value.(timetypes.RFC3339).ValueRFC3339Time()
		if errs != nil {
			return nil, errorFromDiagnostics(errs)
		}
		return stdjson.Marshal(val.Format(format))
	})
}

func (e encoder) newInterfaceEncoder() encoderFunc {
	return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
		plan = plan.Elem()
		state = state.Elem()
		if !plan.IsValid() {
			return nil, nil
		}
		if !state.IsValid() {
			return nil, nil
		}
		return e.typeEncoder(plan.Type())(plan, state)
	}
}

func encodeKey(key reflect.Value, keyEncoder encoderFunc) (string, error) {
	if key.Type().Kind() == reflect.String {
		return key.String(), nil
	}

	encodedKeyBytes, err := keyEncoder(key, key)
	if err != nil {
		return "", err
	}

	return string(encodedKeyBytes), nil
}

// Given a []byte of json (may either be an empty object or an object that already contains entries)
// encode all of the entries in the map to the json byte array.
func (e *encoder) encodeMapEntries(json []byte, plan reflect.Value, state reflect.Value) ([]byte, error) {
	type mapPair struct {
		key   []byte
		plan  reflect.Value
		state reflect.Value
	}

	pairKeys := map[string]bool{}
	pairs := []mapPair{}
	keyEncoder := e.typeEncoder(plan.Type().Key())

	iter := plan.MapRange()
	for iter.Next() {
		encodedKeyString, err := encodeKey(iter.Key(), keyEncoder)
		if err != nil {
			return nil, err
		}

		pairKeys[encodedKeyString] = true
		encodedKey := []byte(encodedKeyString)
		pairs = append(pairs, mapPair{key: encodedKey, plan: iter.Value(), state: state.MapIndex(iter.Key())})
	}

	// A patch-bag map (metadata etc.) keeps a key that a request omits, in a
	// JSON merge-patch and in a full-body update alike, so a key that state
	// holds and the plan doesn't is sent as null. A `replaced_whole` map has no
	// such keys: newReplacedWholeEncoder passes the plan as the state too.
	if e.patch || e.forUpdate {
		iter = state.MapRange()
		for iter.Next() {
			encodedKeyString, err := encodeKey(iter.Key(), keyEncoder)
			if err != nil {
				return nil, err
			}

			if _, ok := pairKeys[encodedKeyString]; ok {
				// We already handled this key when iterating over the plan's keys.
				continue
			}

			pairKeys[encodedKeyString] = true
			encodedKey := []byte(encodedKeyString)
			pairs = append(pairs, mapPair{key: encodedKey, plan: plan.MapIndex(iter.Key()), state: iter.Value()})
		}
	}

	// Ensure deterministic output
	sort.Slice(pairs, func(i, j int) bool {
		return bytes.Compare(pairs[i].key, pairs[j].key) < 0
	})

	for _, pair := range pairs {
		var encodedValue []byte
		var err error

		if pair.plan.IsValid() && pair.state.IsValid() {
			if e.patch && reflect.DeepEqual(pair.plan.Interface(), pair.state.Interface()) {
				// We are patching and this key's value didn't change so we can omit it.
				continue
			}
			elementEncoder := e.typeEncoder(plan.Type().Elem())
			encodedValue, err = elementEncoder(pair.plan, pair.state)
		} else if pair.plan.IsValid() {
			// This key exists in the plan but not in the state: the server has
			// never seen the entry, so it marshals as a create — in full, with
			// its secrets and create-only fields (update semantics would drop
			// them: plan==plan reads as "unchanged"). A separate create-mode
			// encoder does it; e's own flags are left alone (see forUpdate).
			fresh := &encoder{dateFormat: e.dateFormat}
			elementEncoder := fresh.typeEncoder(plan.Type().Elem())
			encodedValue, err = elementEncoder(pair.plan, pair.plan)
		} else {
			// This key exists in the state, but not the plan, so we should delete it by sending null (see below).
			encodedValue = nil
		}
		if err != nil {
			return nil, err
		}
		if encodedValue == nil {
			// encode a nil for the property rather than omitting the key entirely
			encodedValue = explicitJsonNull
		}
		json, err = sjson.SetRawBytes(json, EscapeSJSONKey(string(pair.key)), encodedValue)
		if err != nil {
			return nil, err
		}
	}

	return json, nil
}

func (e *encoder) newMapEncoder(_ reflect.Type) encoderFunc {
	forUpdate := e.forUpdate // fixed for this encoder; see the field doc
	patch := e.patch
	return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
		stateNil := !state.IsValid() || state.IsNil()
		planNil := !plan.IsValid() || plan.IsNil()
		if stateNil && planNil {
			return nil, nil
		} else if planNil {
			// A whole-attribute removal on update: the map is a patch bag,
			// so a bare null is rejected (400) and an empty {} is a no-op.
			// The only way to clear it is to null every key that state
			// still holds — the same delete-nulls encodeMapEntries emits for
			// state-only keys.
			if forUpdate && !stateNil {
				if state.Len() == 0 {
					return nil, nil // nothing held, nothing to clear
				}
				return e.encodeMapEntries([]byte("{}"), reflect.MakeMap(state.Type()), state)
			}
			return explicitJsonNull, nil
		} else if patch && !stateNil && reflect.DeepEqual(plan.Interface(), state.Interface()) {
			return nil, nil
		} else if state.Kind() != plan.Kind() {
			whole := *e
			whole.patch = false
			return whole.encodeMapEntries([]byte("{}"), plan, plan)
		}

		return e.encodeMapEntries([]byte("{}"), plan, state)
	}
}

// newReplacedWholeEncoder encodes a `replaced_whole` map in an update: the
// planned keys and no null, or {} when the attribute is removed. A patch body
// has the whole map or, if nothing changed, none of it.
func (e *encoder) newReplacedWholeEncoder(t reflect.Type) encoderFunc {
	patch := e.patch
	whole := *e
	whole.patch = false
	enc := whole.typeEncoder(t)
	return func(plan reflect.Value, state reflect.Value) ([]byte, error) {
		if patch && unchangedAttr(plan, state) {
			return nil, nil
		}
		if hasValue(plan) {
			return enc(plan, plan)
		}
		held, _ := state.Interface().(basetypes.MapValuable).ToMapValue(context.Background())
		if plan.Interface().(attr.Value).IsNull() && len(held.Elements()) > 0 {
			return []byte("{}"), nil
		}
		return nil, nil
	}
}

// clearable reports whether a takeover sends null for a field the plan leaves
// null: an optional one. The API accepts a create-only value only when it creates
// the object, and no read or import shows what clearing a write-only value loses.
func clearable(tag parsedStructTag) bool {
	return tag.optional && !tag.createOnly && !tag.writeOnly
}

// unchangedAttr reports whether plan and state hold the same known framework
// value (both fields must be attr.Values; anything else counts as changed).
func unchangedAttr(plan reflect.Value, state reflect.Value) bool {
	if !plan.IsValid() || !state.IsValid() {
		return false
	}
	pv, ok := plan.Interface().(attr.Value)
	if !ok {
		return false
	}
	sv, ok := state.Interface().(attr.Value)
	if !ok {
		return false
	}
	return !pv.IsUnknown() && !pv.IsNull() && pv.Equal(sv)
}

// defaultJSON renders a `default` tag value as JSON for the field's type:
// quoted for strings, verbatim for booleans and numbers.
func defaultJSON(t reflect.Type, raw string) []byte {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Bool:
		if _, err := strconv.ParseBool(raw); err == nil {
			return []byte(raw)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if _, err := strconv.ParseInt(raw, 10, 64); err == nil {
			return []byte(raw)
		}
	case reflect.Float32, reflect.Float64:
		if _, err := strconv.ParseFloat(raw, 64); err == nil {
			return []byte(raw)
		}
	}
	quoted, _ := stdjson.Marshal(raw)
	return quoted
}

// hasValue reports whether a field carries a value of its own: not the zero
// value, a nil pointer, or a null or unknown Terraform value.
func hasValue(v reflect.Value) bool {
	if !v.IsValid() {
		return false
	}
	if tf, ok := v.Interface().(attr.Value); ok {
		return !tf.IsNull() && !tf.IsUnknown()
	}
	if v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		return !v.IsNil()
	}
	return !v.IsZero()
}
