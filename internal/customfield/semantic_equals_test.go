// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// A user who omits an optional collection and an API that returns [] / {}
// are describing the same thing. These pin null == empty semantic equality
// on the collection types (and that genuinely different values still differ).
package customfield

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type row struct {
	Name types.String `tfsdk:"name"`
}

func TestNestedObjectList_nullSemanticallyEqualsEmpty(t *testing.T) {
	ctx := context.Background()

	null := NullObjectList[row](ctx)
	empty, diags := NewObjectList(ctx, []row{})
	if diags.HasError() {
		t.Fatalf("build empty list: %v", diags)
	}

	if !null.IsNull() {
		t.Fatal("expected the null list to be null")
	}
	eq, diags := null.ListSemanticEquals(ctx, empty)
	if diags.HasError() {
		t.Fatalf("semantic equals: %v", diags)
	}
	if !eq {
		t.Error("null and empty object lists should be semantically equal")
	}
	// Symmetric: the framework may call it with either side as receiver.
	eq, _ = empty.ListSemanticEquals(ctx, null)
	if !eq {
		t.Error("empty and null object lists should be semantically equal (reverse)")
	}

	populated, _ := NewObjectList(ctx, []row{{Name: types.StringValue("a")}})
	eq, _ = null.ListSemanticEquals(ctx, populated)
	if eq {
		t.Error("null and a populated list must NOT be semantically equal")
	}
}

func TestMap_nullSemanticallyEqualsEmpty(t *testing.T) {
	ctx := context.Background()

	null := NullMap[types.String](ctx)
	empty := NewMapMust[types.String](ctx, map[string]types.String{})

	eq, diags := null.MapSemanticEquals(ctx, empty)
	if diags.HasError() {
		t.Fatalf("semantic equals: %v", diags)
	}
	if !eq {
		t.Error("null and empty maps should be semantically equal")
	}

	populated := NewMapMust[types.String](ctx, map[string]types.String{
		"k": types.StringValue("v"),
	})
	eq, _ = null.MapSemanticEquals(ctx, populated)
	if eq {
		t.Error("null and a populated map must NOT be semantically equal")
	}
}

// Compile-time proof that the collections implement the framework's
// semantic-equality interfaces (the framework only consults them if so).
var (
	_ basetypes.ListValuableWithSemanticEquals = (*NestedObjectList[types.String])(nil)
	_ basetypes.SetValuableWithSemanticEquals  = (*NestedObjectSet[types.String])(nil)
	_ basetypes.MapValuableWithSemanticEquals  = (*NestedObjectMap[types.String])(nil)
	_ basetypes.MapValuableWithSemanticEquals  = (*Map[types.String])(nil)
)
