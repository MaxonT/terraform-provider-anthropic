// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0 AND BSD-3-Clause

// Parts of this file are adapted from encoderCache and typeEncoder in Go's
// encoding/json package (encode.go). Go's notice for those parts follows,
// changed only to point to this repository's copy of Go's license.
//
// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSES/BSD-3-Clause.txt file.
//
// Modified by Anthropic.

package apijson

import (
	"reflect"
	"sync"

	"github.com/tidwall/gjson"
)

// decoders is a synchronized map with roughly the following type:
// map[reflect.Type]decoderFunc
var decoders sync.Map

func (d *decoderBuilder) typeDecoder(t reflect.Type) decoderFunc {
	entry := decoderEntry{
		Type:                  t,
		dateFormat:            d.dateFormat,
		root:                  d.root,
		unmarshalComputedOnly: d.unmarshalComputedOnly,
		tfSkipBehavior:        d.updateBehavior,
		optionalNullSemantics: d.optionalNullSemantics,
	}

	if fi, ok := decoders.Load(entry); ok {
		return fi.(decoderFunc)
	}

	// To deal with recursive types, populate the map with an
	// indirect func before we build it. This type waits on the
	// real func (f) to be ready and then calls it. This indirect
	// func is only used for recursive types.
	var (
		wg sync.WaitGroup
		f  decoderFunc
	)
	wg.Add(1)
	fi, loaded := decoders.LoadOrStore(entry, decoderFunc(func(node gjson.Result, v reflect.Value, state *decoderState) error {
		wg.Wait()
		return f(node, v, state)
	}))
	if loaded {
		return fi.(decoderFunc)
	}

	// Compute the real decoder and replace the indirect func with it.
	f = d.newTypeDecoder(t)
	wg.Done()
	decoders.Store(entry, f)
	return f
}
