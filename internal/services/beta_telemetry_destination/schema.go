// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaTelemetryDestinationResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An OpenTelemetry destination: an OTLP/HTTP endpoint, the request headers sent with every delivery to it, what the exported spans contain, and which workspaces it covers. A destination belongs to an organization. A workspace's spans go to every enabled destination that covers it.\n\nWrite-only arguments are never stored in Terraform state or shown in plan output, and setting one needs Terraform 1.11 or later. Terraform cannot see when a write-only value changes, so to send a new value, also change the argument's `_wo_version` companion.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The unique ID of the destination (`tdst_...`).",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"endpoint_url": schema.StringAttribute{
				Description: "The base URL of your collector's OTLP/HTTP endpoint, for example `https://gateway.example.com`.\n\nThe URL must use `https` and a hostname, not an IP address. The port, if given, must be 443. The URL must not contain a query string, a fragment, or a username and password. At most 2,048 characters.\n\nA path prefix, such as `/otlp`, is allowed. Don't include the per-signal path (`/v1/traces`), because the API appends it on delivery. If your collector takes traces on another path, also set `traces.endpoint_url`.",
				Required:    true,
			},
			"workspaces": schema.SingleNestedAttribute{
				Description: "Which of the organization's workspaces the destination covers.\n\nA workspace added to or removed from the list outside Terraform shows in the plan, and the apply undoes that change, which can start or stop that workspace's export. If the list is managed outside Terraform, set `lifecycle { ignore_changes = [workspaces] }`. A configuration can list at most 100 workspaces; to cover more, use `all`, or `exclude` with the workspaces to leave out.\n\nOn Claude Platform on AWS, Terraform needs the `ListAccountTelemetryDestinationWorkspaces` action to read the list; without it, Terraform warns and does not see changes to the list. Terraform sees only the workspaces of your account and Region. An apply that changes `workspaces` can remove the others from the list, and the plan does not show that.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"all": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("include"), path.MatchRelative().AtParent().AtName("exclude")),
						},
						Attributes: map[string]schema.Attribute{},
					},
					"include": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"workspace_ids": schema.SetAttribute{
								Description: "The IDs of the workspaces on the destination's list (`wrkspc_...`), at most 100. Without IDs, `include` covers no workspace and `exclude` covers all of them. The order of the IDs does not count. An archived workspace can't be added. One already on the list can stay, but a replacement fails until you remove it from the configuration.",
								Optional:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"exclude": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"workspace_ids": schema.SetAttribute{
								Description: "The IDs of the workspaces on the destination's list (`wrkspc_...`), at most 100. Without IDs, `include` covers no workspace and `exclude` covers all of them. The order of the IDs does not count. An archived workspace can't be added. One already on the list can stay, but a replacement fails until you remove it from the configuration.",
								Optional:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
				},
			},
			"display_name": schema.StringAttribute{
				Description: "Human-readable name for the destination. Optional. 1 to 255 characters.",
				Optional:    true,
			},
			"headers_wo": schema.MapAttribute{
				Description: "Request headers that the API sends with every delivery, typically your collector's authentication header (for example `authorization`).\n\nThe API never returns the values. Reads show only `header_names`.\n\nAt most 20 headers. Names are at most 128 characters. Two names can't differ only in case. Values are printable ASCII, at most 4,096 characters, and can't begin or end with a space. Names and values together are at most 16,384 bytes.\n\nReserved names are rejected, for example `host`, `cookie`, `user-agent`, and names that start with `content-`, `proxy-`, `x-forwarded-`, or `anthropic-`. For this check, `_` in a name counts as `-`.\n\nTerraform doesn't store the header values. To add, change or remove a header, change the configuration and also change `headers_wo_version`: the provider then sends every configured header and removes the others.\n\nIf you change the scheme, host, or port of `endpoint_url`, change `headers_wo_version` in the same apply, or replace the resource (`terraform apply -replace`). If you do not, the API removes all headers from the destination, `header_names` reads back empty, and the provider does not send the headers again until you change `headers_wo_version`.",
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"traces": schema.SingleNestedAttribute{
				Description: "The settings for the traces that the destination receives. If you leave it out, every setting takes its default.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[BetaTelemetryDestinationTracesModel](ctx),
				Attributes: map[string]schema.Attribute{
					"content_mode": schema.StringAttribute{
						Description: "What the exported spans contain. Defaults to `metadata_only` on create.\n\nOn update, `null` sets `metadata_only`.\n\nIn Terraform, if you remove `content_mode` from the configuration, the destination keeps its current value, so a destination set to `content` keeps exporting content. To go back, set `content_mode = \"metadata_only\"` explicitly.\nAvailable values: \"metadata_only\", \"content\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("metadata_only", "content"),
						},
					},
					"enabled": schema.BoolAttribute{
						Description: "Whether the destination receives traces. Defaults to true on create. It cannot be null.\n\nIn Terraform, if you remove `enabled` from the configuration, the destination keeps its current value. To turn traces back on, set `enabled = true` explicitly.",
						Computed:    true,
						Optional:    true,
					},
					"endpoint_url": schema.StringAttribute{
						Description: "The full URL of your collector's traces endpoint, for a collector that takes traces on a path other than `/v1/traces`. The API posts traces to it exactly as given and appends nothing.\n\nThe same rules as for `endpoint_url` apply, except that any path is allowed. It must have the same scheme, host, and port as `endpoint_url`. At most 2,048 characters.\n\nOn create, `null` is the same as leaving it out. On update, `null` removes it. The API then posts traces to `endpoint_url` with `/v1/traces` appended. A change of this URL alone keeps the registered headers.",
						Optional:    true,
					},
					"max_content_bytes": schema.Int64Attribute{
						Description: "The most bytes of content that one exported span can contain, from 1 up to the API's maximum. `null` sets no bound, so only the API's maximum applies.\n\nOn create, leaving it out is the same as `null`. The error for a value above the maximum states the maximum.",
						Optional:    true,
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `telemetry-destinations-2026-08-11` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description:   "Time the destination was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "Time of the last change to the destination's configuration or state. Changes to `delivery_health` don't change it.\n\nAn update that sets a header value always changes it, even when the value is the same as before. Adding or removing a single workspace on the destination's list doesn't change it. An update that changes the list does.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"header_names": schema.ListAttribute{
				Description:   "Names of the registered request headers. Header values are write-only and are never returned.",
				Computed:      true,
				CustomType:    customfield.NewListType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"delivery_health": schema.SingleNestedAttribute{
				Description: "The most recent delivery results for this destination.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaTelemetryDestinationDeliveryHealthModel](ctx),
				Attributes: map[string]schema.Attribute{
					"last_error": schema.StringAttribute{
						Description: "A message that describes the most recent failed delivery to the destination, or `null` if no delivery has failed yet.\n\nExamples are `temporary DNS failure`, `TLS failure`, `timeout`, `connection failure`, `invalid address`, `HTTP error (status 503)`, and `redirect (status 301)`. The message is `invalid address` both for a hostname that doesn't exist and for an address that isn't publicly routable. It never contains the endpoint's response body, a header value, a network address, or TLS details.\n\n`last_error` and `last_error_at` always change together. A later successful delivery doesn't clear them. If `last_success_at` is later than `last_error_at`, a delivery has succeeded since this failure.\n\nSee the [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry#delivery-errors) to learn the likely cause of each error.",
						Computed:    true,
					},
					"last_error_at": schema.StringAttribute{
						Description: "Time of the failure that `last_error` describes. Changes together with `last_error`. Null until a delivery first fails.",
						Computed:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"last_success_at": schema.StringAttribute{
						Description: "Time of the most recent successful delivery to the destination, or `null` if no delivery has succeeded yet.",
						Computed:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"state": schema.SingleNestedAttribute{
				Description: "Whether the destination receives deliveries.\n\nTerraform does not change `state`. To enable a destination again after the API disables it, use the Console or the API. `terraform apply -replace` also gives an enabled destination, but it deletes the old one first, so export stops if the API refuses the new one.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaTelemetryDestinationStateModel](ctx),
				Attributes: map[string]schema.Attribute{
					"enabled": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
						},
						CustomType: customfield.NewNestedObjectType[BetaTelemetryDestinationStateModelEnabled](ctx),
						Attributes: map[string]schema.Attribute{},
					},
					"disabled": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("reason")),
						},
						CustomType: customfield.NewNestedObjectType[BetaTelemetryDestinationStateModelDisabled](ctx),
						Attributes: map[string]schema.Attribute{
							"reason": schema.StringAttribute{
								Description: "Whether a caller or the API disabled the destination and, when the API did, why. Read-only.\nAvailable values: \"caller\", \"sustained_failure\", \"invalid_address\", \"redirect\".",
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive(
										"caller",
										"sustained_failure",
										"invalid_address",
										"redirect",
									),
								},
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"headers_wo_version": schema.Int64Attribute{
				Description: "Terraform never stores `headers_wo`, so it cannot tell when the value changes. Set this to any number and change it whenever `headers_wo` changes: a change sends the configured `headers_wo` to the API in place. It is not sent to the API itself.",
				Optional:    true,
			},
		},
	}
}

func (r *BetaTelemetryDestinationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaTelemetryDestinationResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
