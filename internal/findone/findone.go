// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package findone reports a data source lookup by filters that did not match
// exactly one object.
package findone

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Check returns an error on the attribute that holds the filters unless matches
// is 1. The error lists the names of the filters that config sets. It leaves
// their values out, because a value can come from a variable marked sensitive
// and Terraform shows error text as is. It has no count, because a matches
// above 1 is only a lower bound.
func Check(ctx context.Context, config tfsdk.Config, attribute string, matches int, typeName, idAttribute string) diag.Diagnostics {
	if matches == 1 {
		return nil
	}

	filtersPath := path.Root(attribute)
	var filters types.Object
	diags := config.GetAttribute(ctx, filtersPath, &filters)
	if diags.HasError() {
		return diags
	}

	var set []string
	for name, value := range filters.Attributes() {
		if !value.IsNull() {
			set = append(set, name)
		}
	}
	slices.Sort(set)

	var searched string
	switch len(set) {
	case 0:
		searched = attribute + ", which sets no filters"
	case 1:
		searched = "the " + set[0] + " filter"
	default:
		last := len(set) - 1
		searched = "the " + strings.Join(set[:last], ", ") + " and " + set[last] + " filters"
	}

	if matches == 0 {
		diags.AddAttributeError(filtersPath, "No match for "+attribute, fmt.Sprintf("No %s matches %s.", typeName, searched))
		return diags
	}
	diags.AddAttributeError(
		filtersPath,
		"More than one match for "+attribute,
		fmt.Sprintf("More than one %s matches %s. Narrow %s until exactly one matches, or set %s instead.", typeName, searched, attribute, idAttribute),
	)
	return diags
}
