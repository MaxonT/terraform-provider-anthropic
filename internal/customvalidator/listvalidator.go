// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package customvalidator

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var _ validator.List = soleElementValidator{}

type soleElementValidator struct {
	value string
}

// SoleElement warns when a list holds value beside other elements. The API
// refuses such a list at apply; an error here would also block a destroy.
func SoleElement(value string) validator.List {
	return soleElementValidator{value}
}

func (v soleElementValidator) Description(context.Context) string {
	return fmt.Sprintf("%q must be the list's only element", v.value)
}

func (v soleElementValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v soleElementValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	elements := req.ConfigValue.Elements()
	if len(elements) < 2 {
		return
	}
	for _, element := range elements {
		if s, ok := element.(basetypes.StringValue); ok && s.ValueString() == v.value {
			resp.Diagnostics.AddAttributeWarning(
				req.Path,
				"Invalid list value",
				fmt.Sprintf("%q must be the list's only element: the API will refuse this list.", v.value),
			)
			return
		}
	}
}
