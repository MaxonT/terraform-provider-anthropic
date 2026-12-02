// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apijson

import (
	"reflect"

	"github.com/tidwall/sjson"
)

// UnionPrior reads the state a union model's MarshalJSONWithState receives
// and returns the prior union, nil when there is none, and whether an update
// body is being built. The state is the field's own type: a value, or a
// pointer, nil when the prior state did not hold the block; or NoPrior, for a
// value inside a list item, which has no prior of its own. Each of those is an
// update body; an untyped nil (or anything else) is a create.
func UnionPrior[M any](state any) (prior *M, update bool) {
	switch s := state.(type) {
	case M:
		return &s, true
	case *M:
		return s, true
	case NoPrior:
		return nil, true
	}
	return nil, false
}

// MarshalVariant marshals the arm a union model holds and injects the wire
// constants choosing that arm implies — the discriminator, and any other
// constant the arm declares — given as name, value pairs, so the API sees the
// flat form. On create the arm is sent in full. In an update body it is
// marshalled for update: against the same arm of the prior union (found by
// its field name) when the prior held it, otherwise (an arm switch, a block
// the update adds, a list item) against an empty arm, so create-only fields
// stay out, update-only fields go in, and every secret is sent.
func MarshalVariant[M, A any](arm *A, prior *M, field string, update bool, consts ...string) ([]byte, error) {
	var priorArm *A
	if prior != nil {
		if f := reflect.ValueOf(prior).Elem().FieldByName(field); f.IsValid() {
			priorArm, _ = f.Interface().(*A)
		}
	}
	var data []byte
	var err error
	if update {
		var empty A
		if priorArm == nil {
			priorArm = &empty
		}
		data, err = MarshalForUpdate(*arm, *priorArm)
	} else {
		data, err = Marshal(*arm)
	}
	if err != nil {
		return nil, err
	}
	for i := 0; i+1 < len(consts); i += 2 {
		if data, err = sjson.SetBytes(data, consts[i], consts[i+1]); err != nil {
			return nil, err
		}
	}
	return data, nil
}
