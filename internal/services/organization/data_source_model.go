// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package organization

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type OrganizationDataSourceModel struct {
	ID   types.String `tfsdk:"id" json:"id,computed"`
	Name types.String `tfsdk:"name" json:"name,computed"`
}
