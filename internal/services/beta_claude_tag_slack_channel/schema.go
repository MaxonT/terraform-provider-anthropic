// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_channel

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

var _ resource.ResourceWithConfigValidators = (*BetaClaudeTagSlackChannelResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Slack channel set up for Claude Tag, with the settings it stores or, with `include_inherited`, the settings that apply in it.\n\nIf the channel is already set up, this resource takes it over. The first apply clears the stored `enabled`, `instructions`, `model`, `environment_id` and `guest_policy` that `settings` leaves out, and the plan does not list them. A cleared setting is inherited, and its old value cannot be restored. Clearing `enabled` can turn Claude on in a channel where it was off, or off in a channel where it was on, so set `enabled` to the value you want. Clearing a `guest_policy` of `restrict` can let Claude answer in the channel while a Slack guest is in it. `reply_mode` keeps its current value when `settings` leaves it out. To see what is stored first, import the channel and run a plan. To keep a setting, add it to `settings`. The API can refuse to clear `guest_policy`, and refuses to clear an `environment_id` that names a restricted runner pool. The apply then fails and changes nothing, so add the stored value to `settings`. Destroying the resource removes the channel from Claude Tag, with the sessions and memory it had before. Before you destroy or replace it, apply `deletion_protection = false`, and `enabled = false` too if Claude is on in the channel.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The channel's identifier. Starts with `slch_`. It does not change for as long as the channel is set up, with one exception: a channel that is not configured can get a new one. A channel that is removed and set up again also has a new one. The old one keeps returning 404; look the channel up by its Slack identifiers for the new one.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"slack": schema.SingleNestedAttribute{
				Description: "Slack's own identifiers for the channel to set up. The organization must own the workspace.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"channel_id": schema.StringAttribute{
						Description: "Slack's identifier for the channel, starting with `C` or `G`, such as `C0456EFGH`.",
						Required:    true,
					},
					"workspace_id": schema.StringAttribute{
						Description: "Slack's identifier for the workspace the channel is in, starting with `T`, such as `T0123ABCD`.",
						Required:    true,
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplace()},
			},
			"settings": schema.SingleNestedAttribute{
				Description: "The channel's own settings. If you leave out `enabled`, `instructions`, `model`, `environment_id` or `guest_policy`, Terraform clears it, so it is inherited. The first apply does this too, and a cleared setting cannot be restored. To see what is stored first, import the channel and run a plan. `reply_mode` keeps its current value when you leave it out.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Description: "Whether Claude is on. `true` on a channel turns Claude on in it even when its workspace stores `false`. Null clears it.\n\nIn Terraform, if you leave `enabled` out of the configuration or remove it, Terraform clears the stored value, so it is inherited. Claude is on when nothing sets `enabled`, so clearing a stored `false` can turn Claude on. To keep Claude off, set `enabled = false`.",
						Optional:    true,
					},
					"environment_id": schema.StringAttribute{
						Description: "The environment Claude's sessions run in: the identifier of an active environment of the organization, starting with `env_`, or of a self-hosted runner pool of the organization that every member may use, starting with `ccpool_`. Null clears it.",
						Optional:    true,
					},
					"guest_policy": schema.StringAttribute{
						Description: "What Claude does in a channel while a Slack guest is in it. Null clears it.\nAvailable values: \"allow\", \"restrict\", \"channel_only\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"allow",
								"restrict",
								"channel_only",
							),
						},
					},
					"instructions": schema.StringAttribute{
						Description:   "Instructions for Claude, up to 8,192 characters after leading and trailing white space is trimmed. Null or blank text clears them.",
						Optional:      true,
						CustomType:    customfield.TrimmedStringType{},
						PlanModifiers: []planmodifier.String{customfield.KeepNormalizedString[customfield.TrimNormalizer]()},
					},
					"model": schema.StringAttribute{
						Description: "The model Claude uses: the identifier of a model, or the name of a model line, that the organization is entitled to for Claude Tag. Null clears it.",
						Optional:    true,
					},
					"reply_mode": schema.StringAttribute{
						Description: "How Claude takes part in the channel: `automatic`, `mention_only`, `always_awake` or `thread`. Only a channel takes one: an update of a workspace that sends a value is refused, and one that sends null changes nothing. Null never clears it: sent to a channel that stores none it changes nothing, and sent to a channel that stores one it is refused, because a stored reply mode can be changed but never cleared; a caller that wants Claude's default behavior sends `automatic`.\nAvailable values: \"automatic\", \"mention_only\", \"always_awake\", \"thread\".",
						Computed:    true,
						Optional:    true,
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
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `experimental-claude-tag-2026-10-21` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"deletion_protection": protection.Attribute(),
			"created_at": schema.StringAttribute{
				Description:   "Time the channel was set up, by whichever route. It does not change for as long as `id` does not.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "Time Claude Tag's record of the channel last changed. It moves on every change to a setting, and can also move when something no response holds changes, so a later value says to read the channel again, not that a setting changed. Attaching or detaching a Bundle does not by itself move it.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"sources": schema.SingleNestedAttribute{
				Description: "For each setting, the settings level its value in `settings` comes from.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModel](ctx),
				Attributes: map[string]schema.Attribute{
					"enabled": schema.SingleNestedAttribute{
						Description: "The settings level `enabled` comes from.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnabledSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesEnvironmentIDSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicyModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesGuestPolicySlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectListType[BetaClaudeTagSlackChannelSourcesInstructionsModel](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsModelSlackChannel](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsModelSlackWorkspace](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsModelSlackParentChannel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel_id": schema.StringAttribute{
											Description: "The parent channel's identifier, starting with `slch_`.",
											Computed:    true,
										},
									},
								},
								"slack_default": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsModelSlackDefault](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"default": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsModelDefault](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"slack_grid_channel": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
									},
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsModelSlackGridChannel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack": schema.SingleNestedAttribute{
											Description: "Slack's own identifiers for the channel under that other workspace.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesInstructionsSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesModelSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackChannelSourcesReplyModeSlackGridChannelSlackModel](ctx),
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
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaClaudeTagSlackChannelResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaClaudeTagSlackChannelResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
