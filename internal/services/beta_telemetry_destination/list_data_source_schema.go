// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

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

var _ datasource.DataSourceWithConfigValidators = (*BetaTelemetryDestinationsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"workspace_ids": schema.ListAttribute{
				Description: "Return only the destinations that cover at least one of these workspaces (`wrkspc_...`).\n\nSend at most 100 IDs, as `workspace_ids[]`. A destination covers a workspace when its `workspaces.type` is `all`, when its `include` list has the workspace, or when its `exclude` list doesn't have it. Destinations in either state can match. An ID that isn't the ID of one of the organization's workspaces doesn't match any destination, not even one whose type is `all`.\nAn empty list matches nothing.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `telemetry-destinations-2026-08-11` (always sent) and the provider's `betas`.",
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
				CustomType:  customfield.NewNestedObjectListType[BetaTelemetryDestinationsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "The unique ID of the destination (`tdst_...`).",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "Time the destination was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"delivery_health": schema.SingleNestedAttribute{
							Description: "The most recent delivery results for this destination.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaTelemetryDestinationsDeliveryHealthDataSourceModel](ctx),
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
						},
						"display_name": schema.StringAttribute{
							Description: "Human-readable name for the destination. Null when none was set.",
							Computed:    true,
						},
						"endpoint_url": schema.StringAttribute{
							Description: "The base URL of the destination's OTLP/HTTP endpoint, exactly as registered.\n\nThe API appends the per-signal path, such as `/v1/traces`, on delivery, unless `traces.endpoint_url` is set.",
							Computed:    true,
						},
						"header_names": schema.ListAttribute{
							Description: "Names of the registered request headers. Header values are write-only and are never returned.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"state": schema.SingleNestedAttribute{
							Description: "Whether the destination receives deliveries.\n\nTerraform does not change `state`. To enable a destination again after the API disables it, use the Console or the API. `terraform apply -replace` also gives an enabled destination, but it deletes the old one first, so export stops if the API refuses the new one.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaTelemetryDestinationsStateDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"enabled": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
									},
									CustomType: customfield.NewNestedObjectType[BetaTelemetryDestinationsStateDataSourceModelEnabled](ctx),
									Attributes: map[string]schema.Attribute{},
								},
								"disabled": schema.SingleNestedAttribute{
									Computed: true,
									Validators: []validator.Object{
										objectvalidator.AlsoRequires(path.MatchRelative().AtName("reason")),
									},
									CustomType: customfield.NewNestedObjectType[BetaTelemetryDestinationsStateDataSourceModelDisabled](ctx),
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
						},
						"traces": schema.SingleNestedAttribute{
							Description: "The destination's settings for the traces it receives.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaTelemetryDestinationsTracesDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"content_mode": schema.StringAttribute{
									Description: "What the exported spans contain.\nAvailable values: \"metadata_only\", \"content\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("metadata_only", "content"),
									},
								},
								"enabled": schema.BoolAttribute{
									Description: "Whether the destination receives traces. A destination whose `enabled` is false keeps its other settings.",
									Computed:    true,
								},
								"endpoint_url": schema.StringAttribute{
									Description: "The full URL that the API posts traces to, exactly as registered, or `null` if the destination doesn't have one.\n\nWhen it is `null`, the API posts traces to `endpoint_url` with `/v1/traces` appended.",
									Computed:    true,
								},
								"max_content_bytes": schema.Int64Attribute{
									Description: "The most bytes of content that one exported span can contain, or `null` if only the API's maximum applies.\n\nContent means model prompts and responses, and tool inputs and outputs. The API shortens longer content to this size before it delivers the span. A destination whose `content_mode` is `metadata_only` keeps this value. It applies once `content_mode` is `content`.",
									Computed:    true,
								},
							},
						},
						"updated_at": schema.StringAttribute{
							Description: "Time of the last change to the destination's configuration or state. Changes to `delivery_health` don't change it.\n\nAn update that sets a header value always changes it, even when the value is the same as before. Adding or removing a single workspace on the destination's list doesn't change it. An update that changes the list does.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"workspaces": schema.StringAttribute{
							Description: "Which of the organization's workspaces the destination covers.\nAvailable values: \"all\", \"include\", \"exclude\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"all",
									"include",
									"exclude",
								),
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaTelemetryDestinationsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaTelemetryDestinationsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
