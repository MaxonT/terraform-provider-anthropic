// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customfield

import "github.com/hashicorp/terraform-plugin-framework/attr"

// AnyEmpty reports whether one of a data source's list or set filters is set
// and has no elements. Such a filter matches nothing, and a null one does not
// filter.
func AnyEmpty(filters ...interface {
	IsNullOrUnknown() bool
	Elements() []attr.Value
}) bool {
	for _, filter := range filters {
		if !filter.IsNullOrUnknown() && len(filter.Elements()) == 0 {
			return true
		}
	}
	return false
}
