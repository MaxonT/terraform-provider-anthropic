// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_deployment

import (
	"context"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// Both filters are inclusive, so a fraction of a second lost on the way to the
// API moves the boundary and changes which deployments the data sources return.
func TestCreatedAtFiltersKeepFractionalSeconds(t *testing.T) {
	for name, written := range map[string]string{
		"a whole second": "2026-01-02T03:04:05Z",
		"a fraction":     "2026-01-02T03:04:05.678Z",
	} {
		at := timetypes.NewRFC3339ValueMust(written)
		for dataSource, model := range map[string]interface {
			toListParams(context.Context) (anthropic.BetaDeploymentListParams, diag.Diagnostics)
		}{
			"anthropic_beta_deployments": &BetaDeploymentsDataSourceModel{CreatedAtGte: at, CreatedAtLte: at},
			"anthropic_beta_deployment": &BetaDeploymentDataSourceModel{
				FindOneBy: &BetaDeploymentFindOneByDataSourceModel{CreatedAtGte: at, CreatedAtLte: at},
			},
		} {
			t.Run(dataSource+" with "+name, func(t *testing.T) {
				params, diags := model.toListParams(context.Background())
				if diags.HasError() {
					t.Fatal(diags)
				}
				query, err := params.URLQuery()
				if err != nil {
					t.Fatal(err)
				}

				for _, filter := range []string{"created_at[gte]", "created_at[lte]"} {
					if got := query.Get(filter); got != written {
						t.Errorf("%s = %q, want %q", filter, got, written)
					}
				}
			})
		}
	}
}
