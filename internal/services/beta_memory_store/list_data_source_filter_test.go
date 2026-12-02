// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_memory_store

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
)

// Both filters are inclusive, so a fraction of a second lost on the way to the
// API moves the boundary and changes which memory stores the data source returns.
func TestCreatedAtFiltersKeepFractionalSeconds(t *testing.T) {
	for name, written := range map[string]string{
		"a whole second": "2026-01-02T03:04:05Z",
		"a fraction":     "2026-01-02T03:04:05.678Z",
	} {
		t.Run(name, func(t *testing.T) {
			at := timetypes.NewRFC3339ValueMust(written)
			model := BetaMemoryStoresDataSourceModel{CreatedAtGte: at, CreatedAtLte: at}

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
