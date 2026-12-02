// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_agent

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaAgentsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"created_at_gte": schema.StringAttribute{
				Description: "Return agents created at or after this time (inclusive).",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at_lte": schema.StringAttribute{
				Description: "Return agents created at or before this time (inclusive).",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"include_archived": schema.BoolAttribute{
				Description: "Include archived agents in results. Defaults to false.",
				Optional:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`.",
				Optional:    true,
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
				CustomType:  customfield.NewNestedObjectListType[BetaAgentsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"archived_at": schema.StringAttribute{
							Description: "When the agent was archived. Null if not archived.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"created_at": schema.StringAttribute{
							Description: "A timestamp in RFC 3339 format",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"description": schema.StringAttribute{
							Computed: true,
						},
						"execution_identity": schema.SingleNestedAttribute{
							Description: "Execution principal for runs of this agent. Always present; `{\"type\": \"service_account\"}` when runs carry no customer-named principal.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaAgentsExecutionIdentityDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"aws_role": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("role_arn")),
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("service_account")),
									},
									CustomType: customfield.NewNestedObjectType[BetaAgentsExecutionIdentityDataSourceModelAWSRole](ctx),
									Attributes: map[string]schema.Attribute{
										"role_arn": schema.StringAttribute{
											Description: "The IAM role's ARN.",
											Computed:    true,
										},
									},
								},
								"service_account": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaAgentsExecutionIdentityDataSourceModelServiceAccount](ctx),
									Attributes: map[string]schema.Attribute{},
								},
							},
						},
						"mcp_servers": schema.ListNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectListType[BetaAgentsMCPServersDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"url": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("name"), path.MatchRelative().AtName("url")),
										},
										CustomType: customfield.NewNestedObjectType[BetaAgentsMCPServersDataSourceModelURL](ctx),
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Computed: true,
											},
											"url": schema.StringAttribute{
												Computed:  true,
												Sensitive: true,
											},
										},
									},
								},
								Validators: []validator.Object{},
							},
						},
						"metadata": schema.MapAttribute{
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"model": schema.SingleNestedAttribute{
							Description: "Model identifier and configuration.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaAgentsModelDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "The model that will power your agent.\n\nSee [models](https://docs.anthropic.com/en/docs/models-overview) for additional details and options.",
									Computed:    true,
								},
								"effort": schema.StringAttribute{
									Description: "How hard Claude works on each inference call. One of `low`, `medium`, `high`, `xhigh`, `max`. Always present; resolved to the per-model default at save time when not supplied.\nAvailable values: \"low\", \"medium\", \"high\", \"xhigh\", \"max\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"low",
											"medium",
											"high",
											"xhigh",
											"max",
										),
									},
								},
								"inference_geo": schema.StringAttribute{
									Description: "Geographic region for model inference. When unset, requests fall through to the workspace's default_inference_geo.",
									Computed:    true,
								},
								"speed": schema.StringAttribute{
									Description: "Inference speed mode. `fast` provides significantly faster output token generation at premium pricing. Defaults to `standard`. Not all models support `fast`; invalid combinations are rejected at create time.\nAvailable values: \"standard\", \"fast\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("standard", "fast"),
									},
								},
							},
						},
						"multiagent": schema.SingleNestedAttribute{
							Description: "Multiagent orchestration configuration. Null when the agent is single-threaded.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaAgentsMultiagentDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"coordinator": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("agents")),
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("multiagent_20261001")),
									},
									CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentDataSourceModelCoordinator](ctx),
									Attributes: map[string]schema.Attribute{
										"agents": schema.ListNestedAttribute{
											Description: "Agents the coordinator may spawn as session threads, each resolved to a specific version.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectListType[BetaAgentsMultiagentCoordinatorAgentsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"agent": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.AlsoRequires(path.MatchRelative().AtName("id"), path.MatchRelative().AtName("version")),
															objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("advisor")),
														},
														CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAgent](ctx),
														Attributes: map[string]schema.Attribute{
															"id": schema.StringAttribute{
																Computed: true,
															},
															"version": schema.Int64Attribute{
																Computed: true,
															},
														},
													},
													"advisor": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.AlsoRequires(path.MatchRelative().AtName("model")),
														},
														CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAdvisor](ctx),
														Attributes: map[string]schema.Attribute{
															"model": schema.StringAttribute{
																Description: "The advisor model id.",
																Computed:    true,
															},
														},
													},
												},
												Validators: []validator.Object{},
											},
										},
									},
								},
								"multiagent_20261001": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentDataSourceModelMultiagent20261001](ctx),
									Attributes: map[string]schema.Attribute{
										"advisor": schema.SingleNestedAttribute{
											Description: "Whether the session's primary thread can consult an advisor model.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"enabled": schema.SingleNestedAttribute{
													Computed: true,
													Validators: []validator.Object{
														objectvalidator.AlsoRequires(path.MatchRelative().AtName("model")),
														objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
													},
													CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelEnabled](ctx),
													Attributes: map[string]schema.Attribute{
														"model": schema.StringAttribute{
															Description: "The advisor model id.",
															Computed:    true,
														},
													},
												},
												"disabled": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelDisabled](ctx),
													Attributes: map[string]schema.Attribute{},
												},
											},
										},
										"subagents": schema.SingleNestedAttribute{
											Description: "Whether the agent can spawn session threads.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"enabled": schema.SingleNestedAttribute{
													Computed: true,
													Validators: []validator.Object{
														objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
													},
													CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelEnabled](ctx),
													Attributes: map[string]schema.Attribute{
														"inline_agents": schema.StringAttribute{
															Description: "Whether the agent can define inline agents, which are not saved, when it spawns session threads.\nAvailable values: \"enabled\", \"disabled\".",
															Computed:    true,
															Validators: []validator.String{
																stringvalidator.OneOfCaseInsensitive("enabled", "disabled"),
															},
														},
														"predefined_agents": schema.ListNestedAttribute{
															Description: "Predefined agents, which are saved agents that this agent can spawn as session threads, each resolved to a specific version.",
															Computed:    true,
															CustomType:  customfield.NewNestedObjectListType[BetaAgentsMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel](ctx),
															NestedObject: schema.NestedAttributeObject{
																Attributes: map[string]schema.Attribute{
																	"id": schema.StringAttribute{
																		Computed: true,
																	},
																	"version": schema.Int64Attribute{
																		Computed: true,
																	},
																},
															},
														},
													},
												},
												"disabled": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelDisabled](ctx),
													Attributes: map[string]schema.Attribute{},
												},
											},
										},
										"workflows": schema.SingleNestedAttribute{
											Description: "Whether the agent can start workflow runs.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"enabled": schema.SingleNestedAttribute{
													Computed: true,
													Validators: []validator.Object{
														objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
													},
													CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled](ctx),
													Attributes: map[string]schema.Attribute{
														"inline_agents": schema.StringAttribute{
															Description: "Whether a run's plan can define inline agents, which are not saved.\nAvailable values: \"enabled\", \"disabled\".",
															Computed:    true,
															Validators: []validator.String{
																stringvalidator.OneOfCaseInsensitive("enabled", "disabled"),
															},
														},
														"predefined_agents": schema.ListNestedAttribute{
															Description: "Predefined agents, which are saved agents that a run's plan can use, each resolved to a specific version.",
															Computed:    true,
															CustomType:  customfield.NewNestedObjectListType[BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel](ctx),
															NestedObject: schema.NestedAttributeObject{
																Attributes: map[string]schema.Attribute{
																	"id": schema.StringAttribute{
																		Computed: true,
																	},
																	"version": schema.Int64Attribute{
																		Computed: true,
																	},
																},
															},
														},
													},
												},
												"disabled": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled](ctx),
													Attributes: map[string]schema.Attribute{},
												},
											},
										},
									},
								},
							},
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
						"skills": schema.ListNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectListType[BetaAgentsSkillsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"anthropic": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("skill_id")),
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("custom")),
										},
										CustomType: customfield.NewNestedObjectType[BetaAgentsSkillsDataSourceModelAnthropic](ctx),
										Attributes: map[string]schema.Attribute{
											"skill_id": schema.StringAttribute{
												Computed: true,
											},
											"version": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"custom": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("skill_id")),
										},
										CustomType: customfield.NewNestedObjectType[BetaAgentsSkillsDataSourceModelCustom](ctx),
										Attributes: map[string]schema.Attribute{
											"skill_id": schema.StringAttribute{
												Computed: true,
											},
											"version": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
								Validators: []validator.Object{},
							},
						},
						"system": schema.StringAttribute{
							Computed: true,
						},
						"tools": schema.ListNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectListType[BetaAgentsToolsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"agent_toolset_20260401": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("mcp_toolset"), path.MatchRelative().AtParent().AtName("custom")),
										},
										CustomType: customfield.NewNestedObjectType[BetaAgentsToolsDataSourceModelAgentToolset20260401](ctx),
										Attributes: map[string]schema.Attribute{
											"configs": schema.ListNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectListType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel](ctx),
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"bash": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
																objectvalidator.ExactlyOneOf(
																	path.MatchRelative().AtParent().AtName("edit"),
																	path.MatchRelative().AtParent().AtName("read"),
																	path.MatchRelative().AtParent().AtName("write"),
																	path.MatchRelative().AtParent().AtName("glob"),
																	path.MatchRelative().AtParent().AtName("grep"),
																	path.MatchRelative().AtParent().AtName("web_fetch"),
																	path.MatchRelative().AtParent().AtName("web_search"),
																),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelBash](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
															},
														},
														"edit": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelEdit](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
															},
														},
														"read": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelRead](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
															},
														},
														"write": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWrite](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
															},
														},
														"glob": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGlob](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
															},
														},
														"grep": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGrep](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
															},
														},
														"web_fetch": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebFetch](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
																"url_sources": schema.SingleNestedAttribute{
																	Description: "Which sources contribute URLs the tool may fetch, always in the object form. Null when not set, which allows every source.",
																	Computed:    true,
																	CustomType:  customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel](ctx),
																	Attributes: map[string]schema.Attribute{
																		"client_tool_results": schema.SingleNestedAttribute{
																			Description: "Which custom tools' results contribute URLs that may be fetched. Null when not set, which allows every custom tool's results.",
																			Computed:    true,
																			CustomType:  customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel](ctx),
																			Attributes: map[string]schema.Attribute{
																				"all": schema.SingleNestedAttribute{
																					Computed: true,
																					Validators: []validator.Object{
																						objectvalidator.ExactlyOneOf(
																							path.MatchRelative().AtParent().AtName("none"),
																							path.MatchRelative().AtParent().AtName("only"),
																							path.MatchRelative().AtParent().AtName("except"),
																						),
																					},
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll](ctx),
																					Attributes: map[string]schema.Attribute{},
																				},
																				"none": schema.SingleNestedAttribute{
																					Computed:   true,
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone](ctx),
																					Attributes: map[string]schema.Attribute{},
																				},
																				"only": schema.SingleNestedAttribute{
																					Computed: true,
																					Validators: []validator.Object{
																						objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																					},
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly](ctx),
																					Attributes: map[string]schema.Attribute{
																						"tools": schema.ListNestedAttribute{
																							Description: `The tools whose results contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "none" to allow no tool's results.`,
																							Computed:    true,
																							CustomType:  customfield.NewNestedObjectListType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel](ctx),
																							NestedObject: schema.NestedAttributeObject{
																								Attributes: map[string]schema.Attribute{
																									"name": schema.StringAttribute{
																										Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																										Computed:    true,
																									},
																								},
																							},
																						},
																					},
																				},
																				"except": schema.SingleNestedAttribute{
																					Computed: true,
																					Validators: []validator.Object{
																						objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																					},
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept](ctx),
																					Attributes: map[string]schema.Attribute{
																						"tools": schema.ListNestedAttribute{
																							Description: `The tools whose results do not contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "all" to leave out no tool's results.`,
																							Computed:    true,
																							CustomType:  customfield.NewNestedObjectListType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel](ctx),
																							NestedObject: schema.NestedAttributeObject{
																								Attributes: map[string]schema.Attribute{
																									"name": schema.StringAttribute{
																										Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																										Computed:    true,
																									},
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"server_tool_results": schema.SingleNestedAttribute{
																			Description: "Which of the web_search and web_fetch tools' results contribute URLs that may be fetched. Null when not set, which allows both.",
																			Computed:    true,
																			CustomType:  customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel](ctx),
																			Attributes: map[string]schema.Attribute{
																				"all": schema.SingleNestedAttribute{
																					Computed: true,
																					Validators: []validator.Object{
																						objectvalidator.ExactlyOneOf(
																							path.MatchRelative().AtParent().AtName("none"),
																							path.MatchRelative().AtParent().AtName("only"),
																							path.MatchRelative().AtParent().AtName("except"),
																						),
																					},
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll](ctx),
																					Attributes: map[string]schema.Attribute{},
																				},
																				"none": schema.SingleNestedAttribute{
																					Computed:   true,
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone](ctx),
																					Attributes: map[string]schema.Attribute{},
																				},
																				"only": schema.SingleNestedAttribute{
																					Computed: true,
																					Validators: []validator.Object{
																						objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																					},
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly](ctx),
																					Attributes: map[string]schema.Attribute{
																						"tools": schema.ListNestedAttribute{
																							Description: `The tools whose results contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "none" to allow no tool's results.`,
																							Computed:    true,
																							CustomType:  customfield.NewNestedObjectListType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel](ctx),
																							NestedObject: schema.NestedAttributeObject{
																								Attributes: map[string]schema.Attribute{
																									"name": schema.StringAttribute{
																										Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																										Computed:    true,
																									},
																								},
																							},
																						},
																					},
																				},
																				"except": schema.SingleNestedAttribute{
																					Computed: true,
																					Validators: []validator.Object{
																						objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																					},
																					CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept](ctx),
																					Attributes: map[string]schema.Attribute{
																						"tools": schema.ListNestedAttribute{
																							Description: `The tools whose results do not contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "all" to leave out no tool's results.`,
																							Computed:    true,
																							CustomType:  customfield.NewNestedObjectListType[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel](ctx),
																							NestedObject: schema.NestedAttributeObject{
																								Attributes: map[string]schema.Attribute{
																									"name": schema.StringAttribute{
																										Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																										Computed:    true,
																									},
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																		"user_input": schema.StringAttribute{
																			Description: "Whether URLs in the text of user messages may be fetched. Null when not set, which allows them.\nAvailable values: \"all\", \"none\".",
																			Computed:    true,
																			Validators: []validator.String{
																				stringvalidator.OneOfCaseInsensitive("all", "none"),
																			},
																		},
																	},
																},
																"allowed_domains": schema.ListAttribute{
																	Computed:    true,
																	CustomType:  customfield.NewListType[customfield.DomainString](ctx),
																	ElementType: customfield.DomainStringType{},
																},
																"blocked_domains": schema.ListAttribute{
																	Computed:    true,
																	CustomType:  customfield.NewListType[customfield.DomainString](ctx),
																	ElementType: customfield.DomainStringType{},
																},
																"max_content_tokens": schema.Int64Attribute{
																	Computed: true,
																},
															},
														},
														"web_search": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
															},
															CustomType: customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebSearch](ctx),
															Attributes: map[string]schema.Attribute{
																"enabled": schema.BoolAttribute{
																	Computed: true,
																},
																"permission_policy": schema.StringAttribute{
																	Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
																	Computed:    true,
																	Validators: []validator.String{
																		stringvalidator.OneOfCaseInsensitive(
																			"always_allow",
																			"always_ask",
																			"auto",
																		),
																	},
																},
																"allowed_domains": schema.ListAttribute{
																	Computed:    true,
																	CustomType:  customfield.NewListType[customfield.DomainString](ctx),
																	ElementType: customfield.DomainStringType{},
																},
																"blocked_domains": schema.ListAttribute{
																	Computed:    true,
																	CustomType:  customfield.NewListType[customfield.DomainString](ctx),
																	ElementType: customfield.DomainStringType{},
																},
																"user_location": schema.SingleNestedAttribute{
																	Description: "Approximate user location for search result localization.",
																	Computed:    true,
																	CustomType:  customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel](ctx),
																	Attributes: map[string]schema.Attribute{
																		"city": schema.StringAttribute{
																			Description: "City name.",
																			Computed:    true,
																		},
																		"country": schema.StringAttribute{
																			Description: "Two-letter ISO 3166-1 country code, uppercase.",
																			Computed:    true,
																		},
																		"region": schema.StringAttribute{
																			Description: "Region or state name.",
																			Computed:    true,
																		},
																		"timezone": schema.StringAttribute{
																			Description: `IANA timezone identifier, e.g. "America/Los_Angeles".`,
																			Computed:    true,
																		},
																	},
																},
															},
														},
													},
													Validators: []validator.Object{},
												},
											},
											"default_config": schema.SingleNestedAttribute{
												Description: "Resolved default configuration for agent tools.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectType[BetaAgentsToolsAgentToolset20260401DefaultConfigDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive(
																"always_allow",
																"always_ask",
																"auto",
															),
														},
													},
												},
											},
										},
									},
									"mcp_toolset": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("mcp_server_name")),
										},
										CustomType: customfield.NewNestedObjectType[BetaAgentsToolsDataSourceModelMCPToolset](ctx),
										Attributes: map[string]schema.Attribute{
											"configs": schema.ListNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectListType[BetaAgentsToolsMCPToolsetConfigsDataSourceModel](ctx),
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"enabled": schema.BoolAttribute{
															Computed: true,
														},
														"name": schema.StringAttribute{
															Computed: true,
														},
														"permission_policy": schema.StringAttribute{
															Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
															Computed:    true,
															Validators: []validator.String{
																stringvalidator.OneOfCaseInsensitive(
																	"always_allow",
																	"always_ask",
																	"auto",
																),
															},
														},
													},
												},
											},
											"default_config": schema.SingleNestedAttribute{
												Description: "Resolved default configuration for all tools from an MCP server.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectType[BetaAgentsToolsMCPToolsetDefaultConfigDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for tool execution.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive(
																"always_allow",
																"always_ask",
																"auto",
															),
														},
													},
												},
											},
											"mcp_server_name": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"custom": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(
												path.MatchRelative().AtName("description"),
												path.MatchRelative().AtName("input_schema"),
												path.MatchRelative().AtName("name"),
											),
										},
										CustomType: customfield.NewNestedObjectType[BetaAgentsToolsDataSourceModelCustom](ctx),
										Attributes: map[string]schema.Attribute{
											"description": schema.StringAttribute{
												Computed: true,
											},
											"input_schema": schema.StringAttribute{
												Description: "JSON Schema for custom tool input parameters.",
												Computed:    true,
												CustomType:  jsontypes.NormalizedType{},
											},
											"name": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
								Validators: []validator.Object{},
							},
						},
						"updated_at": schema.StringAttribute{
							Description: "A timestamp in RFC 3339 format",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"version": schema.Int64Attribute{
							Description: "The agent's current version. Starts at 1 and increments when the agent is modified.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *BetaAgentsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaAgentsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
