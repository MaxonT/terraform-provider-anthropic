// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package service_account

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*ServiceAccountDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Named non-human identity within the caller's organization.\n\nA service account is a pure identity: name + org. Authorization lives on\nwhatever references it (federation rules).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID of the service account.",
				Computed:    true,
			},
			"service_account_id": schema.StringAttribute{
				Description: "ID of the service account.",
				Required:    true,
			},
			"archived_at": schema.StringAttribute{
				Description: "If set, this service account is archived.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"archived_by_actor_id": schema.StringAttribute{
				Description: "Tagged ID (`user_`/`svac_`) of the actor that archived this service account.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "When this service account was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_by_actor_id": schema.StringAttribute{
				Description: "Tagged ID (`user_`/`svac_`) of the actor that created this service account.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Optional free-text description.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Admin-chosen slug identifier.",
				Computed:    true,
			},
			"organization_role": schema.StringAttribute{
				Description: "Org-level role. A federation rule may only be created or retargeted to grant `org:admin` scope when this is `admin`. A rule granting `org:admin` whose target is later demoted to `developer` is rejected at token exchange. Rules granting `org:admin` are managed in the Console.\nAvailable values: \"admin\", \"developer\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("admin", "developer"),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: "When this service account was last updated.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"updated_by_actor_id": schema.StringAttribute{
				Description: "Tagged ID (`user_`/`svac_`) of the actor that last updated this service account.",
				Computed:    true,
			},
		},
	}
}

func (d *ServiceAccountDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *ServiceAccountDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
