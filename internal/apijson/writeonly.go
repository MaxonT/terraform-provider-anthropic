// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apijson

import (
	"context"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

// WriteOnlyVersionSuffix names the sibling that versions a write-only field:
// the field tagged `tfsdk:"token_wo"` is versioned by
// `tfsdk:"token_wo_version"`.
const WriteOnlyVersionSuffix = "_version"

var attrValueType = reflect.TypeOf((*attr.Value)(nil)).Elem()

// ApplyWriteOnly copies write-only values from config into plan, the model a
// request body is built from. Terraform keeps a write-only value out of the
// plan and out of state, so the configuration is the only place it exists.
//
// A write-only field is tagged `write_only`. With no prior model (state is nil:
// a create, or an object the update adds) every write-only value is copied.
// Otherwise a value is copied only when its version sibling differs from the
// prior one, so an unrelated update never sends a secret again. The update
// encoder omits a write-only field that is still null.
//
// A write-only map is sent whole, with a null for each key the API holds that
// the configuration left out. These APIs keep a key that a request omits.
//
// List items pair with the configured items by position and have no prior:
// every write-only value in them is copied, because the list is sent whole.
//
// plan, config and state are pointers to the same model type; state may be nil.
func ApplyWriteOnly(plan, config, state any) {
	applyWriteOnly(
		indirect(reflect.ValueOf(plan)),
		indirect(reflect.ValueOf(config)),
		indirect(reflect.ValueOf(state)),
	)
}

// indirect follows pointers and interfaces; a nil one yields the zero Value.
func indirect(v reflect.Value) reflect.Value {
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return reflect.Value{}
		}
		v = v.Elem()
	}
	return v
}

// applyWriteOnly reports whether it copied any value.
func applyWriteOnly(plan, config, state reflect.Value) (copied bool) {
	if !plan.IsValid() || !config.IsValid() || plan.Kind() != reflect.Struct || plan.Type() != config.Type() {
		return false
	}
	if state.IsValid() && state.Type() != plan.Type() {
		state = reflect.Value{}
	}
	t := plan.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		if tag, ok := parseJSONStructTag(field); ok && tag.writeOnly {
			if plan.Field(i).CanSet() && (!state.IsValid() || writeOnlyVersionChanged(plan, state, field)) {
				value := config.Field(i)
				if tag.writeOnlyKeys != "" && state.IsValid() {
					value = withRemovedKeys(value, state, tag.writeOnlyKeys)
				}
				plan.Field(i).Set(value)
				copied = true
			}
			continue
		}
		if _, ok := plan.Field(i).Interface().(customfield.NestedObjectListLike); ok {
			copied = applyWriteOnlyList(plan.Field(i), config.Field(i)) || copied
			continue
		}
		// Framework values are leaves. Write-only fields live in model
		// structs, held directly or through a pointer (a nested object or a
		// union arm).
		if field.Type.Implements(attrValueType) || reflect.PointerTo(field.Type).Implements(attrValueType) {
			continue
		}
		var prior reflect.Value
		if state.IsValid() {
			prior = indirect(state.Field(i))
		}
		items, configs := indirect(plan.Field(i)), indirect(config.Field(i))
		if items.Kind() == reflect.Slice {
			copied = applyWriteOnlyItems(items, configs) || copied
			continue
		}
		copied = applyWriteOnly(items, configs, prior) || copied
	}
	return copied
}

// withRemovedKeys returns the configured map with a null for each key that the
// state's keys attribute lists and the map leaves out. Keys compare
// case-insensitively because header names do: a key configured in another case
// replaces the stored one, and a null for it would remove what was just set.
func withRemovedKeys(configured, state reflect.Value, keysAttr string) reflect.Value {
	ctx := context.Background()
	configuredMap, ok := configured.Interface().(customfield.MapLike)
	if !ok {
		return configured
	}
	mapValue, diags := configuredMap.ToMapValue(ctx)
	if diags.HasError() {
		return configured
	}
	values := map[string]types.String{}
	kept := map[string]bool{}
	for key, value := range mapValue.Elements() {
		text, ok := value.(types.String)
		if !ok {
			return configured
		}
		values[key] = text
		kept[strings.ToLower(key)] = true
	}
	removed := false
	for _, key := range stringsAttribute(state, keysAttr) {
		if !kept[strings.ToLower(key)] {
			values[key] = types.StringNull()
			removed = true
		}
	}
	if !removed {
		return configured
	}
	return reflect.ValueOf(configuredMap.KnownValue(ctx, values))
}

// stringsAttribute reads the list of strings in the field tagged `tfsdk:"name"`.
func stringsAttribute(model reflect.Value, name string) []string {
	t := model.Type()
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Tag.Get("tfsdk") != name {
			continue
		}
		list, ok := model.Field(i).Interface().(basetypes.ListValuable)
		if !ok {
			return nil
		}
		listValue, diags := list.ToListValue(context.Background())
		if diags.HasError() {
			return nil
		}
		var values []string
		for _, element := range listValue.Elements() {
			if text, ok := element.(types.String); ok {
				values = append(values, text.ValueString())
			}
		}
		return values
	}
	return nil
}

// applyWriteOnlyItems pairs the items of two slices by position; the items
// have no prior.
func applyWriteOnlyItems(items, configs reflect.Value) bool {
	if items.Kind() != reflect.Slice || configs.Kind() != reflect.Slice || items.Len() != configs.Len() {
		return false
	}
	copied := false
	for i := 0; i < items.Len(); i++ {
		copied = applyWriteOnly(indirect(items.Index(i)), indirect(configs.Index(i)), reflect.Value{}) || copied
	}
	return copied
}

// applyWriteOnlyList copies the write-only values of each configured list item
// into the planned item at the same position, and stores the list back into
// plan when it copied any.
func applyWriteOnlyList(plan, config reflect.Value) bool {
	planned, ok := plan.Interface().(customfield.NestedObjectListLike)
	if !ok || !plan.CanSet() || planned.IsNullOrUnknown() {
		return false
	}
	configured, ok := config.Interface().(customfield.NestedObjectListLike)
	if !ok || configured.IsNullOrUnknown() {
		return false
	}
	ctx := context.Background()
	plannedItems, diags := planned.AsStructSlice(ctx)
	if diags.HasError() {
		return false
	}
	configuredItems, diags := configured.AsStructSlice(ctx)
	if diags.HasError() {
		return false
	}
	if !applyWriteOnlyItems(reflect.ValueOf(plannedItems), reflect.ValueOf(configuredItems)) {
		return false
	}
	plan.Set(reflect.ValueOf(planned.KnownValue(ctx, plannedItems)))
	return true
}

// writeOnlyVersionChanged reports whether the version sibling of secret differs
// between plan and state. A secret without a version sibling is always sent.
func writeOnlyVersionChanged(plan, state reflect.Value, secret reflect.StructField) bool {
	name := secret.Tag.Get("tfsdk") + WriteOnlyVersionSuffix
	t := plan.Type()
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Tag.Get("tfsdk") != name {
			continue
		}
		planned, ok := plan.Field(i).Interface().(attr.Value)
		if !ok {
			return true
		}
		prior, ok := state.Field(i).Interface().(attr.Value)
		return !ok || !planned.Equal(prior)
	}
	return true
}
