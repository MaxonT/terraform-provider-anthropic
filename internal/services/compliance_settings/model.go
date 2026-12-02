// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ComplianceSettingsModel struct {
	State types.String `tfsdk:"state" json:"state,required,discriminator_only"`
}

func (m ComplianceSettingsModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ComplianceSettingsModel) MarshalJSONForUpdate(state ComplianceSettingsModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
