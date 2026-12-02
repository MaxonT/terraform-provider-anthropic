// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_deployment

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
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

var _ datasource.DataSourceWithConfigValidators = (*BetaDeploymentsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"agent_id": schema.StringAttribute{
				Description: "Filter by agent ID.",
				Optional:    true,
			},
			"created_at_gte": schema.StringAttribute{
				Description: "Return deployments created at or after this time (inclusive).",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at_lte": schema.StringAttribute{
				Description: "Return deployments created at or before this time (inclusive).",
				Optional:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"include_archived": schema.BoolAttribute{
				Description: "When true, includes archived deployments. Default: false (exclude archived).",
				Optional:    true,
			},
			"status": schema.StringAttribute{
				Description: "Filter by status: `active` or `paused`. Omit for both. To include archived deployments, use `include_archived` instead; the two cannot be combined.\nAvailable values: \"active\", \"paused\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("active", "paused"),
				},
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
				CustomType:  customfield.NewNestedObjectListType[BetaDeploymentsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Unique identifier for this deployment.",
							Computed:    true,
						},
						"agent": schema.SingleNestedAttribute{
							Description: "Reference to the agent this deployment runs, resolved to a concrete version.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaDeploymentsAgentDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Computed: true,
								},
								"version": schema.Int64Attribute{
									Computed: true,
								},
							},
						},
						"archived_at": schema.StringAttribute{
							Description: "Time the deployment was archived. Null if not archived.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"created_at": schema.StringAttribute{
							Description: "Time the deployment was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"description": schema.StringAttribute{
							Description: "Description of what the deployment does.",
							Computed:    true,
						},
						"environment_id": schema.StringAttribute{
							Description: "ID of the `environment` where sessions run.",
							Computed:    true,
						},
						"initial_events": schema.ListNestedAttribute{
							Description: "Events sent to each session immediately after creation.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[BetaDeploymentsInitialEventsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"user_message": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("content")),
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("user_define_outcome"), path.MatchRelative().AtParent().AtName("system_message")),
										},
										CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsDataSourceModelUserMessage](ctx),
										Attributes: map[string]schema.Attribute{
											"content": schema.ListNestedAttribute{
												Description: "Array of content blocks for the user message.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectListType[BetaDeploymentsInitialEventsUserMessageContentDataSourceModel](ctx),
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"text": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("text")),
																objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("image"), path.MatchRelative().AtParent().AtName("document")),
															},
															CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDataSourceModelText](ctx),
															Attributes: map[string]schema.Attribute{
																"text": schema.StringAttribute{
																	Description: "The text content.",
																	Computed:    true,
																},
															},
														},
														"image": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("source")),
															},
															CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDataSourceModelImage](ctx),
															Attributes: map[string]schema.Attribute{
																"source": schema.SingleNestedAttribute{
																	Description: "The source of the image data.",
																	Computed:    true,
																	CustomType:  customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModel](ctx),
																	Attributes: map[string]schema.Attribute{
																		"base64": schema.SingleNestedAttribute{
																			Computed: true,
																			Validators: []validator.Object{
																				objectvalidator.AlsoRequires(path.MatchRelative().AtName("data"), path.MatchRelative().AtName("media_type")),
																				objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("url"), path.MatchRelative().AtParent().AtName("file")),
																			},
																			CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelBase64](ctx),
																			Attributes: map[string]schema.Attribute{
																				"data": schema.StringAttribute{
																					Description: "Base64-encoded image data.",
																					Computed:    true,
																				},
																				"media_type": schema.StringAttribute{
																					Description: `MIME type of the image (e.g., "image/png", "image/jpeg", "image/gif", "image/webp").`,
																					Computed:    true,
																				},
																			},
																		},
																		"url": schema.SingleNestedAttribute{
																			Computed: true,
																			Validators: []validator.Object{
																				objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
																			},
																			CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelURL](ctx),
																			Attributes: map[string]schema.Attribute{
																				"url": schema.StringAttribute{
																					Description: "URL of the image to fetch.",
																					Computed:    true,
																				},
																			},
																		},
																		"file": schema.SingleNestedAttribute{
																			Computed: true,
																			Validators: []validator.Object{
																				objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
																			},
																			CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentImageSourceDataSourceModelFile](ctx),
																			Attributes: map[string]schema.Attribute{
																				"file_id": schema.StringAttribute{
																					Description: "ID of a previously uploaded file.",
																					Computed:    true,
																				},
																			},
																		},
																	},
																},
															},
														},
														"document": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("source")),
															},
															CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDataSourceModelDocument](ctx),
															Attributes: map[string]schema.Attribute{
																"source": schema.SingleNestedAttribute{
																	Description: "The source of the document data.",
																	Computed:    true,
																	CustomType:  customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModel](ctx),
																	Attributes: map[string]schema.Attribute{
																		"base64": schema.SingleNestedAttribute{
																			Computed: true,
																			Validators: []validator.Object{
																				objectvalidator.AlsoRequires(path.MatchRelative().AtName("data"), path.MatchRelative().AtName("media_type")),
																				objectvalidator.ExactlyOneOf(
																					path.MatchRelative().AtParent().AtName("text"),
																					path.MatchRelative().AtParent().AtName("url"),
																					path.MatchRelative().AtParent().AtName("file"),
																				),
																			},
																			CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelBase64](ctx),
																			Attributes: map[string]schema.Attribute{
																				"data": schema.StringAttribute{
																					Description: "Base64-encoded document data.",
																					Computed:    true,
																				},
																				"media_type": schema.StringAttribute{
																					Description: `MIME type of the document (e.g., "application/pdf").`,
																					Computed:    true,
																				},
																			},
																		},
																		"text": schema.SingleNestedAttribute{
																			Computed: true,
																			Validators: []validator.Object{
																				objectvalidator.AlsoRequires(path.MatchRelative().AtName("data")),
																			},
																			CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelText](ctx),
																			Attributes: map[string]schema.Attribute{
																				"data": schema.StringAttribute{
																					Description: "The plain text content.",
																					Computed:    true,
																				},
																			},
																		},
																		"url": schema.SingleNestedAttribute{
																			Computed: true,
																			Validators: []validator.Object{
																				objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
																			},
																			CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelURL](ctx),
																			Attributes: map[string]schema.Attribute{
																				"url": schema.StringAttribute{
																					Description: "URL of the document to fetch.",
																					Computed:    true,
																				},
																			},
																		},
																		"file": schema.SingleNestedAttribute{
																			Computed: true,
																			Validators: []validator.Object{
																				objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
																			},
																			CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserMessageContentDocumentSourceDataSourceModelFile](ctx),
																			Attributes: map[string]schema.Attribute{
																				"file_id": schema.StringAttribute{
																					Description: "ID of a previously uploaded file.",
																					Computed:    true,
																				},
																			},
																		},
																	},
																},
																"context": schema.StringAttribute{
																	Description: "Additional context about the document for the model.",
																	Computed:    true,
																},
																"title": schema.StringAttribute{
																	Description: "The title of the document.",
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
									"user_define_outcome": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("description"), path.MatchRelative().AtName("rubric")),
										},
										CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsDataSourceModelUserDefineOutcome](ctx),
										Attributes: map[string]schema.Attribute{
											"description": schema.StringAttribute{
												Description: "What the agent should produce. This is the task specification.",
												Computed:    true,
											},
											"rubric": schema.SingleNestedAttribute{
												Description: "How to grade the outcome. Text or file reference.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"file": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
															objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("text")),
														},
														CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelFile](ctx),
														Attributes: map[string]schema.Attribute{
															"file_id": schema.StringAttribute{
																Description: "ID of the rubric file.",
																Computed:    true,
															},
														},
													},
													"text": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.AlsoRequires(path.MatchRelative().AtName("content")),
														},
														CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsUserDefineOutcomeRubricDataSourceModelText](ctx),
														Attributes: map[string]schema.Attribute{
															"content": schema.StringAttribute{
																Description: "Rubric content. Plain text or markdown — the grader treats it as freeform text.",
																Computed:    true,
															},
														},
													},
												},
											},
											"max_iterations": schema.Int64Attribute{
												Description: "Eval→revision cycles before giving up. Default 3, max 20.",
												Computed:    true,
											},
										},
									},
									"system_message": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("content")),
										},
										CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsDataSourceModelSystemMessage](ctx),
										Attributes: map[string]schema.Attribute{
											"content": schema.ListNestedAttribute{
												Description: "System content blocks to append. Text-only.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectListType[BetaDeploymentsInitialEventsSystemMessageContentDataSourceModel](ctx),
												NestedObject: schema.NestedAttributeObject{
													Attributes: map[string]schema.Attribute{
														"text": schema.SingleNestedAttribute{
															Computed: true,
															Validators: []validator.Object{
																objectvalidator.AlsoRequires(path.MatchRelative().AtName("text")),
															},
															CustomType: customfield.NewNestedObjectType[BetaDeploymentsInitialEventsSystemMessageContentDataSourceModelText](ctx),
															Attributes: map[string]schema.Attribute{
																"text": schema.StringAttribute{
																	Description: "The text content.",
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
								},
								Validators: []validator.Object{},
							},
						},
						"metadata": schema.MapAttribute{
							Description: "Arbitrary key-value metadata. Maximum 16 pairs.",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"name": schema.StringAttribute{
							Description: "Human-readable name.",
							Computed:    true,
						},
						"paused_reason": schema.SingleNestedAttribute{
							Description: "Why the deployment is `paused`. Non-null exactly when `status` is `paused`; null otherwise.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaDeploymentsPausedReasonDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"manual": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("error")),
									},
									CustomType: customfield.NewNestedObjectType[BetaDeploymentsPausedReasonDataSourceModelManual](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"error": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("error")),
									},
									CustomType: customfield.NewNestedObjectType[BetaDeploymentsPausedReasonDataSourceModelError](ctx),
									Attributes: map[string]schema.Attribute{
										"error": schema.StringAttribute{
											Description: "The failed run's error.\nAvailable values: \"environment_archived_error\", \"agent_archived_error\", \"environment_not_found_error\", \"vault_not_found_error\", \"file_not_found_error\", \"session_resource_not_found_error\", \"workspace_archived_error\", \"organization_disabled_error\", \"memory_store_archived_error\", \"skill_not_found_error\", \"vault_archived_error\", \"unknown_error\", \"self_hosted_resources_unsupported_error\", \"mcp_egress_blocked_error\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"environment_archived_error",
													"agent_archived_error",
													"environment_not_found_error",
													"vault_not_found_error",
													"file_not_found_error",
													"session_resource_not_found_error",
													"workspace_archived_error",
													"organization_disabled_error",
													"memory_store_archived_error",
													"skill_not_found_error",
													"vault_archived_error",
													"unknown_error",
													"self_hosted_resources_unsupported_error",
													"mcp_egress_blocked_error",
												),
											},
										},
									},
								},
							},
						},
						"resources": schema.ListNestedAttribute{
							Description: "Resources attached to sessions created from this deployment. Echoes the input minus write-only credentials.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[BetaDeploymentsResourcesDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"github_repository": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
											objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("file"), path.MatchRelative().AtParent().AtName("memory_store")),
										},
										CustomType: customfield.NewNestedObjectType[BetaDeploymentsResourcesDataSourceModelGitHubRepository](ctx),
										Attributes: map[string]schema.Attribute{
											"url": schema.StringAttribute{
												Description: "Github URL of the repository",
												Computed:    true,
											},
											"checkout": schema.SingleNestedAttribute{
												Description: "Branch or commit to check out. Defaults to the repository's default branch.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectType[BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"branch": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.AlsoRequires(path.MatchRelative().AtName("name")),
															objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("commit")),
														},
														CustomType: customfield.NewNestedObjectType[BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelBranch](ctx),
														Attributes: map[string]schema.Attribute{
															"name": schema.StringAttribute{
																Description: "Branch name to check out.",
																Computed:    true,
															},
														},
													},
													"commit": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.AlsoRequires(path.MatchRelative().AtName("sha")),
														},
														CustomType: customfield.NewNestedObjectType[BetaDeploymentsResourcesGitHubRepositoryCheckoutDataSourceModelCommit](ctx),
														Attributes: map[string]schema.Attribute{
															"sha": schema.StringAttribute{
																Description: "Full commit SHA to check out.",
																Computed:    true,
															},
														},
													},
												},
											},
											"mount_path": schema.StringAttribute{
												Description: "Mount path in the container. Defaults to `/workspace/<repo-name>`.",
												Computed:    true,
											},
										},
									},
									"file": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
										},
										CustomType: customfield.NewNestedObjectType[BetaDeploymentsResourcesDataSourceModelFile](ctx),
										Attributes: map[string]schema.Attribute{
											"file_id": schema.StringAttribute{
												Description: "ID of a previously uploaded file.",
												Computed:    true,
											},
											"mount_path": schema.StringAttribute{
												Description: "Mount path in the container. Defaults to `/mnt/session/uploads/<file_id>`.",
												Computed:    true,
											},
										},
									},
									"memory_store": schema.SingleNestedAttribute{
										Computed: true,
										Validators: []validator.Object{
											objectvalidator.AlsoRequires(path.MatchRelative().AtName("memory_store_id")),
										},
										CustomType: customfield.NewNestedObjectType[BetaDeploymentsResourcesDataSourceModelMemoryStore](ctx),
										Attributes: map[string]schema.Attribute{
											"memory_store_id": schema.StringAttribute{
												Description: "The memory store ID (memstore_...). Must belong to the caller's organization and workspace.",
												Computed:    true,
											},
											"access": schema.StringAttribute{
												Description: "Access mode for the mounted store. Defaults to `read_write`. `read_only` mounts the store as a read-only filesystem.\nAvailable values: \"read_write\", \"read_only\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("read_write", "read_only"),
												},
											},
											"instructions": schema.StringAttribute{
												Description: "Per-attachment guidance for the agent on how to use this store. Rendered into the memory section of the system prompt. Max 4096 chars.",
												Computed:    true,
											},
										},
									},
								},
								Validators: []validator.Object{},
							},
						},
						"schedule": schema.SingleNestedAttribute{
							Description: "Recurring cron schedule. Presence enables scheduled execution; null means manual-only. Includes computed timestamps (next fire times, last run) on the cron variant.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaDeploymentsScheduleDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"cron": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("expression"), path.MatchRelative().AtName("timezone")),
									},
									CustomType: customfield.NewNestedObjectType[BetaDeploymentsScheduleDataSourceModelCron](ctx),
									Attributes: map[string]schema.Attribute{
										"expression": schema.StringAttribute{
											Description: `5-field POSIX cron expression: minute hour day-of-month month day-of-week (e.g., "0 9 * * 1-5" for weekdays at 9am). Day-of-week is 0-7 where 0 and 7 both mean Sunday. Extended cron syntax - seconds or year fields, and the special characters L, W, #, and ? - is not supported, nor are predefined shortcuts (@daily).`,
											Computed:    true,
										},
										"timezone": schema.StringAttribute{
											Description: `IANA timezone identifier (e.g., "America/Los_Angeles", "UTC").`,
											Computed:    true,
										},
										"last_run_at": schema.StringAttribute{
											Description: "Time the most recent scheduled run actually started. Null until one completes; preserved after the deployment is archived. Manual runs do not update this.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"upcoming_runs_at": schema.ListAttribute{
											Description: "Up to 5 timestamps of upcoming cron occurrences. Non-empty for active and paused deployments (reflects what the schedule would do if unpaused); empty once the deployment is archived (`archived_at` set). Each fire is offset by a small per-schedule jitter, so a run will actually start at or shortly after its listed time.",
											Computed:    true,
											CustomType:  customfield.NewListType[timetypes.RFC3339](ctx),
											ElementType: timetypes.RFC3339Type{},
										},
									},
								},
							},
						},
						"status": schema.StringAttribute{
							Description: "Computed status of the deployment: `active` or `paused`. Archived deployments report `active` with `archived_at` set.\nAvailable values: \"active\", \"paused\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("active", "paused"),
							},
						},
						"updated_at": schema.StringAttribute{
							Description: "Time the deployment was last updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"vault_ids": schema.ListAttribute{
							Description: "Vault IDs supplying stored credentials for sessions created from this deployment.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"budget": schema.SingleNestedAttribute{
							Description: "Spend ceiling stamped onto each session created from this deployment. Absent when no budget is set.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaDeploymentsBudgetDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"limit": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("max_list_cost")),
									},
									CustomType: customfield.NewNestedObjectType[BetaDeploymentsBudgetDataSourceModelLimit](ctx),
									Attributes: map[string]schema.Attribute{
										"max_list_cost": schema.SingleNestedAttribute{
											Description: "Maximum list cost the session may accrue. List price is used regardless of any negotiated discount, so the cap fires at or before the actual charge.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaDeploymentsBudgetLimitMaxListCostDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"amount": schema.StringAttribute{
													Description: `Amount in minor units of the currency, as an integer decimal string with no leading zeros: "2500" is $25.00 and "50" is fifty cents. A string rather than a number so no float rounding is ever applied.`,
													Computed:    true,
												},
												"currency": schema.StringAttribute{
													Description: "Uppercase ISO-4217 currency code. `USD` is the only currency currently supported; the accepted set is closed and grows only when a new currency is priced.\nAvailable values: \"USD\".",
													Computed:    true,
													Validators: []validator.String{
														stringvalidator.OneOfCaseInsensitive("USD"),
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaDeploymentsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaDeploymentsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
