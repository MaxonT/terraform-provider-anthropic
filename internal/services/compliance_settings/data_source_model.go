// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ComplianceSettingsDataSourceModel struct {
	State types.String `tfsdk:"state" json:"state,computed,discriminator_only"`
}
