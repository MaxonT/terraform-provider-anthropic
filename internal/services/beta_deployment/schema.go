// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_deployment

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaDeploymentResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A deployment is a configured instance of an agent — it binds the agent to everything needed to run it autonomously: an environment, credentials, initial events, and an optional schedule.\n\nWrite-only arguments are never stored in Terraform state or shown in plan output, and setting one needs Terraform 1.11 or later. Terraform cannot see when a write-only value changes, so to send a new value, also change the argument's `_wo_version` companion.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique identifier for this deployment.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"environment_id": schema.StringAttribute{
				Description: "ID of the `environment` defining the container configuration for sessions created from this deployment.",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name for the deployment.",
				Required:    true,
			},
			"agent": schema.SingleNestedAttribute{
				Description: "Agent to deploy, given as an `agent` object with the agent's `id` and an optional `version`. The agent must exist and not be archived.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"agent": schema.SingleNestedAttribute{
						Required: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("id")),
						},
						Attributes: map[string]schema.Attribute{
							"id": schema.StringAttribute{
								Description: "The `agent` ID.",
								Optional:    true,
							},
							"version": schema.Int64Attribute{
								Description: "The agent version to deploy. If you omit it, the deployment pins the latest version when it is created or `id` changes.",
								Computed:    true,
								Optional:    true,
							},
						},
					},
				},
			},
			"initial_events": schema.ListNestedAttribute{
				Description: "Events to send to each session immediately after creation. At least 1, maximum 50.",
				Required:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"user_message": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("content")),
								objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("user_define_outcome"), path.MatchRelative().AtParent().AtName("system_message")),
							},
							Attributes: map[string]schema.Attribute{
								"content": schema.ListNestedAttribute{
									Description: "Array of content blocks for the user message.",
									Optional:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaDeploymentInitialEventsUserMessageContentModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"text": schema.SingleNestedAttribute{
												Optional: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("text")),
													objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("image"), path.MatchRelative().AtParent().AtName("document")),
												},
												Attributes: map[string]schema.Attribute{
													"text": schema.StringAttribute{
														Description: "The text content.",
														Optional:    true,
													},
												},
											},
											"image": schema.SingleNestedAttribute{
												Optional: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("source")),
												},
												Attributes: map[string]schema.Attribute{
													"source": schema.SingleNestedAttribute{
														Description: "The source of the image data.",
														Optional:    true,
														Attributes: map[string]schema.Attribute{
															"base64": schema.SingleNestedAttribute{
																Optional: true,
																Validators: []validator.Object{
																	objectvalidator.AlsoRequires(path.MatchRelative().AtName("data"), path.MatchRelative().AtName("media_type")),
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("url"), path.MatchRelative().AtParent().AtName("file")),
																},
																Attributes: map[string]schema.Attribute{
																	"data": schema.StringAttribute{
																		Description: "Base64-encoded image data.",
																		Optional:    true,
																	},
																	"media_type": schema.StringAttribute{
																		Description: `MIME type of the image (e.g., "image/png", "image/jpeg", "image/gif", "image/webp").`,
																		Optional:    true,
																	},
																},
															},
															"url": schema.SingleNestedAttribute{
																Optional: true,
																Validators: []validator.Object{
																	objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
																},
																Attributes: map[string]schema.Attribute{
																	"url": schema.StringAttribute{
																		Description: "URL of the image to fetch.",
																		Optional:    true,
																	},
																},
															},
															"file": schema.SingleNestedAttribute{
																Optional: true,
																Validators: []validator.Object{
																	objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
																},
																Attributes: map[string]schema.Attribute{
																	"file_id": schema.StringAttribute{
																		Description: "ID of a previously uploaded file.",
																		Optional:    true,
																	},
																},
															},
														},
													},
												},
											},
											"document": schema.SingleNestedAttribute{
												Optional: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("source")),
												},
												Attributes: map[string]schema.Attribute{
													"source": schema.SingleNestedAttribute{
														Description: "The source of the document data.",
														Optional:    true,
														Attributes: map[string]schema.Attribute{
															"base64": schema.SingleNestedAttribute{
																Optional: true,
																Validators: []validator.Object{
																	objectvalidator.AlsoRequires(path.MatchRelative().AtName("data"), path.MatchRelative().AtName("media_type")),
																	objectvalidator.ExactlyOneOf(
																		path.MatchRelative().AtParent().AtName("text"),
																		path.MatchRelative().AtParent().AtName("url"),
																		path.MatchRelative().AtParent().AtName("file"),
																	),
																},
																Attributes: map[string]schema.Attribute{
																	"data": schema.StringAttribute{
																		Description: "Base64-encoded document data.",
																		Optional:    true,
																	},
																	"media_type": schema.StringAttribute{
																		Description: `MIME type of the document (e.g., "application/pdf").`,
																		Optional:    true,
																	},
																},
															},
															"text": schema.SingleNestedAttribute{
																Optional: true,
																Validators: []validator.Object{
																	objectvalidator.AlsoRequires(path.MatchRelative().AtName("data")),
																},
																Attributes: map[string]schema.Attribute{
																	"data": schema.StringAttribute{
																		Description: "The plain text content.",
																		Optional:    true,
																	},
																},
															},
															"url": schema.SingleNestedAttribute{
																Optional: true,
																Validators: []validator.Object{
																	objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
																},
																Attributes: map[string]schema.Attribute{
																	"url": schema.StringAttribute{
																		Description: "URL of the document to fetch.",
																		Optional:    true,
																	},
																},
															},
															"file": schema.SingleNestedAttribute{
																Optional: true,
																Validators: []validator.Object{
																	objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
																},
																Attributes: map[string]schema.Attribute{
																	"file_id": schema.StringAttribute{
																		Description: "ID of a previously uploaded file.",
																		Optional:    true,
																	},
																},
															},
														},
													},
													"context": schema.StringAttribute{
														Description: "Additional context about the document for the model.",
														Optional:    true,
													},
													"title": schema.StringAttribute{
														Description: "The title of the document.",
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
						"user_define_outcome": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("description"), path.MatchRelative().AtName("rubric")),
							},
							Attributes: map[string]schema.Attribute{
								"description": schema.StringAttribute{
									Description: "What the agent should produce. This is the task specification.",
									Optional:    true,
								},
								"rubric": schema.SingleNestedAttribute{
									Description: "How to grade the outcome. Text or file reference.",
									Optional:    true,
									Attributes: map[string]schema.Attribute{
										"file": schema.SingleNestedAttribute{
											Optional: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
												objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("text")),
											},
											Attributes: map[string]schema.Attribute{
												"file_id": schema.StringAttribute{
													Description: "ID of the rubric file.",
													Optional:    true,
												},
											},
										},
										"text": schema.SingleNestedAttribute{
											Optional: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("content")),
											},
											Attributes: map[string]schema.Attribute{
												"content": schema.StringAttribute{
													Description: "Rubric content. Plain text or markdown — the grader treats it as freeform text. Maximum 262144 characters.",
													Optional:    true,
												},
											},
										},
									},
								},
								"max_iterations": schema.Int64Attribute{
									Description: "Eval→revision cycles before giving up. Default 3, max 20.",
									Optional:    true,
								},
							},
						},
						"system_message": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("content")),
							},
							Attributes: map[string]schema.Attribute{
								"content": schema.ListNestedAttribute{
									Description: "System content blocks to append. Text-only.",
									Optional:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaDeploymentInitialEventsSystemMessageContentModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"text": schema.SingleNestedAttribute{
												Required: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("text")),
												},
												Attributes: map[string]schema.Attribute{
													"text": schema.StringAttribute{
														Description: "The text content.",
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
					},
					Validators: []validator.Object{},
				},
			},
			"description": schema.StringAttribute{
				Description: "Description of what the deployment does.",
				Optional:    true,
			},
			"metadata": schema.MapAttribute{
				Description: "Arbitrary key-value metadata. Maximum 16 pairs, keys up to 64 chars, values up to 512 chars.",
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"vault_ids": schema.ListAttribute{
				Description: "Vault IDs for stored credentials the agent can use during sessions created from this deployment. Maximum 50.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"budget": schema.SingleNestedAttribute{
				Description: "Enforced spend ceiling stamped onto each session created from this deployment, copied at session-creation time. Omit to leave sessions uncapped. The deployment agent's model must have a public list price, or the request is rejected; a multiagent roster is re-validated in full when each fire copies the cap, which fails closed the same way.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"limit": schema.SingleNestedAttribute{
						Required: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("max_list_cost")),
						},
						Attributes: map[string]schema.Attribute{
							"max_list_cost": schema.SingleNestedAttribute{
								Description: "Maximum list cost the session may accrue. List price is used regardless of any negotiated discount, so the cap fires at or before the actual charge.",
								Optional:    true,
								Attributes: map[string]schema.Attribute{
									"amount": schema.StringAttribute{
										Description: `Amount in minor units of the currency, as an integer decimal string with no leading zeros: "2500" is $25.00 and "50" is fifty cents. A string rather than a number so no float rounding is ever applied.`,
										Required:    true,
									},
									"currency": schema.StringAttribute{
										Description: "Uppercase ISO-4217 currency code. `USD` is the only currency currently supported; the accepted set is closed and grows only when a new currency is priced.\nAvailable values: \"USD\".",
										Required:    true,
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
			"resources": schema.ListNestedAttribute{
				Description: "Resources (e.g. repositories, files) to mount into each session's container. Maximum 500.",
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaDeploymentResourcesModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"github_repository": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("url")),
								objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("file"), path.MatchRelative().AtParent().AtName("memory_store")),
							},
							Attributes: map[string]schema.Attribute{
								"url": schema.StringAttribute{
									Description: "Github URL of the repository",
									Optional:    true,
								},
								"authorization_token_wo": schema.StringAttribute{
									Description: "GitHub authorization token used to clone the repository. Required for private repositories; optional for public ones.",
									Optional:    true,
									Sensitive:   true,
									WriteOnly:   true,
								},
								"checkout": schema.SingleNestedAttribute{
									Description: "Branch or commit to check out. Defaults to the repository's default branch.",
									Optional:    true,
									Attributes: map[string]schema.Attribute{
										"branch": schema.SingleNestedAttribute{
											Optional: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("name")),
												objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("commit")),
											},
											Attributes: map[string]schema.Attribute{
												"name": schema.StringAttribute{
													Description: "Branch name to check out.",
													Optional:    true,
												},
											},
										},
										"commit": schema.SingleNestedAttribute{
											Optional: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("sha")),
											},
											Attributes: map[string]schema.Attribute{
												"sha": schema.StringAttribute{
													Description: "Full commit SHA to check out.",
													Optional:    true,
												},
											},
										},
									},
								},
								"mount_path": schema.StringAttribute{
									Description: "Mount path in the container. Defaults to `/workspace/<repo-name>`.",
									Optional:    true,
								},
								"authorization_token_wo_version": schema.Int64Attribute{
									Description: "Terraform never stores `authorization_token_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `authorization_token_wo` changes: a change sends the configured `authorization_token_wo` to the API in place. It is not sent to the API itself.",
									Optional:    true,
								},
							},
						},
						"file": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("file_id")),
							},
							Attributes: map[string]schema.Attribute{
								"file_id": schema.StringAttribute{
									Description: "ID of a previously uploaded file.",
									Optional:    true,
								},
								"mount_path": schema.StringAttribute{
									Description: "Mount path in the container. Defaults to `/mnt/session/uploads/<file_id>`.",
									Optional:    true,
								},
							},
						},
						"memory_store": schema.SingleNestedAttribute{
							Optional: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("memory_store_id")),
							},
							Attributes: map[string]schema.Attribute{
								"memory_store_id": schema.StringAttribute{
									Description: "The memory store ID (memstore_...). Must belong to the caller's organization and workspace.",
									Optional:    true,
								},
								"access": schema.StringAttribute{
									Description: "Access mode for the mounted store. Defaults to read_write. read_only mounts the store as a read-only filesystem.\nAvailable values: \"read_write\", \"read_only\".",
									Optional:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("read_write", "read_only"),
									},
								},
								"instructions": schema.StringAttribute{
									Description: "Per-attachment guidance for the agent on how to use this store. Rendered into the memory section of the system prompt. Max 4096 chars.",
									Optional:    true,
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"schedule": schema.SingleNestedAttribute{
				Description: "Optional recurring cron schedule. When present, the deployment fires automatically. Both expression and timezone are required when schedule is set.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"cron": schema.SingleNestedAttribute{
						Required: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("expression"), path.MatchRelative().AtName("timezone")),
						},
						Attributes: map[string]schema.Attribute{
							"expression": schema.StringAttribute{
								Description: `5-field POSIX cron expression: minute hour day-of-month month day-of-week (e.g., "0 9 * * 1-5" for weekdays at 9am). Day-of-week is 0-7 where 0 and 7 both mean Sunday. Extended cron syntax - seconds or year fields, and the special characters L, W, #, and ? - is not supported, nor are predefined shortcuts (@daily).`,
								Optional:    true,
							},
							"timezone": schema.StringAttribute{
								Description: `Required. IANA timezone identifier (e.g., "America/Los_Angeles", "UTC"). Validated against the IANA timezone database.`,
								Optional:    true,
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
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description:   "Time the deployment was archived. Null if not archived.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "Time the deployment was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"status": schema.StringAttribute{
				Description: "Computed status of the deployment: `active` or `paused`. Archived deployments report `active` with `archived_at` set.\nAvailable values: \"active\", \"paused\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("active", "paused"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "Time the deployment was last updated.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"paused_reason": schema.SingleNestedAttribute{
				Description: "Why the deployment is `paused`. Non-null exactly when `status` is `paused`; null otherwise.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaDeploymentPausedReasonModel](ctx),
				Attributes: map[string]schema.Attribute{
					"manual": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("error")),
						},
						CustomType: customfield.NewNestedObjectType[BetaDeploymentPausedReasonModelManual](ctx),
						Attributes: map[string]schema.Attribute{},
					},
					"error": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("error")),
						},
						CustomType: customfield.NewNestedObjectType[BetaDeploymentPausedReasonModelError](ctx),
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
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaDeploymentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaDeploymentResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
