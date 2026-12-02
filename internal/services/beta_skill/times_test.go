// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_skill

import (
	"encoding/json"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
)

// A configuration can compare a skill's created_at with the one its data
// sources show, so all three spell a time as the API did.
func TestTheResourceAndTheDataSourcesSpellATimeAlike(t *testing.T) {
	for _, sent := range []string{"2026-08-25T18:18:14Z", "2026-08-25T18:18:14.805101Z", "2026-08-25T18:18:14.805100Z"} {
		t.Run(sent, func(t *testing.T) {
			body := []byte(`{"id":"skill_1","created_at":"` + sent + `","updated_at":"` + sent + `"}`)
			var answer anthropic.BetaSkill
			if err := json.Unmarshal(body, &answer); err != nil {
				t.Fatal(err)
			}
			var managed BetaSkillModel
			applySkill(&managed, &answer)
			var one BetaSkillDataSourceModel
			if err := apijson.Unmarshal(body, &one); err != nil {
				t.Fatal(err)
			}
			var item BetaSkillsItemsDataSourceModel
			if err := apijson.Unmarshal(body, &item); err != nil {
				t.Fatal(err)
			}

			for where, got := range map[string]string{
				"the resource's created_at":         managed.CreatedAt.ValueString(),
				"the resource's updated_at":         managed.UpdatedAt.ValueString(),
				"the data source's created_at":      one.CreatedAt.ValueString(),
				"the data source's updated_at":      one.UpdatedAt.ValueString(),
				"the list data source's created_at": item.CreatedAt.ValueString(),
				"the list data source's updated_at": item.UpdatedAt.ValueString(),
			} {
				if got != sent {
					t.Errorf("%s = %s, and the API said %s", where, got, sent)
				}
			}
		})
	}
}
