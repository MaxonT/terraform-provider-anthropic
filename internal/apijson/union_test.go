// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package apijson

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

type unionArmCard struct {
	Number types.String `tfsdk:"number" json:"number,required"`
	Seed   types.String `tfsdk:"seed" json:"seed,optional,create_only"`
	Secret types.String `tfsdk:"secret" json:"secret,optional,no_refresh,sensitive"`
}

type unionArmBank struct {
	IBAN types.String `tfsdk:"iban" json:"iban,required"`
}

// unionModel stands in for a generated union model: one pointer per arm.
type unionModel struct {
	Card *unionArmCard `tfsdk:"card" json:"-"`
	Bank *unionArmBank `tfsdk:"bank" json:"-"`
}

// UnionPrior takes the state as the field's own type, value or pointer; a
// typed nil pointer (the prior lacks the block) and NoPrior (a list item) are
// update bodies without a prior; an untyped nil is a create.
func TestUnionPrior(t *testing.T) {
	m := unionModel{Bank: &unionArmBank{IBAN: types.StringValue("x")}}
	if p, update := UnionPrior[unionModel](m); p == nil || p.Bank == nil || !update {
		t.Fatalf("value state: prior %v update %v", p, update)
	}
	if p, update := UnionPrior[unionModel](&m); p != &m || !update {
		t.Fatalf("pointer state: prior %v update %v", p, update)
	}
	if p, update := UnionPrior[unionModel]((*unionModel)(nil)); p != nil || !update {
		t.Fatalf("typed nil state: prior %v update %v", p, update)
	}
	if p, update := UnionPrior[unionModel](NoPrior{}); p != nil || !update {
		t.Fatalf("NoPrior state: prior %v update %v", p, update)
	}
	if p, update := UnionPrior[unionModel](nil); p != nil || update {
		t.Fatalf("no state: prior %v update %v", p, update)
	}
}

// MarshalVariant sends the arm in full on create; in an update body it diffs
// against the prior arm (a create-only field left out, an unchanged secret not
// replayed) or, when the prior lacks the arm, against an empty one (create-only
// out, the secret sent); and it injects the constants in the order given.
func TestMarshalVariant(t *testing.T) {
	arm := &unionArmCard{Number: types.StringValue("4242"), Seed: types.StringValue("s"), Secret: types.StringValue("hush")}

	created, err := MarshalVariant(arm, (*unionModel)(nil), "Card", false, "kind", "plastic", "type", "card")
	if err != nil {
		t.Fatal(err)
	}
	if string(created) != `{"number":"4242","secret":"hush","seed":"s","kind":"plastic","type":"card"}` {
		t.Fatalf("create: %s", created)
	}

	same := &unionModel{Card: &unionArmCard{Number: types.StringValue("1111"), Seed: types.StringValue("s"), Secret: types.StringValue("hush")}}
	updated, err := MarshalVariant(arm, same, "Card", true, "type", "card")
	if err != nil {
		t.Fatal(err)
	}
	if got := string(updated); !strings.Contains(got, "4242") || strings.Contains(got, `"seed"`) || strings.Contains(got, "hush") || !strings.Contains(got, `"type":"card"`) {
		t.Fatalf("update against the same arm: %s", got)
	}

	other := &unionModel{Bank: &unionArmBank{IBAN: types.StringValue("x")}}
	for name, prior := range map[string]*unionModel{"arm switch": other, "no prior": nil} {
		switched, err := MarshalVariant(arm, prior, "Card", true, "type", "card")
		if err != nil {
			t.Fatal(err)
		}
		if got := string(switched); !strings.Contains(got, "hush") || !strings.Contains(got, "4242") || strings.Contains(got, `"seed"`) {
			t.Fatalf("%s: an update body against an empty arm sends the secret, not the create-only field: %s", name, got)
		}
	}
}
