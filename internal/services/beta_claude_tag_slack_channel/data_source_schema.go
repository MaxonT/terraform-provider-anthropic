// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_channel

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeTagSlackChannelDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Slack channel set up for Claude Tag, with the settings it stores or, with `include_inherited`, the settings that apply in it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The channel's identifier, starting with `slch_`.",
				Computed:    true,
				Optional:    true,
			},
			"include_inherited": schema.BoolAttribute{
				Description: "When `true`, `settings` holds what applies in the channel once the settings levels above it are taken into account, and every member of `sources` names the level a value comes from. When `false` or left out, `settings` holds what the channel itself stores.",
				Optional:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `experimental-claude-tag-2026-10-21` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description: "Time the channel was set up, by whichever route. It does not change for as long as `id` does not.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"updated_at": schema.StringAttribute{
				Description: "Time Claude Tag's record of the channel last changed. It moves on every change to a setting, and can also move when something no response holds changes, so a later value says to read the channel again, not that a setting changed. Attaching or detaching a Bundle does not by itself move it.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"settings": schema.SingleNestedAttribute{
				Description: "What the channel itself stores or, with `include_inherited`, what applies in it. `sources` says which.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSettingsDataSourceModel](ctx),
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
				CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSlackDataSourceModel](ctx),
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
				CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"enabled": schema.SingleNestedAttribute{
						Description: "The settings level `enabled` comes from.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledDataSourceModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledSlackGridChannelSlackDataSourceModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDDataSourceModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDSlackGridChannelSlackDataSourceModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyDataSourceModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicySlackGridChannelSlackDataSourceModel](ctx),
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
						CustomType:  customfield.NewNestedObjectListType[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModel](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackChannel](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackWorkspace](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackParentChannel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel_id": schema.StringAttribute{
											Description: "The parent channel's identifier, starting with `slch_`.",
											Computed:    true,
										},
									},
								},
								"slack_default": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackDefault](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"default": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelDefault](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"slack_grid_channel": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
									},
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsDataSourceModelSlackGridChannel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack": schema.SingleNestedAttribute{
											Description: "Slack's own identifiers for the channel under that other workspace.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsSlackGridChannelSlackDataSourceModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelDataSourceModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelDataSourceModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelDataSourceModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelSlackGridChannelSlackDataSourceModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeDataSourceModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeSlackGridChannelSlackDataSourceModel](ctx),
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
			"find_one_by": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"slack_workspace_id": schema.StringAttribute{
						Description: "The Slack workspace whose channels to list: Slack's identifier for it, as in the channel object's `slack.workspace_id`, not the workspace object's `id`.",
						Required:    true,
					},
					"slack_channel_id": schema.StringAttribute{
						Description: "Slack's identifier for one channel of that workspace, as in the channel object's `slack.channel_id`. It is not the channel object's `id`. With it `data` holds that channel alone, or nothing when the channel is not set up.",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (d *BetaClaudeTagSlackChannelDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaClaudeTagSlackChannelDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("find_one_by")),
	}
}
