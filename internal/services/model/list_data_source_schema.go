// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package model

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*ModelsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"model_lifecycle": schema.ListAttribute{
				Description: "Filter the list to models in any of the given lifecycle stages (`active`, `deprecated`, or `retired`). Up to 3 values. When omitted, the list contains the `active` and `deprecated` models; `retired` models appear only when `retired` is requested explicitly.\nAn empty list matches nothing.",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"active",
							"deprecated",
							"retired",
						),
					),
				},
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"items": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[ModelsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Unique model identifier.",
							Computed:    true,
						},
						"capabilities": schema.SingleNestedAttribute{
							Description: "Object mapping capability names to their support details. Keys are always present for all known capabilities.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"batch": schema.SingleNestedAttribute{
									Description: "Whether the model supports the Batch API.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesBatchDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
									},
								},
								"citations": schema.SingleNestedAttribute{
									Description: "Whether the model supports citation generation.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesCitationsDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
									},
								},
								"code_execution": schema.SingleNestedAttribute{
									Description: "Whether code that the model runs in the code execution tool can call the request's other tools, as in programmatic tool calling and dynamic filtering for web search and web fetch. Support for the code execution tool itself is in `server_tools.code_execution`.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesCodeExecutionDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
									},
								},
								"context_management": schema.SingleNestedAttribute{
									Description: "Context management support and available strategies.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesContextManagementDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"clear_thinking_20251015": schema.SingleNestedAttribute{
											Description: "Whether the clear_thinking_20251015 strategy is supported.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesContextManagementClearThinking20251015DataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"clear_tool_uses_20250919": schema.SingleNestedAttribute{
											Description: "Whether the clear_tool_uses_20250919 strategy is supported.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesContextManagementClearToolUses20250919DataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"compact_20260112": schema.SingleNestedAttribute{
											Description: "Whether the compact_20260112 strategy is supported.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesContextManagementCompact20260112DataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
									},
								},
								"effort": schema.SingleNestedAttribute{
									Description: "Effort (reasoning_effort) support and available levels.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesEffortDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"high": schema.SingleNestedAttribute{
											Description: "Whether the model supports high effort level.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesEffortHighDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"low": schema.SingleNestedAttribute{
											Description: "Whether the model supports low effort level.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesEffortLowDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"max": schema.SingleNestedAttribute{
											Description: "Whether the model supports max effort level.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesEffortMaxDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"medium": schema.SingleNestedAttribute{
											Description: "Whether the model supports medium effort level.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesEffortMediumDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
										"xhigh": schema.SingleNestedAttribute{
											Description: "Whether the model supports xhigh effort level.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesEffortXhighDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
									},
								},
								"image_input": schema.SingleNestedAttribute{
									Description: "Whether the model accepts image content blocks.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesImageInputDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
									},
								},
								"pdf_input": schema.SingleNestedAttribute{
									Description: "Whether the model accepts PDF content blocks.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesPDFInputDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
									},
								},
								"server_tools": schema.SingleNestedAttribute{
									Description: "Whether this model supports the web search and code execution server tools. `supported` is true when the model supports at least one of the tools. A supported tool can still be rejected for your organization, for example when an admin has turned web search off.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesServerToolsDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"code_execution": schema.SingleNestedAttribute{
											Description: "Whether the model supports the code execution tool: true when the model supports at least one version of the tool, not necessarily every version.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesServerToolsCodeExecutionDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
										"web_search": schema.SingleNestedAttribute{
											Description: "Whether the model supports the web search tool: true when the model supports at least one version of the tool, not necessarily every version.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesServerToolsWebSearchDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"supported": schema.BoolAttribute{
													Description: "Whether this capability is supported by the model.",
													Computed:    true,
												},
											},
										},
									},
								},
								"structured_outputs": schema.SingleNestedAttribute{
									Description: "Whether the model supports structured output / JSON mode / strict tool schemas.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesStructuredOutputsDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
									},
								},
								"thinking": schema.SingleNestedAttribute{
									Description: "Thinking capability and supported type configurations.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesThinkingDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"supported": schema.BoolAttribute{
											Description: "Whether this capability is supported by the model.",
											Computed:    true,
										},
										"types": schema.SingleNestedAttribute{
											Description: "Supported thinking type configurations.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesThinkingTypesDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"adaptive": schema.SingleNestedAttribute{
													Description: "Whether the model accepts thinking with type 'adaptive' (the model decides whether and how much to think).",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesThinkingTypesAdaptiveDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"supported": schema.BoolAttribute{
															Description: "Whether this capability is supported by the model.",
															Computed:    true,
														},
													},
												},
												"between_tools": schema.SingleNestedAttribute{
													Description: "Whether the model accepts thinking with type 'between_tools' (thinking turned off, and any short progress updates the model writes between tool calls come back as thinking blocks). False exactly when a request that sends it gets a 400 from this model. A request that sends 'between_tools' can still be rejected for another reason, such as an effort level the model does not allow with thinking off.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesThinkingTypesBetweenToolsDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"supported": schema.BoolAttribute{
															Description: "Whether this capability is supported by the model.",
															Computed:    true,
														},
													},
												},
												"disabled": schema.SingleNestedAttribute{
													Description: "Whether the model accepts thinking with type 'disabled' (thinking turned off). False exactly when a request that sends it gets a 400 from this model. True on a model that does not support thinking. A request that sends 'disabled' can still be rejected for another reason, such as an effort level the model does not allow with thinking off.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesThinkingTypesDisabledDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"supported": schema.BoolAttribute{
															Description: "Whether this capability is supported by the model.",
															Computed:    true,
														},
													},
												},
												"enabled": schema.SingleNestedAttribute{
													Description: "Whether the model accepts thinking with type 'enabled' (extended thinking with a caller-set `budget_tokens`).",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[ModelsCapabilitiesThinkingTypesEnabledDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"supported": schema.BoolAttribute{
															Description: "Whether this capability is supported by the model.",
															Computed:    true,
														},
													},
												},
											},
										},
									},
								},
							},
						},
						"created_at": schema.StringAttribute{
							Description: "RFC 3339 datetime string representing the time at which the model was released. May be set to an epoch value if the release date is unknown.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"deprecated_at": schema.StringAttribute{
							Description: "RFC 3339 datetime string representing the time of the model's most recent deprecation. Populated for `deprecated` and `retired` models; `null` while the model is `active`.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"display_name": schema.StringAttribute{
							Description: "A human-readable name for the model.",
							Computed:    true,
						},
						"model_lifecycle": schema.StringAttribute{
							Description: "The model's current lifecycle stage.\n\n- `active`: The model is available for use, open to new adopters, and not scheduled for retirement.\n- `deprecated`: The model remains callable for organizations with existing access, but is headed for retirement and closed to new adopters.\n- `retired`: The model is no longer available for use; inference requests naming it fail. It remains in the catalogue as the historical record of its retirement.\nAvailable values: \"active\", \"deprecated\", \"retired\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"active",
									"deprecated",
									"retired",
								),
							},
						},
						"line": schema.StringAttribute{
							Description: "The model line this model belongs to, such as `opus` for both Claude Opus 4.5 and Claude Opus 4.6. More lines may be added. `null` when the model belongs to no line; do not infer a line from the `id`.\nAvailable values: \"haiku\", \"sonnet\", \"opus\", \"fable\", \"mythos\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"haiku",
									"sonnet",
									"opus",
									"fable",
									"mythos",
								),
							},
						},
						"max_input_tokens": schema.Int64Attribute{
							Description: "Maximum input context window size in tokens for this model.",
							Computed:    true,
						},
						"max_tokens": schema.Int64Attribute{
							Description: "Maximum value for the `max_tokens` parameter when using this model.",
							Computed:    true,
						},
						"retires_at": schema.StringAttribute{
							Description: "RFC 3339 datetime string representing the model's currently scheduled retirement date. The schedule can be revised until retirement occurs; `null` while the model is `active` or while no retirement is scheduled. A past date on a `deprecated` model means retirement is overdue, not that it has occurred: `lifecycle` is the retirement signal.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *ModelsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *ModelsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
