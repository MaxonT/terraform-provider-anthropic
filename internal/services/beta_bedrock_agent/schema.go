// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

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

var _ resource.ResourceWithConfigValidators = (*BetaBedrockAgentResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Managed Agents `agent` on Amazon Bedrock.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique identifier of the agent.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"execution_identity": schema.SingleNestedAttribute{
				Description: "The IAM role, in your account, that a session of this agent can take when its create-session request names no role (see the text of `execution_identity` on create session), as an object: `{\"type\": \"aws_role\", \"role_arn\": \"<role ARN>\"}`. This field is required: if a create-agent request names no role, or an empty one, Amazon Bedrock refuses it with a 400 error. The role cannot be set, changed or removed after the agent is created: a different role needs a new agent. This field does not limit the roles of the agent's sessions: a create-session request can name another role. It is not the execution role of the session's sandbox. Only a caller that signs in as an IAM role can send a role, so only such a caller can create an agent.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"aws_role": schema.SingleNestedAttribute{
						Required: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("role_arn")),
						},
						Attributes: map[string]schema.Attribute{
							"role_arn": schema.StringAttribute{
								Description: `The IAM role's ARN, e.g. "arn:aws:iam::123456789012:role/my-agent-runner". Maximum 2048 characters.`,
								Optional:    true,
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name for the agent.",
				Required:    true,
			},
			"model": schema.SingleNestedAttribute{
				Description: "Model identifier. Amazon Bedrock takes an inference profile ID, such as `us.anthropic.claude-sonnet-5-5`. The prefix of the ID, such as `us.`, `eu.` or `global.`, decides where the model runs. Amazon Bedrock refuses these with a 400 error: a Claude model name (`claude-sonnet-5-5`), an ID with no geography prefix (`anthropic.claude-sonnet-5-5`) and an inference profile ARN. Send the inference profile ID as a string, or as `id` in an object.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						Description: "The inference profile ID of the model, such as `us.anthropic.claude-sonnet-5-5`.",
						Required:    true,
					},
					"effort": schema.StringAttribute{
						Description: "How hard Claude works on each inference call. Accepts a bare level string (`\"high\"`) or `{\"type\": \"high\"}`. When omitted, the model's default level applies, if the model has one. An agent update that omits it and sends the stored model ID keeps the stored level, if the model still accepts that level.\nAvailable values: \"low\", \"medium\", \"high\", \"xhigh\", \"max\".",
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
				Description: "MCP servers this agent connects to. Maximum 20. Names must be unique within the array. Every server must be referenced by an `mcp_toolset` in `tools`; unreferenced servers are rejected. Null is treated as an empty array.",
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentMCPServersModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"aws_agentcore_gateway": schema.SingleNestedAttribute{
							Required: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("gateway_arn"), path.MatchRelative().AtName("name")),
							},
							Attributes: map[string]schema.Attribute{
								"gateway_arn": schema.StringAttribute{
									Description: "ARN of the gateway. Each server of an agent names a different gateway.",
									Optional:    true,
								},
								"name": schema.StringAttribute{
									Description: "Unique name for this server, referenced by mcp_toolset configurations. 1-255 characters.",
									Optional:    true,
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"multiagent": schema.SingleNestedAttribute{
				Description: "Multiagent orchestration configuration. Amazon Bedrock supports only the `coordinator` type: a request with any other type fails with a 400 error.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"coordinator": schema.SingleNestedAttribute{
						Required: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("agents")),
						},
						Attributes: map[string]schema.Attribute{
							"agents": schema.ListNestedAttribute{
								Description: "Agents the coordinator may spawn as session threads. 1–20 entries. Each entry is an agent ID string, a versioned `{\"type\":\"agent\",\"id\",\"version\"}` reference, or `{\"type\":\"self\"}` to allow recursive self-invocation. Entries must reference distinct agents (after resolving `self` and string forms); at most one `self`. No two entries can name agents with the same name, in any letter case. Referenced agents must exist, must not be archived, and must not themselves have `multiagent` set (depth limit 1).",
								Optional:    true,
								CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentMultiagentCoordinatorAgentsModel](ctx),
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
				},
			},
			"skills": schema.ListNestedAttribute{
				Description: "Folders of skills available to the agent. Maximum 20. Null is treated as an empty array.",
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentSkillsModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"sandbox_path": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("path")),
								objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("s3_mount")),
							},
							Attributes: map[string]schema.Attribute{
								"path": schema.StringAttribute{
									Description: "Absolute path of the folder. Up to 1024 printable ASCII characters, with no \"..\" segment and no template variable. Not `/mnt/memory` or anything under it, because sessions write there.",
									Optional:    true,
								},
							},
						},
						"s3_mount": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(
									path.MatchRelative().AtName("mount_path"),
									path.MatchRelative().AtName("region"),
									path.MatchRelative().AtName("s3_uri"),
								),
							},
							Attributes: map[string]schema.Attribute{
								"mount_path": schema.StringAttribute{
									Description: "Where the folder is mounted in the sandbox: a path under `/mnt/` of letters, digits, `.`, `_`, `-` and `/`, with no empty, \".\" or \"..\" segment and no trailing `/`. Up to 1024 characters, and up to 255 characters in each segment. A segment is the text between two `/`, or the text after the last `/`. Not `/mnt/workspace`, `/mnt/memory`, or anything under either.",
									Optional:    true,
								},
								"region": schema.StringAttribute{
									Description: "AWS Region of the bucket, such as `us-east-1`.",
									Optional:    true,
								},
								"s3_uri": schema.StringAttribute{
									Description:   "The S3 folder, as `s3://bucket/folder/` with one or more folder names. Up to 1024 characters, with any `{session_id}` filled in. The bucket must be a general purpose bucket. Use the bucket's name, not an access point alias. A folder name can be the template variable `{session_id}`. Send those characters as written: the service replaces them with each session's own ID when that session is created.",
									Optional:      true,
									CustomType:    customfield.URLStringType{},
									PlanModifiers: []planmodifier.String{customfield.KeepNormalizedString[customfield.URLNormalizer]()},
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"tools": schema.ListNestedAttribute{
				Description: "Tool configurations available to the agent. Maximum 128. Null is treated as an empty array. `web_fetch` and `web_search` are not supported on Amazon Bedrock: a `configs` entry that names either fails with a 400 error.",
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"agent_toolset_20260401": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.ExactlyOneOf(
									path.MatchRelative().AtParent().AtName("mcp_toolset"),
									path.MatchRelative().AtParent().AtName("custom"),
									path.MatchRelative().AtParent().AtName("memory_toolset_20261030"),
								),
							},
							Attributes: map[string]schema.Attribute{
								"configs": schema.ListNestedAttribute{
									Description: "Per-tool configuration overrides.",
									Computed:    true,
									Optional:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsModel](ctx),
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
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel](ctx),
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
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel](ctx),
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
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel](ctx),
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
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel](ctx),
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
									CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigModel](ctx),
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
									CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsMCPToolsetConfigsModel](ctx),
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
									CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetDefaultConfigModel](ctx),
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
						"memory_toolset_20261030": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"configs": schema.ListNestedAttribute{
									Description: "Per-tool configuration overrides. Null is treated as an empty array.",
									Computed:    true,
									Optional:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsMemoryToolset20261030ConfigsModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Description: "The memory tool this entry configures. At most one entry per tool.\nAvailable values: \"memory_list\", \"memory_read\", \"memory_search\", \"memory_write\", \"memory_str_replace\", \"memory_append\", \"memory_delete\".",
												Required:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"memory_list",
														"memory_read",
														"memory_search",
														"memory_write",
														"memory_str_replace",
														"memory_append",
														"memory_delete",
													),
												},
											},
											"enabled": schema.BoolAttribute{
												Description: "Whether this tool is enabled and available to Claude. Overrides the default_config setting.",
												Computed:    true,
												Optional:    true,
											},
											"permission_policy": schema.StringAttribute{
												Description: "Permission policy for this tool. Overrides the default_config setting.\nAvailable values: \"always_allow\", \"always_ask\", \"auto\".",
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
											"type": schema.StringAttribute{
												Description: "Optional. Must equal `name`.\nAvailable values: \"memory_list\", \"memory_read\", \"memory_search\", \"memory_write\", \"memory_str_replace\", \"memory_append\", \"memory_delete\".",
												Computed:    true,
												Optional:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"memory_list",
														"memory_read",
														"memory_search",
														"memory_write",
														"memory_str_replace",
														"memory_append",
														"memory_delete",
													),
												},
											},
										},
									},
								},
								"default_config": schema.SingleNestedAttribute{
									Description: "Default configuration applied to all tools in this set. Defaults: `enabled` true, `permission_policy` `always_allow`.",
									Computed:    true,
									Optional:    true,
									CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigModel](ctx),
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
					},
					Validators: []validator.Object{},
				},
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
				Description:   "When version 1 was created. The same on every version.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"resource_arn": schema.StringAttribute{
				Description:   "ARN of the agent itself, not of an IAM role. It never changes. Null for an agent that was created without one.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "When this version was written.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"version": schema.Int64Attribute{
				Description:   "The agent's current version. Starts at 1 and increments when an update changes the agent.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"created_by": schema.SingleNestedAttribute{
				Description: "The caller that created the agent. The same on every version. Null when no creator was recorded.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentCreatedByModel](ctx),
				Attributes: map[string]schema.Attribute{
					"person_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("issuer"), path.MatchRelative().AtName("subject")),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("role_actor")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentCreatedByModelPersonActor](ctx),
						Attributes: map[string]schema.Attribute{
							"issuer": schema.StringAttribute{
								Description: "The person's identity provider.",
								Computed:    true,
							},
							"subject": schema.StringAttribute{
								Description: "The person's subject at that identity provider.",
								Computed:    true,
							},
						},
					},
					"role_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("arn"), path.MatchRelative().AtName("role_id")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentCreatedByModelRoleActor](ctx),
						Attributes: map[string]schema.Attribute{
							"arn": schema.StringAttribute{
								Description: "The IAM role's ARN.",
								Computed:    true,
							},
							"role_id": schema.StringAttribute{
								Description: "The IAM role's unique ID.",
								Computed:    true,
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaBedrockAgentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaBedrockAgentResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
