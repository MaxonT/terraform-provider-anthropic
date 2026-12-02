// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ModelsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[ModelsItemsDataSourceModel] `json:"data,computed"`
}

type ModelsDataSourceModel struct {
	ModelLifecycle customfield.List[types.String]                           `tfsdk:"model_lifecycle" query:"lifecycle,optional"`
	MaxItems       types.Int64                                              `tfsdk:"max_items"`
	Items          customfield.NestedObjectList[ModelsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *ModelsDataSourceModel) toListParams(ctx context.Context) (params anthropic.ModelListParams, diags diag.Diagnostics) {
	mModelLifecycle := []string{}
	diags.Append(m.ModelLifecycle.ElementsAs(ctx, &mModelLifecycle, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.ModelListParams{
		Lifecycle: mModelLifecycle,
		Limit:     anthropic.Int(1000),
	}

	return
}

type ModelsItemsDataSourceModel struct {
	ID             types.String                                                `tfsdk:"id" json:"id,computed"`
	Capabilities   customfield.NestedObject[ModelsCapabilitiesDataSourceModel] `tfsdk:"capabilities" json:"capabilities,computed"`
	CreatedAt      timetypes.RFC3339                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DeprecatedAt   timetypes.RFC3339                                           `tfsdk:"deprecated_at" json:"deprecated_at,computed" format:"date-time"`
	DisplayName    types.String                                                `tfsdk:"display_name" json:"display_name,computed"`
	ModelLifecycle types.String                                                `tfsdk:"model_lifecycle" json:"lifecycle,computed"`
	Line           types.String                                                `tfsdk:"line" json:"line,computed"`
	MaxInputTokens types.Int64                                                 `tfsdk:"max_input_tokens" json:"max_input_tokens,computed"`
	MaxTokens      types.Int64                                                 `tfsdk:"max_tokens" json:"max_tokens,computed"`
	RetiresAt      timetypes.RFC3339                                           `tfsdk:"retires_at" json:"retires_at,computed" format:"date-time"`
}

type ModelsCapabilitiesDataSourceModel struct {
	Batch             customfield.NestedObject[ModelsCapabilitiesBatchDataSourceModel]             `tfsdk:"batch" json:"batch,computed"`
	Citations         customfield.NestedObject[ModelsCapabilitiesCitationsDataSourceModel]         `tfsdk:"citations" json:"citations,computed"`
	CodeExecution     customfield.NestedObject[ModelsCapabilitiesCodeExecutionDataSourceModel]     `tfsdk:"code_execution" json:"code_execution,computed"`
	ContextManagement customfield.NestedObject[ModelsCapabilitiesContextManagementDataSourceModel] `tfsdk:"context_management" json:"context_management,computed"`
	Effort            customfield.NestedObject[ModelsCapabilitiesEffortDataSourceModel]            `tfsdk:"effort" json:"effort,computed"`
	ImageInput        customfield.NestedObject[ModelsCapabilitiesImageInputDataSourceModel]        `tfsdk:"image_input" json:"image_input,computed"`
	PDFInput          customfield.NestedObject[ModelsCapabilitiesPDFInputDataSourceModel]          `tfsdk:"pdf_input" json:"pdf_input,computed"`
	ServerTools       customfield.NestedObject[ModelsCapabilitiesServerToolsDataSourceModel]       `tfsdk:"server_tools" json:"server_tools,computed"`
	StructuredOutputs customfield.NestedObject[ModelsCapabilitiesStructuredOutputsDataSourceModel] `tfsdk:"structured_outputs" json:"structured_outputs,computed"`
	Thinking          customfield.NestedObject[ModelsCapabilitiesThinkingDataSourceModel]          `tfsdk:"thinking" json:"thinking,computed"`
}

type ModelsCapabilitiesBatchDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesCitationsDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesCodeExecutionDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesContextManagementDataSourceModel struct {
	ClearThinking20251015 customfield.NestedObject[ModelsCapabilitiesContextManagementClearThinking20251015DataSourceModel] `tfsdk:"clear_thinking_20251015" json:"clear_thinking_20251015,computed"`
	ClearToolUses20250919 customfield.NestedObject[ModelsCapabilitiesContextManagementClearToolUses20250919DataSourceModel] `tfsdk:"clear_tool_uses_20250919" json:"clear_tool_uses_20250919,computed"`
	Compact20260112       customfield.NestedObject[ModelsCapabilitiesContextManagementCompact20260112DataSourceModel]       `tfsdk:"compact_20260112" json:"compact_20260112,computed"`
	Supported             types.Bool                                                                                        `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesContextManagementClearThinking20251015DataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesContextManagementClearToolUses20250919DataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesContextManagementCompact20260112DataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesEffortDataSourceModel struct {
	High      customfield.NestedObject[ModelsCapabilitiesEffortHighDataSourceModel]   `tfsdk:"high" json:"high,computed"`
	Low       customfield.NestedObject[ModelsCapabilitiesEffortLowDataSourceModel]    `tfsdk:"low" json:"low,computed"`
	Max       customfield.NestedObject[ModelsCapabilitiesEffortMaxDataSourceModel]    `tfsdk:"max" json:"max,computed"`
	Medium    customfield.NestedObject[ModelsCapabilitiesEffortMediumDataSourceModel] `tfsdk:"medium" json:"medium,computed"`
	Supported types.Bool                                                              `tfsdk:"supported" json:"supported,computed"`
	Xhigh     customfield.NestedObject[ModelsCapabilitiesEffortXhighDataSourceModel]  `tfsdk:"xhigh" json:"xhigh,computed"`
}

type ModelsCapabilitiesEffortHighDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesEffortLowDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesEffortMaxDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesEffortMediumDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesEffortXhighDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesImageInputDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesPDFInputDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesServerToolsDataSourceModel struct {
	CodeExecution customfield.NestedObject[ModelsCapabilitiesServerToolsCodeExecutionDataSourceModel] `tfsdk:"code_execution" json:"code_execution,computed"`
	Supported     types.Bool                                                                          `tfsdk:"supported" json:"supported,computed"`
	WebSearch     customfield.NestedObject[ModelsCapabilitiesServerToolsWebSearchDataSourceModel]     `tfsdk:"web_search" json:"web_search,computed"`
}

type ModelsCapabilitiesServerToolsCodeExecutionDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesServerToolsWebSearchDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesStructuredOutputsDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesThinkingDataSourceModel struct {
	Supported types.Bool                                                               `tfsdk:"supported" json:"supported,computed"`
	Types     customfield.NestedObject[ModelsCapabilitiesThinkingTypesDataSourceModel] `tfsdk:"types" json:"types,computed"`
}

type ModelsCapabilitiesThinkingTypesDataSourceModel struct {
	Adaptive     customfield.NestedObject[ModelsCapabilitiesThinkingTypesAdaptiveDataSourceModel]     `tfsdk:"adaptive" json:"adaptive,computed"`
	BetweenTools customfield.NestedObject[ModelsCapabilitiesThinkingTypesBetweenToolsDataSourceModel] `tfsdk:"between_tools" json:"between_tools,computed"`
	Disabled     customfield.NestedObject[ModelsCapabilitiesThinkingTypesDisabledDataSourceModel]     `tfsdk:"disabled" json:"disabled,computed"`
	Enabled      customfield.NestedObject[ModelsCapabilitiesThinkingTypesEnabledDataSourceModel]      `tfsdk:"enabled" json:"enabled,computed"`
}

type ModelsCapabilitiesThinkingTypesAdaptiveDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesThinkingTypesBetweenToolsDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesThinkingTypesDisabledDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}

type ModelsCapabilitiesThinkingTypesEnabledDataSourceModel struct {
	Supported types.Bool `tfsdk:"supported" json:"supported,computed"`
}
