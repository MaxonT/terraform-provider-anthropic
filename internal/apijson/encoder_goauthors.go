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
)

var encoders sync.Map // map[encoderEntry]encoderFunc

func (e *encoder) typeEncoder(t reflect.Type) encoderFunc {
	entry := encoderEntry{
		Type:       t,
		dateFormat: e.dateFormat,
		root:       e.root,
		patch:      e.patch,
		forUpdate:  e.forUpdate,
		unpaired:   e.unpaired,
		takeover:   e.takeover,
	}

	if fi, ok := encoders.Load(entry); ok {
		return fi.(encoderFunc)
	}

	// To deal with recursive types, populate the map with an
	// indirect func before we build it. This type waits on the
	// real func (f) to be ready and then calls it. This indirect
	// func is only used for recursive types.
	var (
		wg sync.WaitGroup
		f  encoderFunc
	)
	wg.Add(1)
	fi, loaded := encoders.LoadOrStore(entry, encoderFunc(func(state reflect.Value, plan reflect.Value) ([]byte, error) {
		wg.Wait()
		return f(state, plan)
	}))
	if loaded {
		return fi.(encoderFunc)
	}

	// Compute the real encoder and replace the indirect func with it. Encoder
	// funcs read flags through the encoder that built them when they run, long
	// after this call, so they build on a private copy that e's later changes
	// can't reach.
	built := *e
	f = built.newTypeEncoder(t)
	wg.Done()
	encoders.Store(entry, f)
	return f
}
