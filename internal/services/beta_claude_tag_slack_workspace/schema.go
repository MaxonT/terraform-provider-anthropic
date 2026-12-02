// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_slack_workspace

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

var _ resource.ResourceWithConfigValidators = (*BetaClaudeTagSlackWorkspaceResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Slack workspace the organization has connected, itself or through its Slack Enterprise Grid, with the settings it stores or, with `include_inherited`, the settings that apply in it.\n\nA Slack workspace can already store settings, for example from claude.ai. The first apply clears the stored `enabled`, `instructions`, `model`, `environment_id` and `guest_policy` that `settings` leaves out, and the plan does not list them. A cleared setting is inherited, and its old value cannot be restored. Clearing `enabled` can turn Claude on in a workspace where it was off, or off in a workspace where it was on, so set `enabled` to the value you want. A workspace connected in claude.ai stores `enabled = false` until Claude Tag is launched there. Clearing it can turn Claude on before that setup has saved a monthly spend limit for Claude Tag, so check the limit in claude.ai, in Settings under Usage. Clearing a `guest_policy` of `restrict` can let Claude answer in the workspace's channels while a Slack guest is in them. To see what is stored first, import the workspace and run a plan. To keep a setting, add it to `settings`. The API can refuse to clear `guest_policy`, and refuses to clear an `environment_id` that names a restricted runner pool. The apply then fails and changes nothing, so add the stored value to `settings`.\n\nDestroying this resource removes it from the Terraform state but does not change it in the API. To clear the workspace's settings, apply `settings = {}` before you remove the resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The workspace's identifier, starting with `slws_`.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"settings": schema.SingleNestedAttribute{
				Description: "The workspace's own settings. If you leave a setting out, Terraform clears it, so it is inherited. The first apply does this too, and a cleared setting cannot be restored. To see what is stored first, import the workspace and run a plan.",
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
			"created_at": schema.StringAttribute{
				Description:   "Time the workspace was set up, by whichever route. It does not change for as long as `id` does not.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "Time Claude Tag's record of the workspace last changed. It moves on every change to a setting, and can also move when something no response holds changes, so a later value says to read the workspace again, not that a setting changed. Attaching or detaching a Bundle does not by itself move it.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"slack": schema.SingleNestedAttribute{
				Description: "Slack's own identifier for the workspace.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSlackModel](ctx),
				Attributes: map[string]schema.Attribute{
					"workspace_id": schema.StringAttribute{
						Description: "Slack's identifier for the workspace, starting with `T`, such as `T0123ABCD`.",
						Computed:    true,
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"sources": schema.SingleNestedAttribute{
				Description: "For each setting, the settings level its value in `settings` comes from.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModel](ctx),
				Attributes: map[string]schema.Attribute{
					"enabled": schema.SingleNestedAttribute{
						Description: "The settings level `enabled` comes from.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnabledSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesEnvironmentIDSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicyModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesGuestPolicySlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectListType[BetaClaudeTagSlackWorkspaceSourcesInstructionsModel](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackChannel](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackWorkspace](ctx),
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
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackParentChannel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack_channel_id": schema.StringAttribute{
											Description: "The parent channel's identifier, starting with `slch_`.",
											Computed:    true,
										},
									},
								},
								"slack_default": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackDefault](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"default": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesInstructionsModelDefault](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"slack_grid_channel": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
									},
									CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesInstructionsModelSlackGridChannel](ctx),
									Attributes: map[string]schema.Attribute{
										"slack": schema.SingleNestedAttribute{
											Description: "Slack's own identifiers for the channel under that other workspace.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesInstructionsSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesModelSlackGridChannelSlackModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeModel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackChannel](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackWorkspace](ctx),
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
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackParentChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack_channel_id": schema.StringAttribute{
										Description: "The parent channel's identifier, starting with `slch_`.",
										Computed:    true,
									},
								},
							},
							"slack_default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"default": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeModelDefault](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"slack_grid_channel": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("slack")),
								},
								CustomType: customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeModelSlackGridChannel](ctx),
								Attributes: map[string]schema.Attribute{
									"slack": schema.SingleNestedAttribute{
										Description: "Slack's own identifiers for the channel under that other workspace.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[BetaClaudeTagSlackWorkspaceSourcesReplyModeSlackGridChannelSlackModel](ctx),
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

func (r *BetaClaudeTagSlackWorkspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaClaudeTagSlackWorkspaceResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
