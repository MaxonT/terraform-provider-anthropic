// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package types_test

import (
	"maps"
	"math/big"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
)

// Shapes mirroring the generated schemas the walker exists for: a union of
// network policies (single-nested arms with computed children) and a list of
// toolsets, each holding a defaults object and a list of per-tool configs.

var (
	limitedT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"allow_mcp_servers":      tftypes.Bool,
		"allow_package_managers": tftypes.Bool,
		"allowed_hosts":          tftypes.List{ElementType: tftypes.String},
	}}
	unrestrictedT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	networkingT   = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"limited":      limitedT,
		"unrestricted": unrestrictedT,
	}}
	toolConfigT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"name":              tftypes.String,
		"allowed_domains":   tftypes.List{ElementType: tftypes.String},
		"enabled":           tftypes.Bool,
		"permission_policy": tftypes.String,
	}}
	defaultConfigT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"permission_policy": tftypes.String,
	}}
	toolsetT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"default_config": defaultConfigT,
		"configs":        tftypes.List{ElementType: toolConfigT},
	}}
	fileT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"path":   tftypes.String,
		"sha256": tftypes.String,
	}}
	rootT = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"name":       tftypes.String,
		"updated_at": tftypes.String,
		"networking": networkingT,
		"tools":      tftypes.List{ElementType: toolsetT},
		"labels":     tftypes.Map{ElementType: defaultConfigT},
		"files":      tftypes.Set{ElementType: fileT},
	}}
)

func unknown(t tftypes.Type) tftypes.Value { return tftypes.NewValue(t, tftypes.UnknownValue) }

// str and boolean accept a Go value, nil (null) or a ready-made tftypes.Value
// (e.g. an unknown).
func str(v any) tftypes.Value     { return value(tftypes.String, v) }
func boolean(v any) tftypes.Value { return value(tftypes.Bool, v) }

func value(t tftypes.Type, v any) tftypes.Value {
	if tv, ok := v.(tftypes.Value); ok {
		return tv
	}
	return tftypes.NewValue(t, v)
}

func obj(t tftypes.Object, attrs map[string]tftypes.Value) tftypes.Value {
	// Absent attributes default to null so cases only spell out what matters.
	full := map[string]tftypes.Value{}
	for name, at := range t.AttributeTypes {
		if v, ok := attrs[name]; ok {
			full[name] = v
		} else {
			full[name] = tftypes.NewValue(at, nil)
		}
	}
	return tftypes.NewValue(t, full)
}

func list(el tftypes.Type, items ...tftypes.Value) tftypes.Value {
	return tftypes.NewValue(tftypes.List{ElementType: el}, items)
}

func toolConfig(name string, enabled, policy any) tftypes.Value {
	return obj(toolConfigT, map[string]tftypes.Value{
		"name": str(name), "enabled": boolean(enabled), "permission_policy": str(policy),
	})
}

func toolset(defaultPolicy any, configs ...tftypes.Value) tftypes.Value {
	return obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str(defaultPolicy)}),
		"configs":        list(toolConfigT, configs...),
	})
}

func root(attrs map[string]tftypes.Value) tftypes.Value { return obj(rootT, attrs) }

func mustKeep(t *testing.T, plan, state, config tftypes.Value) tftypes.Value {
	t.Helper()
	got, err := helpers.KeepPriorNestedValues(plan, state, config, helpers.NestedPlan{})
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	return got
}

func at(t *testing.T, v tftypes.Value, steps ...tftypes.AttributePathStep) tftypes.Value {
	t.Helper()
	found, _, err := tftypes.WalkAttributePath(v, tftypes.NewAttributePathWithSteps(steps))
	if err != nil {
		t.Fatalf("walk %v: %v", steps, err)
	}
	return found.(tftypes.Value)
}

func attrName(n string) tftypes.AttributePathStep { return tftypes.AttributeName(n) }
func idx(i int) tftypes.AttributePathStep         { return tftypes.ElementKeyInt(i) }
func key(k string) tftypes.AttributePathStep      { return tftypes.ElementKeyString(k) }

func assertValue(t *testing.T, got, want tftypes.Value) {
	t.Helper()
	if !got.Equal(want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func assertUnknown(t *testing.T, got tftypes.Value) {
	t.Helper()
	if got.IsKnown() {
		t.Fatalf("got %s, want unknown", got)
	}
}

// assertKnownValuesKept fails for each value that is known in first and not the
// same in second. A partly known set is passed over: its elements have no
// address to find them by in second.
func assertKnownValuesKept(t *testing.T, first, second tftypes.Value) {
	t.Helper()
	err := tftypes.Walk(first, func(path *tftypes.AttributePath, v tftypes.Value) (bool, error) {
		if !v.IsFullyKnown() {
			return v.IsKnown() && !v.Type().Is(tftypes.Set{}), nil
		}
		if got := at(t, second, path.Steps()...); !got.Equal(v) {
			t.Errorf("%s: the first plan has %s, the second %s", path, v, got)
		}
		return false, nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}

// A union arm chosen for the first time has no prior object: its computed
// children must stay unknown so the server default is accepted on apply
// (copying the prior null is the "inconsistent result after apply" bug).
func TestNewlyChosenArmStaysUnknown(t *testing.T) {
	state := root(map[string]tftypes.Value{
		"name":       str("env"),
		"networking": obj(networkingT, map[string]tftypes.Value{"unrestricted": obj(unrestrictedT, nil)}),
	})
	limitedCfg := obj(limitedT, map[string]tftypes.Value{"allow_package_managers": boolean(true)})
	config := root(map[string]tftypes.Value{
		"name":       str("env"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": limitedCfg}),
	})
	plan := root(map[string]tftypes.Value{
		"name":       str("env"),
		"updated_at": unknown(tftypes.String),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, map[string]tftypes.Value{
			"allow_mcp_servers":      unknown(tftypes.Bool),
			"allow_package_managers": boolean(true),
			"allowed_hosts":          unknown(tftypes.List{ElementType: tftypes.String}),
		})}),
	})

	got := mustKeep(t, plan, state, config)
	assertUnknown(t, at(t, got, attrName("networking"), attrName("limited"), attrName("allow_mcp_servers")))
	assertUnknown(t, at(t, got, attrName("networking"), attrName("limited"), attrName("allowed_hosts")))
	// Top-level unknowns are not this walker's business.
	assertUnknown(t, at(t, got, attrName("updated_at")))
}

// Within an existing nested object, unconfigured computed children keep their
// prior values (nulls included) while configured siblings change.
func TestExistingNestedObjectKeepsPriorValues(t *testing.T) {
	prior := obj(limitedT, map[string]tftypes.Value{
		"allow_mcp_servers":      boolean(false),
		"allow_package_managers": boolean(false),
		// allowed_hosts null in prior state: null is a value worth keeping too
	})
	state := root(map[string]tftypes.Value{
		"name":       str("env"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": prior}),
	})
	config := root(map[string]tftypes.Value{
		"name": str("renamed"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, map[string]tftypes.Value{
			"allow_package_managers": boolean(true),
		})}),
	})
	plan := root(map[string]tftypes.Value{
		"name": str("renamed"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, map[string]tftypes.Value{
			"allow_mcp_servers":      unknown(tftypes.Bool),
			"allow_package_managers": boolean(true),
			"allowed_hosts":          unknown(tftypes.List{ElementType: tftypes.String}),
		})}),
	})

	got := mustKeep(t, plan, state, config)
	limited := at(t, got, attrName("networking"), attrName("limited"))
	assertValue(t, at(t, limited, attrName("allow_mcp_servers")), boolean(false))
	assertValue(t, at(t, limited, attrName("allow_package_managers")), boolean(true))
	assertValue(t, at(t, limited, attrName("allowed_hosts")), tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil))
}

// The headline case: an unrelated top-level edit must not turn every
// per-item computed value in a list into "(known after apply)".
func TestUnchangedListItemsKeepPriorValues(t *testing.T) {
	stateTools := list(toolsetT, toolset("always_ask", toolConfig("bash", true, "always_allow"), toolConfig("web_search", false, "always_ask")))
	state := root(map[string]tftypes.Value{"name": str("agent"), "tools": stateTools})
	config := root(map[string]tftypes.Value{
		"name": str("renamed"),
		"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
			"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
			"configs": list(toolConfigT,
				toolConfig("bash", nil, "always_allow"),
				obj(toolConfigT, map[string]tftypes.Value{"name": str("web_search"), "enabled": boolean(false)}),
			),
		})),
	})
	plan := root(map[string]tftypes.Value{
		"name": str("renamed"),
		"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
			"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
			"configs": list(toolConfigT,
				toolConfig("bash", unknown(tftypes.Bool), "always_allow"),
				toolConfig("web_search", false, unknown(tftypes.String)),
			),
		})),
	})

	got := mustKeep(t, plan, state, config)
	configs := at(t, got, attrName("tools"), idx(0), attrName("configs"))
	assertValue(t, at(t, configs, idx(0), attrName("enabled")), boolean(true))
	assertValue(t, at(t, configs, idx(1), attrName("permission_policy")), str("always_ask"))
}

// Volatile names stay unknown on an update, so the apply can return the value
// the server rewrote; their siblings keep their prior values. A name matches
// inside list items too (list keys are left out of it).
func TestVolatileNestedValuesStayUnknown(t *testing.T) {
	state := root(map[string]tftypes.Value{
		"name": str("agent"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, map[string]tftypes.Value{
			"allow_mcp_servers": boolean(false),
			"allowed_hosts":     list(tftypes.String, str("example.com")),
		})}),
		"tools": list(toolsetT, toolset("always_ask", toolConfig("bash", true, "always_allow"))),
	})
	config := root(map[string]tftypes.Value{
		"name":       str("renamed"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, nil)}),
		"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
			"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
			"configs":        list(toolConfigT, obj(toolConfigT, map[string]tftypes.Value{"name": str("bash")})),
		})),
	})
	plan := root(map[string]tftypes.Value{
		"name": str("renamed"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, map[string]tftypes.Value{
			"allow_mcp_servers":      unknown(tftypes.Bool),
			"allow_package_managers": unknown(tftypes.Bool),
			"allowed_hosts":          unknown(tftypes.List{ElementType: tftypes.String}),
		})}),
		"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
			"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
			"configs":        list(toolConfigT, toolConfig("bash", unknown(tftypes.Bool), unknown(tftypes.String))),
		})),
	})

	got, err := helpers.KeepPriorNestedValues(plan, state, config, helpers.NestedPlan{
		Volatile: []string{"networking.limited.allowed_hosts", "tools.configs.enabled"},
	})
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	limited := at(t, got, attrName("networking"), attrName("limited"))
	assertUnknown(t, at(t, limited, attrName("allowed_hosts")))
	assertValue(t, at(t, limited, attrName("allow_mcp_servers")), boolean(false))
	bash := at(t, got, attrName("tools"), idx(0), attrName("configs"), idx(0))
	assertUnknown(t, at(t, bash, attrName("enabled")))
	assertValue(t, at(t, bash, attrName("permission_policy")), str("always_allow"))

	// Without the names, the same plan pins every value.
	pinned := mustKeep(t, plan, state, config)
	assertValue(t, at(t, pinned, attrName("networking"), attrName("limited"), attrName("allowed_hosts")), list(tftypes.String, str("example.com")))
}

// An object whose identity changed is a different object: its unknowns stay
// unknown, so the previous object's values are not sent for the new one (the
// previous agent's version for a new agent). An object with the same identity
// keeps its prior values even when another of its attributes changed.
func TestChangedIdentityKeepsUnknowns(t *testing.T) {
	limited := func(packages, mcp any) tftypes.Value {
		return obj(limitedT, map[string]tftypes.Value{
			"allow_package_managers": boolean(packages),
			"allow_mcp_servers":      boolean(mcp),
		})
	}
	withLimited := func(name any, l tftypes.Value) tftypes.Value {
		return obj(rootT, map[string]tftypes.Value{
			"name":       str(name),
			"networking": obj(networkingT, map[string]tftypes.Value{"limited": l}),
		})
	}
	state := withLimited("env", limited(false, true))
	nested := helpers.NestedPlan{Identity: []string{"networking.limited.allow_package_managers"}}

	// The identity changed: allow_mcp_servers stays unknown.
	config := withLimited("env", limited(true, nil))
	plan := withLimited("env", limited(true, unknown(tftypes.Bool)))
	got, err := helpers.KeepPriorNestedValues(plan, state, config, nested)
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	assertUnknown(t, at(t, got, attrName("networking"), attrName("limited"), attrName("allow_mcp_servers")))

	// The same identity, and a change elsewhere: the prior value is kept.
	config = withLimited("renamed", limited(false, nil))
	plan = withLimited("renamed", limited(false, unknown(tftypes.Bool)))
	got, err = helpers.KeepPriorNestedValues(plan, state, config, nested)
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	assertValue(t, at(t, got, attrName("networking"), attrName("limited"), attrName("allow_mcp_servers")), boolean(true))
}

// An object planned unknown as a whole is carried over from state like a leaf,
// and on a real update the volatile value inside it is planned unknown again:
// pinning the whole object would pin that value too.
func TestUnknownObjectHoldingVolatileIsReplanned(t *testing.T) {
	state := root(map[string]tftypes.Value{
		"name": str("env"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, map[string]tftypes.Value{
			"allow_mcp_servers": boolean(true),
			"allowed_hosts":     list(tftypes.String, str("example.com")),
		})}),
	})
	config := root(map[string]tftypes.Value{"name": str("renamed"), "networking": obj(networkingT, nil)})
	plan := root(map[string]tftypes.Value{
		"name":       str("renamed"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": unknown(limitedT)}),
	})

	got, err := helpers.KeepPriorNestedValues(plan, state, config, helpers.NestedPlan{
		Volatile: []string{"networking.limited.allowed_hosts"},
	})
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	limited := at(t, got, attrName("networking"), attrName("limited"))
	assertValue(t, at(t, limited, attrName("allow_mcp_servers")), boolean(true))
	assertUnknown(t, at(t, limited, attrName("allowed_hosts")))

	// With no volatile value inside, the object is copied whole.
	pinned := mustKeep(t, plan, state, config)
	assertValue(t, at(t, pinned, attrName("networking"), attrName("limited"), attrName("allowed_hosts")), list(tftypes.String, str("example.com")))
}

// A plan that changes nothing but the framework's unknowns is not an update:
// a volatile value keeps its prior value like any other, so the plan equals
// the state and Terraform reports no change. Left unknown, it would differ
// from state on every plan and apply forever (an attribute plan modifier that
// undoes the only configured difference produces exactly this plan).
func TestNoOpPlanKeepsVolatileValues(t *testing.T) {
	limited := obj(limitedT, map[string]tftypes.Value{
		"allow_mcp_servers": boolean(false),
		"allowed_hosts":     list(tftypes.String, str("example.com")),
	})
	state := root(map[string]tftypes.Value{
		"name":       str("agent"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": limited}),
	})
	config := root(map[string]tftypes.Value{
		"name":       str("agent"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, nil)}),
	})
	plan := root(map[string]tftypes.Value{
		"name": str("agent"),
		"networking": obj(networkingT, map[string]tftypes.Value{"limited": obj(limitedT, map[string]tftypes.Value{
			"allow_mcp_servers":      unknown(tftypes.Bool),
			"allow_package_managers": unknown(tftypes.Bool),
			"allowed_hosts":          unknown(tftypes.List{ElementType: tftypes.String}),
		})}),
	})

	got, err := helpers.KeepPriorNestedValues(plan, state, config, helpers.NestedPlan{
		Volatile: []string{"networking.limited.allowed_hosts"},
	})
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	if !got.Equal(state) {
		t.Fatalf("a no-op plan must equal the state, got %v", got)
	}

	// The same plan with a real change elsewhere plans the volatile value unknown.
	renamed := root(map[string]tftypes.Value{
		"name":       str("renamed"),
		"networking": at(t, plan, attrName("networking")),
	})
	renamedConfig := root(map[string]tftypes.Value{
		"name":       str("renamed"),
		"networking": at(t, config, attrName("networking")),
	})
	got, err = helpers.KeepPriorNestedValues(renamed, state, renamedConfig, helpers.NestedPlan{
		Volatile: []string{"networking.limited.allowed_hosts"},
	})
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	got = at(t, got, attrName("networking"), attrName("limited"))
	assertUnknown(t, at(t, got, attrName("allowed_hosts")))
	assertValue(t, at(t, got, attrName("allow_mcp_servers")), boolean(false))
}

// An identity declared on a list item is read from that item. A list item with
// the same identity keeps its prior values on an unrelated edit; one whose
// identity changed keeps its unknowns.
func TestListItemIdentity(t *testing.T) {
	nested := helpers.NestedPlan{Identity: []string{"tools.configs.name"}}
	state := root(map[string]tftypes.Value{
		"name":  str("agent"),
		"tools": list(toolsetT, toolset("always_ask", toolConfig("bash", true, "always_allow"))),
	})
	withConfig := func(name string, enabled, policy any) tftypes.Value {
		return list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
			"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
			"configs":        list(toolConfigT, toolConfig(name, enabled, policy)),
		}))
	}
	enabled := func(v tftypes.Value) tftypes.Value {
		return at(t, v, attrName("tools"), idx(0), attrName("configs"), idx(0), attrName("enabled"))
	}

	// The same identity: the prior value is kept.
	config := root(map[string]tftypes.Value{"name": str("renamed"), "tools": withConfig("bash", nil, "always_allow")})
	plan := root(map[string]tftypes.Value{"name": str("renamed"), "tools": withConfig("bash", unknown(tftypes.Bool), "always_allow")})
	got, err := helpers.KeepPriorNestedValues(plan, state, config, nested)
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	assertValue(t, enabled(got), boolean(true))

	// Another identity: the value stays unknown.
	config = root(map[string]tftypes.Value{"name": str("agent"), "tools": withConfig("grep", nil, "always_allow")})
	plan = root(map[string]tftypes.Value{"name": str("agent"), "tools": withConfig("grep", unknown(tftypes.Bool), "always_allow")})
	got, err = helpers.KeepPriorNestedValues(plan, state, config, nested)
	if err != nil {
		t.Fatalf("KeepPriorNestedValues: %v", err)
	}
	assertUnknown(t, enabled(got))
}

// An item whose own configured values changed keeps its unknowns (the server
// may resolve them differently), without disturbing its siblings.
func TestEditedListItemStaysUnknown(t *testing.T) {
	state := root(map[string]tftypes.Value{"tools": list(toolsetT,
		toolset("always_ask", toolConfig("bash", true, "always_allow"), toolConfig("web_search", true, "always_ask")))})
	config := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
		"configs": list(toolConfigT,
			toolConfig("bash", nil, "always_ask"), // policy edited
			toolConfig("web_search", nil, "always_ask")),
	}))})
	plan := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
		"configs": list(toolConfigT,
			toolConfig("bash", unknown(tftypes.Bool), "always_ask"),
			toolConfig("web_search", unknown(tftypes.Bool), "always_ask")),
	}))})

	got := mustKeep(t, plan, state, config)
	configs := at(t, got, attrName("tools"), idx(0), attrName("configs"))
	assertUnknown(t, at(t, configs, idx(0), attrName("enabled")))
	assertValue(t, at(t, configs, idx(1), attrName("enabled")), boolean(true))
}

// Items are matched by position and told apart by their known values, so a
// reorder copies nothing: each planned item faces a prior item whose configured
// identity (here the tool name; in the generated schemas a union arm,
// mcp_server_name, skill_id or agent id) differs. Only items with no known
// distinguishing value at all would be conflated — the same trade-off
// UseStateForUnknown makes for a top-level attribute.
func TestReorderedListItemsStayUnknown(t *testing.T) {
	state := root(map[string]tftypes.Value{"tools": list(toolsetT,
		toolset("always_ask", toolConfig("bash", true, "always_allow"), toolConfig("web_search", false, "always_ask")))})
	config := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
		"configs": list(toolConfigT,
			toolConfig("web_search", nil, nil), // swapped
			toolConfig("bash", nil, nil)),
	}))})
	plan := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
		"configs": list(toolConfigT,
			toolConfig("web_search", unknown(tftypes.Bool), unknown(tftypes.String)),
			toolConfig("bash", unknown(tftypes.Bool), unknown(tftypes.String))),
	}))})

	got := mustKeep(t, plan, state, config)
	configs := at(t, got, attrName("tools"), idx(0), attrName("configs"))
	for i := 0; i < 2; i++ {
		assertUnknown(t, at(t, configs, idx(i), attrName("enabled")))
		assertUnknown(t, at(t, configs, idx(i), attrName("permission_policy")))
	}
}

// Inserting an item mid-list shifts positions: nothing may be copied from the
// item that used to sit at that index, nor for the item pushed past the end.
func TestInsertedListItemStaysUnknown(t *testing.T) {
	state := root(map[string]tftypes.Value{"tools": list(toolsetT,
		toolset("always_ask", toolConfig("bash", true, "always_allow")))})
	config := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
		"configs":        list(toolConfigT, toolConfig("write", nil, "always_ask"), toolConfig("bash", nil, "always_allow")),
	}))})
	plan := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")}),
		"configs": list(toolConfigT,
			toolConfig("write", unknown(tftypes.Bool), "always_ask"),
			toolConfig("bash", unknown(tftypes.Bool), "always_allow")),
	}))})

	got := mustKeep(t, plan, state, config)
	configs := at(t, got, attrName("tools"), idx(0), attrName("configs"))
	assertUnknown(t, at(t, configs, idx(0), attrName("enabled")))
	assertUnknown(t, at(t, configs, idx(1), attrName("enabled")))
}

// A collection of primitives inside an item is compared element by element, and
// a different length is a change by itself. An element that is unknown until
// apply may turn out to be a change, so it counts as one whatever the known
// elements say.
func TestCollectionOfPrimitivesInsideItem(t *testing.T) {
	strs := func(items ...any) tftypes.Value {
		vals := make([]tftypes.Value, len(items))
		for i, it := range items {
			vals[i] = str(it)
		}
		return list(tftypes.String, vals...)
	}
	webTool := func(domains tftypes.Value, enabled, policy any) tftypes.Value {
		return obj(toolConfigT, map[string]tftypes.Value{
			"name": str("web_fetch"), "allowed_domains": domains, "enabled": boolean(enabled), "permission_policy": str(policy),
		})
	}
	defaults := obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")})
	agent := func(tool tftypes.Value) tftypes.Value {
		return root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
			"default_config": defaults, "configs": list(toolConfigT, tool),
		}))})
	}
	state := agent(webTool(strs("api.internal.example", "docs.internal.example"), true, "always_allow"))

	cases := map[string]struct {
		domains tftypes.Value
		kept    bool
	}{
		"one element unknown":        {strs("api.internal.example", unknown(tftypes.String)), false},
		"wholly unknown":             {unknown(tftypes.List{ElementType: tftypes.String}), false},
		"all known and equal":        {strs("api.internal.example", "docs.internal.example"), true},
		"all known, one changed":     {strs("api.internal.example", "evil.example"), false},
		"longer":                     {strs("api.internal.example", "docs.internal.example", "more.example"), false},
		"emptied":                    {strs(), false},
		"nulled (attribute removed)": {tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil), false},
	}
	for label, c := range cases {
		// An unknown here is the configuration's own (an interpolation).
		config := agent(webTool(c.domains, nil, nil))
		plan := agent(webTool(c.domains, unknown(tftypes.Bool), unknown(tftypes.String)))
		got := at(t, mustKeep(t, plan, state, config), attrName("tools"), idx(0), attrName("configs"), idx(0))
		if c.kept {
			assertValue(t, at(t, got, attrName("enabled")), boolean(true))
			assertValue(t, at(t, got, attrName("permission_policy")), str("always_allow"))
		} else if at(t, got, attrName("enabled")).IsKnown() || at(t, got, attrName("permission_policy")).IsKnown() {
			t.Errorf("%s: an edited item's computed values must stay unknown, got %s", label, got)
		}
	}
}

// The same element-wise rule for sets (no positions: the planned elements must
// be the prior members) and maps (paired by key).
func TestSetAndMapOfPrimitivesInsideItem(t *testing.T) {
	tagT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"hosts":  tftypes.Set{ElementType: tftypes.String},
		"labels": tftypes.Map{ElementType: tftypes.String},
		"etag":   tftypes.String,
	}}
	rt := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"items": tftypes.List{ElementType: tagT}}}
	set := func(items ...any) tftypes.Value {
		vals := make([]tftypes.Value, len(items))
		for i, it := range items {
			vals[i] = str(it)
		}
		return tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, vals)
	}
	strMap := func(kv map[string]any) tftypes.Value {
		vals := map[string]tftypes.Value{}
		for k, v := range kv {
			vals[k] = str(v)
		}
		return tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, vals)
	}
	doc := func(hosts, labels tftypes.Value, etag any) tftypes.Value {
		return tftypes.NewValue(rt, map[string]tftypes.Value{"items": tftypes.NewValue(tftypes.List{ElementType: tagT},
			[]tftypes.Value{tftypes.NewValue(tagT, map[string]tftypes.Value{"hosts": hosts, "labels": labels, "etag": str(etag)})})})
	}
	priorHosts, priorLabels := set("a", "b"), strMap(map[string]any{"team": "core", "env": "prod"})
	state := doc(priorHosts, priorLabels, "v1")
	u := unknown(tftypes.String)
	cases := map[string]struct {
		hosts, labels tftypes.Value
		kept          bool
	}{
		"set member unknown":   {set("b", u), priorLabels, false},
		"set member replaced":  {set("b", "c"), priorLabels, false},
		"set grown":            {set("a", "b", "c"), priorLabels, false},
		"set in another order": {set("b", "a"), priorLabels, true},
		"map value unknown":    {priorHosts, strMap(map[string]any{"team": "core", "env": u}), false},
		"map value changed":    {priorHosts, strMap(map[string]any{"team": "edge", "env": "prod"}), false},
		"map key renamed":      {priorHosts, strMap(map[string]any{"team": "core", "environment": "prod"}), false},
		"map key dropped":      {priorHosts, strMap(map[string]any{"team": "core"}), false},
		"both unchanged":       {priorHosts, priorLabels, true},
	}
	for label, c := range cases {
		config := doc(c.hosts, c.labels, nil)
		plan := doc(c.hosts, c.labels, u)
		etag := at(t, mustKeep(t, plan, state, config), attrName("items"), idx(0), attrName("etag"))
		switch {
		case c.kept && !etag.Equal(str("v1")):
			t.Errorf("%s: etag should be carried forward, got %s", label, etag)
		case !c.kept && etag.IsKnown():
			t.Errorf("%s: etag should stay unknown, got %s", label, etag)
		}
	}
}

// A set of objects (or of lists of objects) inside an item is compared in
// full: nothing beneath a set element is visited later, so a changed element
// must mark the item edited here. A computed value that the configuration leaves
// out of an element matches whatever a prior element holds. An interpolation
// anywhere in the set marks the item edited, as it does outside a set.
func TestSetOfObjectsInsideItemIsComparedInFull(t *testing.T) {
	ruleT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"host": tftypes.String, "ports": tftypes.List{ElementType: tftypes.String}, "id": tftypes.String,
	}}
	groupT := tftypes.List{ElementType: ruleT}
	itemT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"rules": tftypes.Set{ElementType: groupT}, "etag": tftypes.String}}
	rt := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"items": tftypes.List{ElementType: itemT}}}
	// Each rule is a group of its own, so each is one set element.
	group := func(host, port, id any) tftypes.Value {
		return list(ruleT, tftypes.NewValue(ruleT, map[string]tftypes.Value{"host": str(host), "ports": list(tftypes.String, str(port)), "id": str(id)}))
	}
	doc := func(etag any, groups ...tftypes.Value) tftypes.Value {
		return tftypes.NewValue(rt, map[string]tftypes.Value{"items": list(itemT,
			tftypes.NewValue(itemT, map[string]tftypes.Value{"rules": set(groupT, groups...), "etag": str(etag)}))})
	}
	u := unknown(tftypes.String)
	state := doc("v1", group("a", "80", "r1"), group("b", "443", "r2"))
	// computed is null in the configuration and unknown in the plan.
	cases := map[string]struct {
		groups func(computed any) []tftypes.Value
		kept   bool
	}{
		"unchanged": {func(computed any) []tftypes.Value {
			return []tftypes.Value{group("a", "80", computed), group("b", "443", computed)}
		}, true},
		"element changed": {func(computed any) []tftypes.Value {
			return []tftypes.Value{group("evil", "80", computed), group("b", "443", computed)}
		}, false},
		"interpolation in an element": {func(computed any) []tftypes.Value {
			return []tftypes.Value{group("a", u, computed), group("b", "443", computed)}
		}, false},
		"two elements claim one prior": {func(computed any) []tftypes.Value {
			return []tftypes.Value{group("b", "443", computed), group("b", "443", "r2")}
		}, false},
	}
	for label, c := range cases {
		etag := at(t, mustKeep(t, doc(u, c.groups(u)...), state, doc(nil, c.groups(nil)...)), attrName("items"), idx(0), attrName("etag"))
		switch {
		case c.kept && !etag.Equal(str("v1")):
			t.Errorf("%s: etag should be carried forward, got %s", label, etag)
		case !c.kept && etag.IsKnown():
			t.Errorf("%s: etag should stay unknown, got %s", label, etag)
		}
	}
}

// A change elsewhere in the enclosing item (here the toolset's defaults, which
// the per-tool values inherit from) disqualifies the whole item.
func TestOuterItemChangeKeepsInnerUnknowns(t *testing.T) {
	state := root(map[string]tftypes.Value{"tools": list(toolsetT,
		toolset("always_ask", toolConfig("bash", true, "always_ask")))})
	config := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_allow")}),
		"configs":        list(toolConfigT, obj(toolConfigT, map[string]tftypes.Value{"name": str("bash")})),
	}))})
	plan := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_allow")}),
		"configs":        list(toolConfigT, toolConfig("bash", unknown(tftypes.Bool), unknown(tftypes.String))),
	}))})

	got := mustKeep(t, plan, state, config)
	bash := at(t, got, attrName("tools"), idx(0), attrName("configs"), idx(0))
	assertUnknown(t, at(t, bash, attrName("enabled")))
	assertUnknown(t, at(t, bash, attrName("permission_policy")))
}

// A wholly unconfigured computed object inside an unchanged item is carried
// forward as one value.
func TestUnknownNestedObjectCopiedWhole(t *testing.T) {
	priorDefaults := obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")})
	state := root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": priorDefaults,
		"configs":        list(toolConfigT),
	}))})
	config := root(map[string]tftypes.Value{"name": str("x"), "tools": list(toolsetT, obj(toolsetT, nil))})
	plan := root(map[string]tftypes.Value{"name": str("x"), "tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
		"default_config": unknown(defaultConfigT),
		"configs":        unknown(tftypes.List{ElementType: toolConfigT}),
	}))})

	got := mustKeep(t, plan, state, config)
	ts := at(t, got, attrName("tools"), idx(0))
	assertValue(t, at(t, ts, attrName("default_config")), priorDefaults)
	assertValue(t, at(t, ts, attrName("configs")), list(toolConfigT))
}

// An unknown that comes from the configuration itself (an interpolation that is
// not known until apply) is never replaced. It may turn out to be an edit, so
// the computed values of the item that holds it stay unknown too, without
// disturbing the item's siblings or the item that encloses it.
func TestListItemHoldingInterpolationStaysUnknown(t *testing.T) {
	priorDefaults := obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")})
	state := root(map[string]tftypes.Value{"tools": list(toolsetT,
		toolset("always_ask", toolConfig("bash", true, "always_ask"), toolConfig("web_search", true, "always_ask")))})
	agent := func(defaults tftypes.Value, enabled any) tftypes.Value {
		return root(map[string]tftypes.Value{"tools": list(toolsetT, obj(toolsetT, map[string]tftypes.Value{
			"default_config": defaults,
			"configs": list(toolConfigT,
				toolConfig("bash", enabled, unknown(tftypes.String)),
				toolConfig("web_search", enabled, "always_ask")),
		}))})
	}
	config := agent(tftypes.NewValue(defaultConfigT, nil), nil)
	plan := agent(unknown(defaultConfigT), unknown(tftypes.Bool))

	got := at(t, mustKeep(t, plan, state, config), attrName("tools"), idx(0))

	assertUnknown(t, at(t, got, attrName("configs"), idx(0), attrName("permission_policy")))
	assertUnknown(t, at(t, got, attrName("configs"), idx(0), attrName("enabled")))
	assertValue(t, at(t, got, attrName("configs"), idx(1), attrName("enabled")), boolean(true))
	assertValue(t, at(t, got, attrName("default_config")), priorDefaults)
}

// Terraform plans an update twice: before the apply, and again during it, once
// it knows the values the configuration was waiting for. The apply fails with
// "Provider produced inconsistent final plan" unless every value the first plan
// showed as known is the same in the second, whatever the awaited value turns
// out to be.
func TestKnownPlannedValuesSurviveTheSecondPlan(t *testing.T) {
	type attrs = map[string]tftypes.Value
	ruleT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"port": tftypes.String, "id": tftypes.String}}
	rulesT := tftypes.List{ElementType: ruleT}
	labelsT := tftypes.Map{ElementType: tftypes.String}
	itemT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"size": tftypes.String, "hosts": tftypes.List{ElementType: tftypes.String}, "labels": labelsT, "tags": stringSetT,
		"rules": rulesT, "etag": tftypes.String,
	}}
	rt := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"items": tftypes.List{ElementType: itemT}}}
	rule := func(port, id any) tftypes.Value {
		return tftypes.NewValue(ruleT, attrs{"port": str(port), "id": str(id)})
	}
	// doc holds one item, configured as the prior one is but for the attributes
	// in with. The item's etag and its rules' ids are the computed values.
	doc := func(computed any, with attrs) tftypes.Value {
		item := attrs{
			"size":   str("a"),
			"hosts":  list(tftypes.String, str("a"), str("b")),
			"labels": tftypes.NewValue(labelsT, attrs{"k": str("a")}),
			"tags":   set(tftypes.String, str("a"), str("b")),
			"rules":  list(ruleT, rule("a", computed), rule("b", computed)),
			"etag":   str(computed),
		}
		maps.Copy(item, with)
		return tftypes.NewValue(rt, attrs{"items": list(itemT, tftypes.NewValue(itemT, item))})
	}
	state := doc("v1", nil)
	u := unknown(tftypes.String)
	priorOrNew := []tftypes.Value{str("a"), str("z")}
	cases := map[string]struct {
		awaited  tftypes.Value
		resolved []tftypes.Value
		with     func(v tftypes.Value, computed any) attrs
	}{
		"attribute": {u, priorOrNew, func(v tftypes.Value, _ any) attrs { return attrs{"size": v} }},
		"list member": {u, priorOrNew, func(v tftypes.Value, _ any) attrs {
			return attrs{"hosts": list(tftypes.String, v, str("b"))}
		}},
		"map member": {u, priorOrNew, func(v tftypes.Value, _ any) attrs {
			return attrs{"labels": tftypes.NewValue(labelsT, attrs{"k": v})}
		}},
		"set member": {u, priorOrNew, func(v tftypes.Value, _ any) attrs {
			return attrs{"tags": set(tftypes.String, v, str("b"))}
		}},
		"attribute of an inner item": {u, priorOrNew, func(v tftypes.Value, computed any) attrs {
			return attrs{"rules": list(ruleT, rule(v, computed), rule("b", computed))}
		}},
		"whole list of inner items": {unknown(rulesT), []tftypes.Value{tftypes.NewValue(rulesT, nil)}, func(v tftypes.Value, _ any) attrs {
			return attrs{"rules": v}
		}},
	}
	for label, c := range cases {
		t.Run(label, func(t *testing.T) {
			planWith := func(v tftypes.Value) tftypes.Value {
				return mustKeep(t, doc(u, c.with(v, u)), state, doc(nil, c.with(v, nil)))
			}

			first := planWith(c.awaited)

			for _, v := range c.resolved {
				assertKnownValuesKept(t, first, planWith(v))
			}
		})
	}
}

// Map items are matched by key; set items have no stable identity and are
// never touched.
func TestMapByKeyAndSetsUntouched(t *testing.T) {
	prior := obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": str("always_ask")})
	state := root(map[string]tftypes.Value{
		"labels": tftypes.NewValue(tftypes.Map{ElementType: defaultConfigT}, map[string]tftypes.Value{"a": prior}),
		"files": tftypes.NewValue(tftypes.Set{ElementType: fileT}, []tftypes.Value{
			obj(fileT, map[string]tftypes.Value{"path": str("SKILL.md"), "sha256": str("abc")}),
		}),
	})
	config := root(map[string]tftypes.Value{
		"name":   str("x"),
		"labels": tftypes.NewValue(tftypes.Map{ElementType: defaultConfigT}, map[string]tftypes.Value{"a": obj(defaultConfigT, nil), "b": obj(defaultConfigT, nil)}),
		"files":  tftypes.NewValue(tftypes.Set{ElementType: fileT}, []tftypes.Value{obj(fileT, map[string]tftypes.Value{"path": str("SKILL.md")})}),
	})
	plan := root(map[string]tftypes.Value{
		"name": str("x"),
		"labels": tftypes.NewValue(tftypes.Map{ElementType: defaultConfigT}, map[string]tftypes.Value{
			"a": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": unknown(tftypes.String)}),
			"b": obj(defaultConfigT, map[string]tftypes.Value{"permission_policy": unknown(tftypes.String)}),
		}),
		"files": tftypes.NewValue(tftypes.Set{ElementType: fileT}, []tftypes.Value{
			obj(fileT, map[string]tftypes.Value{"path": str("SKILL.md"), "sha256": unknown(tftypes.String)}),
		}),
	})

	got := mustKeep(t, plan, state, config)
	assertValue(t, at(t, got, attrName("labels"), key("a"), attrName("permission_policy")), str("always_ask"))
	assertUnknown(t, at(t, got, attrName("labels"), key("b"), attrName("permission_policy")))
	var files []tftypes.Value
	if err := at(t, got, attrName("files")).As(&files); err != nil || len(files) != 1 {
		t.Fatalf("files: %v %v", files, err)
	}
	assertUnknown(t, at(t, files[0], attrName("sha256")))
}

// Item matching compares numbers by value, not representation.
func TestNumbersCompareByValue(t *testing.T) {
	numT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"n": tftypes.Number, "c": tftypes.String}}
	rt := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"items": tftypes.List{ElementType: numT}}}
	item := func(n *big.Float, c tftypes.Value) tftypes.Value {
		return tftypes.NewValue(numT, map[string]tftypes.Value{"n": tftypes.NewValue(tftypes.Number, n), "c": c})
	}
	state := tftypes.NewValue(rt, map[string]tftypes.Value{"items": tftypes.NewValue(tftypes.List{ElementType: numT}, []tftypes.Value{item(big.NewFloat(3), str("kept"))})})
	config := tftypes.NewValue(rt, map[string]tftypes.Value{"items": tftypes.NewValue(tftypes.List{ElementType: numT}, []tftypes.Value{item(big.NewFloat(3), str(nil))})})
	plan := tftypes.NewValue(rt, map[string]tftypes.Value{"items": tftypes.NewValue(tftypes.List{ElementType: numT}, []tftypes.Value{item(big.NewFloat(3), unknown(tftypes.String))})})

	got := mustKeep(t, plan, state, config)
	assertValue(t, at(t, got, attrName("items"), idx(0), attrName("c")), str("kept"))
}
