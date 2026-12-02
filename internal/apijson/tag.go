// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apijson

import (
	"reflect"
	"strings"
)

const jsonStructTag = "json"
const formatStructTag = "format"

// defaultStructTag holds a field's constant: the value the encoder writes
// whenever the field itself carries none, so a required constant of the API
// (`json:"type" default:"agent"`) is sent without being a Terraform attribute.
const defaultStructTag = "default"

type parsedStructTag struct {
	name              string
	extras            bool
	metadata          bool
	inline            bool
	required          bool
	optional          bool
	computed          bool
	computed_optional bool
	noRefresh         bool
	// Don't skip this value, even if it's computed (no-op for computed optional fields)
	// If encodeStateForUnknown is set on a computed field, this flag should also be set;
	// otherwise this flag will have no effect
	// NOTE: won't work if update behavior is 'patch'
	forceEncode bool
	// createOnly marks a field the API accepts only on create; it is omitted
	// from update/patch bodies (an in-place update never sends it) and the
	// schema forces replacement when it changes.
	createOnly bool
	// updateOnly is the mirror image: a request parameter that exists only
	// on the update body, so it is never sent on create.
	updateOnly bool
	// sensitive marks a secret. Secrets are write-mostly: on update they are
	// re-sent only when the planned value differs from state, so an unrelated
	// edit never replays (and clobbers) a credential the server may have
	// rotated since.
	sensitive bool
	// writeOnly marks a secret Terraform never stores. ApplyWriteOnly copies
	// it from configuration into the request model; like a sensitive field it
	// is left out of an update body while it is unchanged (still null).
	writeOnly bool
	// writeOnlyKeys names the attribute that lists the keys of a write-only
	// map. State has no values, so that list is how an update finds the keys
	// to remove.
	writeOnlyKeys string
	// If the value in the plan is unknown,
	// encode the value from the state instead
	// This is similar to the UseStateForUnknown plan modifier,
	// but it only impacts serialization of request bodies, not planning.
	// NOTE #1: only use this for computed/computed_optional values that may be changed by the server;
	// otherwise just use the UseStateForUnknown plan modifier
	// NOTE #2: won't work if update behavior is 'patch'
	encodeStateValueWhenPlanUnknown bool
	// discriminatorOnly names the discriminator key of a union whose arms
	// carry nothing else: the field holds the discriminator value and travels
	// as an object with just that key — encode "v" as {"<key>":"v"}, decode
	// by reading "<key>". Empty when the field is not such a union.
	discriminatorOnly string
	// bareConstant is the string constant of a union of a list and that
	// constant: the field is the list, and the one-element list holding the
	// constant travels as the bare string — encode ["c"] as "c", decode a
	// string as the one-element list. Empty when the field is not such a union.
	bareConstant string
	// replacedWhole marks a map whose values cannot be null in an update, so no
	// null can remove a key. An update sends the planned keys and nothing else.
	replacedWhole bool
}

func parseJSONStructTag(field reflect.StructField) (tag parsedStructTag, ok bool) {
	raw, ok := field.Tag.Lookup(jsonStructTag)
	if !ok {
		return
	}
	parts := strings.Split(raw, ",")
	if len(parts) == 0 {
		return tag, false
	}
	tag.name = parts[0]
	for _, part := range parts[1:] {
		if key, ok := strings.CutPrefix(part, "discriminator_only="); ok {
			tag.discriminatorOnly = key
			continue
		}
		if keys, ok := strings.CutPrefix(part, "write_only_keys="); ok {
			tag.writeOnlyKeys = keys
			continue
		}
		if constant, ok := strings.CutPrefix(part, "bare_constant="); ok {
			tag.bareConstant = constant
			continue
		}
		switch part {
		case "extras":
			tag.extras = true
		case "metadata":
			tag.metadata = true
		case "inline":
			tag.inline = true
		case "required":
			tag.required = true
		case "optional":
			tag.optional = true
		case "computed":
			tag.computed = true
		case "computed_optional":
			tag.computed_optional = true
		case "no_refresh":
			tag.noRefresh = true
		case "encode_state_for_unknown":
			tag.encodeStateValueWhenPlanUnknown = true
		case "force_encode":
			tag.forceEncode = true
		case "discriminator_only":
			tag.discriminatorOnly = "type"
		case "replaced_whole":
			tag.replacedWhole = true
		case "create_only":
			tag.createOnly = true
		case "update_only":
			tag.updateOnly = true
		case "sensitive":
			tag.sensitive = true
		case "write_only":
			tag.writeOnly = true
		}
	}
	return
}

func parseFormatStructTag(field reflect.StructField) (format string, ok bool) {
	format, ok = field.Tag.Lookup(formatStructTag)
	return
}

func parseDefaultStructTag(field reflect.StructField) (value string, ok bool) {
	value, ok = field.Tag.Lookup(defaultStructTag)
	return
}
