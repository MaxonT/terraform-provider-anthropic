// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_agent

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaAgentResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Managed Agents `agent`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name for the agent.",
				Required:    true,
			},
			"model": schema.SingleNestedAttribute{
				Description: "Model identifier. Accepts the [model string](https://platform.claude.com/docs/en/about-claude/models/overview#latest-models-comparison), e.g. `claude-opus-5-5`, or a `model_config` object for additional configuration control",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						Description: "The model that will power your agent.\n\nSee [models](https://docs.anthropic.com/en/docs/models-overview) for additional details and options.",
						Required:    true,
					},
					"effort": schema.StringAttribute{
						Description: "How hard Claude works on each inference call. Accepts a bare level string (`\"high\"`) or `{\"type\": \"high\"}`. On create, omitting it resolves the per-model default; on update, omitting it leaves the stored value unchanged.\nAvailable values: \"low\", \"medium\", \"high\", \"xhigh\", \"max\".",
						Computed:    true,
						Optional:    true,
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
						Description: "Geographic region for model inference. When unset, requests fall through to the workspace's default_inference_geo. On update, `model` is whole-object replacement — omitting inference_geo clears it.",
						Optional:    true,
					},
					"speed": schema.StringAttribute{
						Description: "Inference speed mode. `fast` provides significantly faster output token generation at premium pricing. Defaults to `standard`. Not all models support `fast`; invalid combinations are rejected at create time.\nAvailable values: \"standard\", \"fast\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("standard", "fast"),
						},
					},
				},
			},
			"description": schema.StringAttribute{
				Description: "Description of what the agent does.",
				Optional:    true,
			},
			"system": schema.StringAttribute{
				Description: "System prompt for the agent.",
				Optional:    true,
			},
			"metadata": schema.MapAttribute{
				Description: "Arbitrary key-value metadata. Maximum 16 pairs, keys up to 64 chars, values up to 512 chars.",
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"mcp_servers": schema.ListNestedAttribute{
				Description: "MCP servers this agent connects to. Maximum 20. Names must be unique within the array. Every server must be referenced by an `mcp_toolset` in `tools`; unreferenced servers are rejected. See the [MCP connector guide](https://platform.claude.com/docs/en/managed-agents/mcp-connector).",
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaAgentMCPServersModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"url": schema.SingleNestedAttribute{
							Required: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("name"), path.MatchRelative().AtName("url")),
							},
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Description: "Unique name for this server, referenced by mcp_toolset configurations. 1-255 characters.",
									Optional:    true,
								},
								"url": schema.StringAttribute{
									Description: "Endpoint URL for the MCP server.",
									Optional:    true,
									Sensitive:   true,
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"multiagent": schema.SingleNestedAttribute{
				Description: "Multiagent orchestration configuration.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"coordinator": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("agents")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("multiagent_20261001")),
						},
						Attributes: map[string]schema.Attribute{
							"agents": schema.ListNestedAttribute{
								Description: "Agents the coordinator may spawn as session threads. 1–20 entries. Each entry is an agent ID string, a versioned `{\"type\":\"agent\",\"id\",\"version\"}` reference, or `{\"type\":\"self\"}` to allow recursive self-invocation. Entries must reference distinct agents (after resolving `self` and string forms); at most one `self`. Referenced agents must exist, must not be archived, and must not themselves have `multiagent` set (depth limit 1).",
								Optional:    true,
								CustomType:  customfield.NewNestedObjectListType[BetaAgentMultiagentCoordinatorAgentsModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"agent": schema.SingleNestedAttribute{
											Optional: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
												objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("self"), path.MatchRelative().AtParent().AtName("advisor")),
											},
											Attributes: map[string]schema.Attribute{
												"id": schema.StringAttribute{
													Description: "The `agent` ID.",
													Optional:    true,
												},
												"version": schema.Int64Attribute{
													Description: "The specific `agent` version to use. Omit to use the latest version. Must be at least 1 if specified.",
													Computed:    true,
													Optional:    true,
												},
											},
										},
										"self": schema.SingleNestedAttribute{
											Description: "If this entry is replaced with another agent outside Terraform, the plan does not show the change.",
											Optional:    true,
											Attributes:  map[string]schema.Attribute{},
										},
										"advisor": schema.SingleNestedAttribute{
											Optional: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("model")),
											},
											Attributes: map[string]schema.Attribute{
												"model": schema.StringAttribute{
													Description: "A Claude model id. The model must be permitted as an advisor for this agent's model.",
													Optional:    true,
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
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"advisor": schema.SingleNestedAttribute{
								Description: "Whether the session's primary thread can consult an advisor model. Defaults to disabled.",
								Computed:    true,
								Optional:    true,
								CustomType:  customfield.NewNestedObjectType[BetaAgentMultiagentMultiagent20261001AdvisorModel](ctx),
								Attributes: map[string]schema.Attribute{
									"enabled": schema.SingleNestedAttribute{
										Optional: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("model")),
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
										},
										Attributes: map[string]schema.Attribute{
											"model": schema.StringAttribute{
												Description: "A Claude model id. The model must be permitted as an advisor for this agent's model.",
												Optional:    true,
											},
										},
									},
									"disabled": schema.SingleNestedAttribute{
										Optional:   true,
										Attributes: map[string]schema.Attribute{},
									},
								},
							},
							"subagents": schema.SingleNestedAttribute{
								Description: "Whether the agent can spawn session threads. Defaults to enabled.",
								Computed:    true,
								Optional:    true,
								CustomType:  customfield.NewNestedObjectType[BetaAgentMultiagentMultiagent20261001SubagentsModel](ctx),
								Attributes: map[string]schema.Attribute{
									"enabled": schema.SingleNestedAttribute{
										Optional: true,
										Validators: []validator.Object{
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
										},
										Attributes: map[string]schema.Attribute{
											"inline_agents": schema.StringAttribute{
												Description: "Whether the agent can define inline agents when it spawns session threads. Defaults to enabled.\nAvailable values: \"enabled\", \"disabled\".",
												Computed:    true,
												Optional:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("enabled", "disabled"),
												},
											},
											"predefined_agents": schema.ListNestedAttribute{
												Description: "Predefined agents that this agent can spawn as session threads. At most 20. Defaults to null. Null and an empty list both mean no predefined agents. This list is separate from `workflows.predefined_agents`, and an agent in one list is not added to the other.",
												Optional:    true,
												CustomType:  customfield.NewNestedObjectListType[BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsModel](ctx),
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"agent": schema.SingleNestedAttribute{
															Optional: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
																objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("self")),
															},
															Attributes: map[string]schema.Attribute{
																"id": schema.StringAttribute{
																	Description: "The `agent` ID.",
																	Optional:    true,
																},
																"version": schema.Int64Attribute{
																	Description: "The specific `agent` version to use. Omit to use the latest version. Must be at least 1 if specified.",
																	Computed:    true,
																	Optional:    true,
																},
															},
														},
														"self": schema.SingleNestedAttribute{
															Description: "If this entry is replaced with another agent outside Terraform, the plan does not show the change.",
															Optional:    true,
															Attributes:  map[string]schema.Attribute{},
														},
													},
													Validators: []validator.Object{},
												},
											},
										},
									},
									"disabled": schema.SingleNestedAttribute{
										Optional:   true,
										Attributes: map[string]schema.Attribute{},
									},
								},
							},
							"workflows": schema.SingleNestedAttribute{
								Description: "Whether the agent can start workflow runs. Defaults to enabled.",
								Computed:    true,
								Optional:    true,
								CustomType:  customfield.NewNestedObjectType[BetaAgentMultiagentMultiagent20261001WorkflowsModel](ctx),
								Attributes: map[string]schema.Attribute{
									"enabled": schema.SingleNestedAttribute{
										Optional: true,
										Validators: []validator.Object{
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
										},
										Attributes: map[string]schema.Attribute{
											"inline_agents": schema.StringAttribute{
												Description: "Whether a run's plan can define inline agents. Defaults to enabled.\nAvailable values: \"enabled\", \"disabled\".",
												Computed:    true,
												Optional:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("enabled", "disabled"),
												},
											},
											"predefined_agents": schema.ListNestedAttribute{
												Description: "Predefined agents that a run's plan can use. At most 20. Defaults to null. Null and an empty list both mean no predefined agents. This list is separate from `subagents.predefined_agents`, and an agent in one list is not added to the other.",
												Optional:    true,
												CustomType:  customfield.NewNestedObjectListType[BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsModel](ctx),
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"agent": schema.SingleNestedAttribute{
															Optional: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
																objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("self")),
															},
															Attributes: map[string]schema.Attribute{
																"id": schema.StringAttribute{
																	Description: "The `agent` ID.",
																	Optional:    true,
																},
																"version": schema.Int64Attribute{
																	Description: "The specific `agent` version to use. Omit to use the latest version. Must be at least 1 if specified.",
																	Computed:    true,
																	Optional:    true,
																},
															},
														},
														"self": schema.SingleNestedAttribute{
															Description: "If this entry is replaced with another agent outside Terraform, the plan does not show the change.",
															Optional:    true,
															Attributes:  map[string]schema.Attribute{},
														},
													},
													Validators: []validator.Object{},
												},
											},
										},
									},
									"disabled": schema.SingleNestedAttribute{
										Optional:   true,
										Attributes: map[string]schema.Attribute{},
									},
								},
							},
						},
					},
				},
			},
			"skills": schema.ListNestedAttribute{
				Description: "Skills available to the agent.",
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaAgentSkillsModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"anthropic": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("skill_id")),
								objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("custom")),
							},
							Attributes: map[string]schema.Attribute{
								"skill_id": schema.StringAttribute{
									Description: `Identifier of the Anthropic skill (e.g., "xlsx").`,
									Optional:    true,
								},
								"version": schema.StringAttribute{
									Description: "Version to pin. Defaults to latest if omitted.",
									Computed:    true,
									Optional:    true,
								},
							},
						},
						"custom": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("skill_id")),
							},
							Attributes: map[string]schema.Attribute{
								"skill_id": schema.StringAttribute{
									Description: `Tagged ID of the custom skill (e.g., "skill_01XJ5...").`,
									Optional:    true,
								},
								"version": schema.StringAttribute{
									Description: "Version to pin. Defaults to latest if omitted.",
									Computed:    true,
									Optional:    true,
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"tools": schema.ListNestedAttribute{
				Description: "Tool configurations available to the agent. Maximum of 256 tools across all toolsets allowed.",
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaAgentToolsModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"agent_toolset_20260401": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("mcp_toolset"), path.MatchRelative().AtParent().AtName("custom")),
							},
							Attributes: map[string]schema.Attribute{
								"configs": schema.ListNestedAttribute{
									Description: "Per-tool configuration overrides.",
									Computed:    true,
									Optional:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaAgentToolsAgentToolset20260401ConfigsModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"bash": schema.SingleNestedAttribute{
												Optional: true,
												Validators: []validator.Object{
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
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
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
												Optional: true,
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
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
												Optional: true,
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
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
												Optional: true,
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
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
												Optional: true,
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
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
												Optional: true,
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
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
												Optional: true,
												Attributes: map[string]schema.Attribute{
													"allowed_domains": schema.ListAttribute{
														Description: `Only fetch URLs whose host is one of these domains or a subdomain of one. Each entry is a plain hostname like "docs.example.com" (no scheme, port, or path). At most 64 entries; an empty list is rejected (omit the field instead). Cannot be combined with blocked_domains.`,
														Optional:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"blocked_domains": schema.ListAttribute{
														Description: `Never fetch URLs whose host is one of these domains or a subdomain of one. Each entry is a plain hostname like "ads.example.com" (no scheme, port, or path). At most 64 entries; an empty list is rejected (omit the field instead). Cannot be combined with allowed_domains.`,
														Optional:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"max_content_tokens": schema.Int64Attribute{
														Description: "Maximum number of tokens of fetched text content to include in context per call. Does not apply to binary content such as PDFs.",
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive(
																"always_allow",
																"always_ask",
																"auto",
															),
														},
													},
													"url_sources": schema.SingleNestedAttribute{
														Description: "Which sources contribute URLs the tool may fetch. Omit to allow every source.",
														Optional:    true,
														Attributes: map[string]schema.Attribute{
															"client_tool_results": schema.SingleNestedAttribute{
																Description: `Which custom tools' results contribute URLs that may be fetched: "all" (the default), "none", or an only or except list. Each name in a list must be a custom tool in the same tools array.`,
																Optional:    true,
																Attributes: map[string]schema.Attribute{
																	"all": schema.SingleNestedAttribute{
																		Optional: true,
																		Validators: []validator.Object{
																			objectvalidator.ExactlyOneOf(
																				path.MatchRelative().AtParent().AtName("none"),
																				path.MatchRelative().AtParent().AtName("only"),
																				path.MatchRelative().AtParent().AtName("except"),
																			),
																		},
																		Attributes: map[string]schema.Attribute{},
																	},
																	"none": schema.SingleNestedAttribute{
																		Optional:   true,
																		Attributes: map[string]schema.Attribute{},
																	},
																	"only": schema.SingleNestedAttribute{
																		Optional: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "none" to allow no tool's results.`,
																				Optional:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Required:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																	"except": schema.SingleNestedAttribute{
																		Optional: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results do not contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "all" to leave out no tool's results.`,
																				Optional:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Required:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																},
															},
															"server_tool_results": schema.SingleNestedAttribute{
																Description: `Which of the web_search and web_fetch tools' results contribute URLs that may be fetched: "all" (the default), "none", or an only or except list. Each name in a list must be "web_search" or "web_fetch".`,
																Optional:    true,
																Attributes: map[string]schema.Attribute{
																	"all": schema.SingleNestedAttribute{
																		Optional: true,
																		Validators: []validator.Object{
																			objectvalidator.ExactlyOneOf(
																				path.MatchRelative().AtParent().AtName("none"),
																				path.MatchRelative().AtParent().AtName("only"),
																				path.MatchRelative().AtParent().AtName("except"),
																			),
																		},
																		Attributes: map[string]schema.Attribute{},
																	},
																	"none": schema.SingleNestedAttribute{
																		Optional:   true,
																		Attributes: map[string]schema.Attribute{},
																	},
																	"only": schema.SingleNestedAttribute{
																		Optional: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "none" to allow no tool's results.`,
																				Optional:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Required:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																	"except": schema.SingleNestedAttribute{
																		Optional: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results do not contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "all" to leave out no tool's results.`,
																				Optional:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Required:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																},
															},
															"user_input": schema.StringAttribute{
																Description: "Whether URLs in the text of user messages may be fetched: \"all\" (the default) or \"none\".\nAvailable values: \"all\", \"none\".",
																Optional:    true,
																Validators: []validator.String{
																	stringvalidator.OneOfCaseInsensitive("all", "none"),
																},
															},
														},
													},
												},
											},
											"web_search": schema.SingleNestedAttribute{
												Optional: true,
												Attributes: map[string]schema.Attribute{
													"allowed_domains": schema.ListAttribute{
														Description: `Only return search results whose host is one of these domains or a subdomain of one. Each entry is a plain hostname like "docs.example.com" (no scheme or port; an optional path suffix is accepted). At most 64 entries; an empty list is rejected (omit the field instead). Cannot be combined with blocked_domains.`,
														Optional:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"blocked_domains": schema.ListAttribute{
														Description: `Never return search results whose host is one of these domains or a subdomain of one. Each entry is a plain hostname like "ads.example.com" (no scheme or port; an optional path suffix is accepted). At most 64 entries; an empty list is rejected (omit the field instead). Cannot be combined with allowed_domains.`,
														Optional:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"enabled": schema.BoolAttribute{
														Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
														Computed:    true,
														Optional:    true,
													},
													"permission_policy": schema.StringAttribute{
														Description: "Permission policy for this tool. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
														Computed:    true,
														Optional:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive(
																"always_allow",
																"always_ask",
																"auto",
															),
														},
													},
													"user_location": schema.SingleNestedAttribute{
														Description: "Approximate user location for search result localization.",
														Optional:    true,
														Attributes: map[string]schema.Attribute{
															"city": schema.StringAttribute{
																Description: "City name.",
																Optional:    true,
															},
															"country": schema.StringAttribute{
																Description: "Two-letter ISO 3166-1 country code, uppercase.",
																Optional:    true,
															},
															"region": schema.StringAttribute{
																Description: "Region or state name.",
																Optional:    true,
															},
															"timezone": schema.StringAttribute{
																Description: `IANA timezone identifier, e.g. "America/Los_Angeles".`,
																Optional:    true,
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
									Description: "Default configuration applied to all tools in this set.",
									Computed:    true,
									Optional:    true,
									CustomType:  customfield.NewNestedObjectType[BetaAgentToolsAgentToolset20260401DefaultConfigModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Description: "Whether tools are enabled and available to Claude by default. Defaults to true if not specified.",
											Computed:    true,
											Optional:    true,
										},
										"permission_policy": schema.StringAttribute{
											Description: "Default permission policy for tools. Controls whether tool calls are auto-approved or require confirmation.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
											Computed:    true,
											Optional:    true,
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
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("mcp_server_name")),
							},
							Attributes: map[string]schema.Attribute{
								"mcp_server_name": schema.StringAttribute{
									Description: "Name of the MCP server. Must match a server name from the mcp_servers array. 1-255 characters.",
									Optional:    true,
								},
								"configs": schema.ListNestedAttribute{
									Description: "Per-tool configuration overrides.",
									Computed:    true,
									Optional:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaAgentToolsMCPToolsetConfigsModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Description: "Name of the MCP tool to configure. 1-128 characters.",
												Required:    true,
											},
											"enabled": schema.BoolAttribute{
												Description: "Whether this tool is enabled. Overrides the `default_config` setting.",
												Computed:    true,
												Optional:    true,
											},
											"permission_policy": schema.StringAttribute{
												Description: "Permission policy for this tool. Overrides the `default_config` setting.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
												Computed:    true,
												Optional:    true,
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
									Description: "Default configuration for all tools from this server.",
									Computed:    true,
									Optional:    true,
									CustomType:  customfield.NewNestedObjectType[BetaAgentToolsMCPToolsetDefaultConfigModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Description: "Whether tools are enabled by default. Defaults to true if not specified.",
											Computed:    true,
											Optional:    true,
										},
										"permission_policy": schema.StringAttribute{
											Description: "Default permission policy for tools from this server.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
											Computed:    true,
											Optional:    true,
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
						"custom": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(
									path.MatchRelative().AtName("description"),
									path.MatchRelative().AtName("input_schema"),
									path.MatchRelative().AtName("name"),
								),
							},
							Attributes: map[string]schema.Attribute{
								"description": schema.StringAttribute{
									Description: "Description of what the tool does, shown to the agent to help it decide when to use the tool.",
									Optional:    true,
								},
								"input_schema": schema.StringAttribute{
									Description: "JSON Schema defining the expected input parameters for the tool.",
									Optional:    true,
									CustomType:  jsontypes.NormalizedType{},
								},
								"name": schema.StringAttribute{
									Description: "Unique name for the tool. 1-128 characters; letters, digits, underscores, and hyphens.",
									Optional:    true,
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"execution_identity": schema.SingleNestedAttribute{
				Description: "Execution principal for runs of this agent. Omitting it, sending null, or sending `{\"type\": \"service_account\"}` stores the default.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[BetaAgentExecutionIdentityModel](ctx),
				Attributes: map[string]schema.Attribute{
					"aws_role": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("role_arn")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("service_account")),
						},
						Attributes: map[string]schema.Attribute{
							"role_arn": schema.StringAttribute{
								Description: `The IAM role's ARN, e.g. "arn:aws:iam::123456789012:role/my-agent-runner". Maximum 2048 characters.`,
								Optional:    true,
							},
						},
					},
					"service_account": schema.SingleNestedAttribute{
						Optional:   true,
						Attributes: map[string]schema.Attribute{},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"deletion_protection": protection.Attribute(),
			"archived_at": schema.StringAttribute{
				Description:   "When the agent was archived. Null if not archived.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "A timestamp in RFC 3339 format",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "A timestamp in RFC 3339 format",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"version": schema.Int64Attribute{
				Description:   "The agent's current version. Starts at 1 and increments when the agent is modified.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaAgentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaAgentResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
