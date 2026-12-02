// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_workspace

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

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeTagSlackWorkspacesDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"include_inherited": schema.BoolAttribute{
				Description: "When `true`, `settings` holds what applies in each workspace once the organization's Slack defaults are taken into account, and every member of `sources` names the level a value comes from. When `false` or left out, `settings` holds what each workspace itself stores.",
				Optional:    true,
			},
			"slack_workspace_id": schema.StringAttribute{
				Description: "Slack's identifier for one workspace, as in the workspace object's `slack.workspace_id`, not its `id`. With it `data` holds that workspace alone, or nothing when it is not set up.",
				Optional:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `experimental-claude-tag-2026-10-21` (always sent) and the provider's `betas`.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaClaudeTagSlackWorkspacesItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The workspace's identifier. Starts with `slws_`. It does not change for as long as the workspace is set up. A workspace that is removed and set up again has a new one, and the old one keeps returning 404; look the workspace up by its Slack identifier for the new one.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "Time the workspace was set up, by whichever route. It does not change for as long as `id` does not.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"settings": schema.SingleNestedAttribute{
							Description: "What the workspace itself stores or, with `include_inherited`, what applies in it. `sources` says which.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSettingsDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"enabled": schema.BoolAttribute{
									Description: "Whether Claude is on. The nearest settings level that sets it decides.",
									Computed:    true,
								},
								"environment_id": schema.StringAttribute{
									Description: "The environment Claude's sessions run in, starting with `env_`, or the identifier of a self-hosted runner pool, starting with `ccpool_`. The nearest settings level that sets it decides.",
									Computed:    true,
								},
								"guest_policy": schema.StringAttribute{
									Description: "What Claude does in a channel while a Slack guest is in it. The nearest settings level that sets it decides.\nAvailable values: \"allow\", \"restrict\", \"channel_only\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"allow",
											"restrict",
											"channel_only",
										),
									},
								},
								"instructions": schema.StringAttribute{
									Description: "Instructions for Claude. Instructions add up: the text of every settings level that sets it is joined, broadest first.",
									Computed:    true,
									CustomType:  customfield.TrimmedStringType{},
								},
								"model": schema.StringAttribute{
									Description: "The model Claude uses: a model identifier or the name of a model line. The nearest settings level that sets it decides. When none does, Claude uses the product's default model.",
									Computed:    true,
								},
								"reply_mode": schema.StringAttribute{
									Description: "How Claude takes part in the channel. Only a channel stores one, and no settings level passes one on, so it is always null on a workspace. Null on a channel means the channel stores none yet: Claude then follows the reply mode chosen in Slack, if one was, else `automatic`. A stored reply mode can be changed but never cleared.\nAvailable values: \"automatic\", \"mention_only\", \"always_awake\", \"thread\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"automatic",
											"mention_only",
											"always_awake",
											"thread",
										),
									},
								},
							},
						},
						"slack": schema.SingleNestedAttribute{
							Description: "Slack's own identifier for the workspace.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSlackDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"workspace_id": schema.StringAttribute{
									Description: "Slack's identifier for the workspace, starting with `T`, such as `T0123ABCD`.",
									Computed:    true,
								},
							},
						},
						"sources": schema.SingleNestedAttribute{
							Description: "For each setting, the settings level its value in `settings` comes from.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"enabled": schema.SingleNestedAttribute{
									Description: "The settings level `enabled` comes from.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
												objectvalidator.ExactlyOneOf(
													path.MatchRelative().AtParent().AtName("slack_workspace"),
													path.MatchRelative().AtParent().AtName("slack_parent_channel"),
													path.MatchRelative().AtParent().AtName("slack_default"),
													path.MatchRelative().AtParent().AtName("default"),
													path.MatchRelative().AtParent().AtName("slack_grid_channel"),
												),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledDataSourceModelSlackChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_workspace": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_workspace_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledDataSourceModelSlackWorkspace](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_workspace_id": schema.StringAttribute{
													Description: "The workspace's identifier, starting with `slws_`.",
													Computed:    true,
												},
											},
										},
										"slack_parent_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnabledSlackGridChannelSlackDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"channel_id": schema.StringAttribute{
															Description: "Slack's identifier for the channel, starting with `C` or `G`, such as `C0456EFGH`.",
															Computed:    true,
														},
														"workspace_id": schema.StringAttribute{
															Description: "Slack's identifier for the workspace the channel is in, starting with `T`, such as `T0123ABCD`.",
															Computed:    true,
														},
													},
												},
											},
										},
									},
								},
								"environment_id": schema.SingleNestedAttribute{
									Description: "The settings level `environment_id` comes from.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
												objectvalidator.ExactlyOneOf(
													path.MatchRelative().AtParent().AtName("slack_workspace"),
													path.MatchRelative().AtParent().AtName("slack_parent_channel"),
													path.MatchRelative().AtParent().AtName("slack_default"),
													path.MatchRelative().AtParent().AtName("default"),
													path.MatchRelative().AtParent().AtName("slack_grid_channel"),
												),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDDataSourceModelSlackChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_workspace": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_workspace_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDDataSourceModelSlackWorkspace](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_workspace_id": schema.StringAttribute{
													Description: "The workspace's identifier, starting with `slws_`.",
													Computed:    true,
												},
											},
										},
										"slack_parent_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesEnvironmentIDSlackGridChannelSlackDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"channel_id": schema.StringAttribute{
															Description: "Slack's identifier for the channel, starting with `C` or `G`, such as `C0456EFGH`.",
															Computed:    true,
														},
														"workspace_id": schema.StringAttribute{
															Description: "Slack's identifier for the workspace the channel is in, starting with `T`, such as `T0123ABCD`.",
															Computed:    true,
														},
													},
												},
											},
										},
									},
								},
								"guest_policy": schema.SingleNestedAttribute{
									Description: "The settings level `guest_policy` comes from.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicyDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
												objectvalidator.ExactlyOneOf(
													path.MatchRelative().AtParent().AtName("slack_workspace"),
													path.MatchRelative().AtParent().AtName("slack_parent_channel"),
													path.MatchRelative().AtParent().AtName("slack_default"),
													path.MatchRelative().AtParent().AtName("default"),
													path.MatchRelative().AtParent().AtName("slack_grid_channel"),
												),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicyDataSourceModelSlackChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_workspace": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_workspace_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicyDataSourceModelSlackWorkspace](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_workspace_id": schema.StringAttribute{
													Description: "The workspace's identifier, starting with `slws_`.",
													Computed:    true,
												},
											},
										},
										"slack_parent_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicyDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicyDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicyDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicyDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesGuestPolicySlackGridChannelSlackDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"channel_id": schema.StringAttribute{
															Description: "Slack's identifier for the channel, starting with `C` or `G`, such as `C0456EFGH`.",
															Computed:    true,
														},
														"workspace_id": schema.StringAttribute{
															Description: "Slack's identifier for the workspace the channel is in, starting with `T`, such as `T0123ABCD`.",
															Computed:    true,
														},
													},
												},
											},
										},
									},
								},
								"instructions": schema.ListNestedAttribute{
									Description: "Every settings level that contributes text to `instructions`, broadest first, in the order their text is joined. Empty when none does.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaClaudeTagSlackWorkspacesSourcesInstructionsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"slack_channel": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
													objectvalidator.ExactlyOneOf(
														path.MatchRelative().AtParent().AtName("slack_workspace"),
														path.MatchRelative().AtParent().AtName("slack_parent_channel"),
														path.MatchRelative().AtParent().AtName("slack_default"),
														path.MatchRelative().AtParent().AtName("default"),
														path.MatchRelative().AtParent().AtName("slack_grid_channel"),
													),
												},
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesInstructionsDataSourceModelSlackChannel](ctx),
												Attributes: map[string]schema.Attribute{
													"slack_channel_id": schema.StringAttribute{
														Description: "The channel's identifier, starting with `slch_`.",
														Computed:    true,
													},
												},
											},
											"slack_workspace": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_workspace_id")),
												},
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesInstructionsDataSourceModelSlackWorkspace](ctx),
												Attributes: map[string]schema.Attribute{
													"slack_workspace_id": schema.StringAttribute{
														Description: "The workspace's identifier, starting with `slws_`.",
														Computed:    true,
													},
												},
											},
											"slack_parent_channel": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
												},
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesInstructionsDataSourceModelSlackParentChannel](ctx),
												Attributes: map[string]schema.Attribute{
													"slack_channel_id": schema.StringAttribute{
														Description: "The parent channel's identifier, starting with `slch_`.",
														Computed:    true,
													},
												},
											},
											"slack_default": schema.SingleNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesInstructionsDataSourceModelSlackDefault](ctx),
												Attributes: map[string]schema.Attribute{},
											},
											"default": schema.SingleNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesInstructionsDataSourceModelDefault](ctx),
												Attributes: map[string]schema.Attribute{},
											},
											"slack_grid_channel": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
												},
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesInstructionsDataSourceModelSlackGridChannel](ctx),
												Attributes: map[string]schema.Attribute{
													"slack": schema.SingleNestedAttribute{
														Description: "Slack's own identifiers for the channel under that other workspace.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesInstructionsSlackGridChannelSlackDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"channel_id": schema.StringAttribute{
																Description: "Slack's identifier for the channel, starting with `C` or `G`, such as `C0456EFGH`.",
																Computed:    true,
															},
															"workspace_id": schema.StringAttribute{
																Description: "Slack's identifier for the workspace the channel is in, starting with `T`, such as `T0123ABCD`.",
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
								"model": schema.SingleNestedAttribute{
									Description: "The settings level `model` comes from.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
												objectvalidator.ExactlyOneOf(
													path.MatchRelative().AtParent().AtName("slack_workspace"),
													path.MatchRelative().AtParent().AtName("slack_parent_channel"),
													path.MatchRelative().AtParent().AtName("slack_default"),
													path.MatchRelative().AtParent().AtName("default"),
													path.MatchRelative().AtParent().AtName("slack_grid_channel"),
												),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelDataSourceModelSlackChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_workspace": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_workspace_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelDataSourceModelSlackWorkspace](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_workspace_id": schema.StringAttribute{
													Description: "The workspace's identifier, starting with `slws_`.",
													Computed:    true,
												},
											},
										},
										"slack_parent_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesModelSlackGridChannelSlackDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"channel_id": schema.StringAttribute{
															Description: "Slack's identifier for the channel, starting with `C` or `G`, such as `C0456EFGH`.",
															Computed:    true,
														},
														"workspace_id": schema.StringAttribute{
															Description: "Slack's identifier for the workspace the channel is in, starting with `T`, such as `T0123ABCD`.",
															Computed:    true,
														},
													},
												},
											},
										},
									},
								},
								"reply_mode": schema.SingleNestedAttribute{
									Description: "The settings level `reply_mode` comes from: the channel when it stores one. With `include_inherited=true` and no stored mode it is `default`.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
												objectvalidator.ExactlyOneOf(
													path.MatchRelative().AtParent().AtName("slack_workspace"),
													path.MatchRelative().AtParent().AtName("slack_parent_channel"),
													path.MatchRelative().AtParent().AtName("slack_default"),
													path.MatchRelative().AtParent().AtName("default"),
													path.MatchRelative().AtParent().AtName("slack_grid_channel"),
												),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeDataSourceModelSlackChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_workspace": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_workspace_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeDataSourceModelSlackWorkspace](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_workspace_id": schema.StringAttribute{
													Description: "The workspace's identifier, starting with `slws_`.",
													Computed:    true,
												},
											},
										},
										"slack_parent_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack_channel_id")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspacesSourcesReplyModeSlackGridChannelSlackDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"channel_id": schema.StringAttribute{
															Description: "Slack's identifier for the channel, starting with `C` or `G`, such as `C0456EFGH`.",
															Computed:    true,
														},
														"workspace_id": schema.StringAttribute{
															Description: "Slack's identifier for the workspace the channel is in, starting with `T`, such as `T0123ABCD`.",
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
						"updated_at": schema.StringAttribute{
							Description: "Time Claude Tag's record of the workspace last changed. It moves on every change to a setting, and can also move when something no response holds changes, so a later value says to read the workspace again, not that a setting changed. Attaching or detaching a Bundle does not by itself move it.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *BetaClaudeTagSlackWorkspacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaClaudeTagSlackWorkspacesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
