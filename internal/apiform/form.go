// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apiform

type Marshaler interface {
	MarshalMultipart() ([]byte, string, error)
}
