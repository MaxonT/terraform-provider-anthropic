// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_channel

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

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeTagSlackChannelsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"slack_workspace_id": schema.StringAttribute{
				Description: "The Slack workspace whose channels to list: Slack's identifier for it, as in the channel object's `slack.workspace_id`, not the workspace object's `id`.",
				Required:    true,
			},
			"include_inherited": schema.BoolAttribute{
				Description: "When `true`, `settings` holds what applies in each channel once the settings levels above it are taken into account, and every member of `sources` names the level a value comes from. When `false` or left out, `settings` holds what each channel itself stores.",
				Optional:    true,
			},
			"slack_channel_id": schema.StringAttribute{
				Description: "Slack's identifier for one channel of that workspace, as in the channel object's `slack.channel_id`. It is not the channel object's `id`. With it `data` holds that channel alone, or nothing when the channel is not set up.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaClaudeTagSlackChannelsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The channel's identifier. Starts with `slch_`. It does not change for as long as the channel is set up, with one exception: a channel that is not configured can get a new one. A channel that is removed and set up again also has a new one. The old one keeps returning 404; look the channel up by its Slack identifiers for the new one.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "Time the channel was set up, by whichever route. It does not change for as long as `id` does not.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"settings": schema.SingleNestedAttribute{
							Description: "What the channel itself stores or, with `include_inherited`, what applies in it. `sources` says which.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSettingsDataSourceModel](ctx),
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
							Description: "Slack's own identifiers for the channel.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSlackDataSourceModel](ctx),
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
						"sources": schema.SingleNestedAttribute{
							Description: "For each setting, the settings level its value in `settings` comes from.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"enabled": schema.SingleNestedAttribute{
									Description: "The settings level `enabled` comes from.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackChannel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackWorkspace](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnabledSlackGridChannelSlackDataSourceModel](ctx),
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
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackChannel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackWorkspace](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesEnvironmentIDSlackGridChannelSlackDataSourceModel](ctx),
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
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackChannel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackWorkspace](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicyDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesGuestPolicySlackGridChannelSlackDataSourceModel](ctx),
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
									CustomType:  customfield.NewNestedObjectListType[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModel](ctx),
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
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackChannel](ctx),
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
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackWorkspace](ctx),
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
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackParentChannel](ctx),
												Attributes: map[string]schema.Attribute{
													"slack_channel_id": schema.StringAttribute{
														Description: "The parent channel's identifier, starting with `slch_`.",
														Computed:    true,
													},
												},
											},
											"slack_default": schema.SingleNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackDefault](ctx),
												Attributes: map[string]schema.Attribute{},
											},
											"default": schema.SingleNestedAttribute{
												Computed:   true,
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelDefault](ctx),
												Attributes: map[string]schema.Attribute{},
											},
											"slack_grid_channel": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
												},
												CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesInstructionsDataSourceModelSlackGridChannel](ctx),
												Attributes: map[string]schema.Attribute{
													"slack": schema.SingleNestedAttribute{
														Description: "Slack's own identifiers for the channel under that other workspace.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesInstructionsSlackGridChannelSlackDataSourceModel](ctx),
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
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelDataSourceModel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackChannel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackWorkspace](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesModelSlackGridChannelSlackDataSourceModel](ctx),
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
									CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackChannel](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackWorkspace](ctx),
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
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackParentChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack_channel_id": schema.StringAttribute{
													Description: "The parent channel's identifier, starting with `slch_`.",
													Computed:    true,
												},
											},
										},
										"slack_default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"default": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelDefault](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"slack_grid_channel": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
											},
											CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeDataSourceModelSlackGridChannel](ctx),
											Attributes: map[string]schema.Attribute{
												"slack": schema.SingleNestedAttribute{
													Description: "Slack's own identifiers for the channel under that other workspace.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelsSourcesReplyModeSlackGridChannelSlackDataSourceModel](ctx),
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
							Description: "Time Claude Tag's record of the channel last changed. It moves on every change to a setting, and can also move when something no response holds changes, so a later value says to read the channel again, not that a setting changed. Attaching or detaching a Bundle does not by itself move it.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *BetaClaudeTagSlackChannelsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaClaudeTagSlackChannelsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
