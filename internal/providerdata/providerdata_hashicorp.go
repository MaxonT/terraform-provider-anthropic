// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0
// Modified by Anthropic.

package providerdata

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// As returns the value that the provider's Configure method passes to
// resources and data sources. It returns nil if the provider has not been
// configured yet, or, after adding an error to diags, if the value is not a *T.
func As[T any](providerData any, diags *diag.Diagnostics) *T {
	if providerData == nil {
		return nil
	}

	data, ok := providerData.(*T)

	if !ok {
		diags.AddError(
			"unexpected resource configure type",
			fmt.Sprintf("Expected %T, got: %T. Please report this issue to the provider developers.", data, providerData),
		)

		return nil
	}

	return data
}
