// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaTunnelCertificateResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A CA certificate attached to a tunnel. The server certificate of the gateway in your network must chain to it. A tunnel holds at most two certificates that are not archived, so that one can replace the other without a gap.\n\nThe API accepts the same credentials and organizations as for `anthropic_beta_tunnel`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Unique identifier for the certificate, prefixed with `tcrt_`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"tunnel_id": schema.StringAttribute{
				Description:   "ID of the tunnel (`tnl_...`).\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ca_certificate_pem": schema.StringAttribute{
				Description:   "PEM-encoded X.509 CA certificate. Must contain exactly one certificate and no private-key material. Maximum 8KB.\n\nA tunnel with no certificate refuses MCP traffic, so set `lifecycle { create_before_destroy = true }` to replace its only certificate without a gap.\nChanging it to a different certificate replaces (destroys and re-creates) the resource.",
				Required:      true,
				PlanModifiers: []planmodifier.String{requiresReplaceIfAnotherCertificate()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `mcp-tunnels-2026-06-22` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime string indicating when the certificate was archived. Null if it is still in the trusted set.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime string indicating when the certificate was registered.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"expires_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime string indicating when the certificate expires, or `null` if it does not expire.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"fingerprint": schema.StringAttribute{
				Description:   "Lowercase hex SHA-256 fingerprint of the certificate's DER encoding.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaTunnelCertificateResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaTunnelCertificateResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
