// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package mcpwiring checks an agent's MCP wiring when ModifyPlan plans a
// create or an update. MCP servers and MCP toolsets have to pair up
// exactly: every `mcp_toolset` names a server declared in `mcp_servers`, and
// every declared server is named by an `mcp_toolset`. A mismatch otherwise
// shows only once the apply is under way, or when a session first runs; this
// reports it in the plan, at the tool or the server that holds the stray name.
package mcpwiring

import (
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// mcpName is an MCP server name and the index of the list item that holds it.
type mcpName struct {
	index int
	name  string
}

// Check compares the server names `mcp_servers` declares with the
// ones the `mcp_toolset` entries of `tools` name, as exact strings: no case
// folding or other normalization.
//
// Each direction is judged only when the side it is compared against is fully
// known. One unknown server name could turn out to be the name a toolset asks
// for, so while any is unknown no toolset is called undeclared; likewise one
// unknown toolset could be the one that uses a server. A name left null is the
// schema's own error to report, and is treated the same way, so one mistake
// is reported once.
//
// Each one is reported at the list item, not at the name inside it: Terraform
// shows the item's own line for that, but for a path that goes further into
// the item it shows the resource's opening line, or a top-level argument that
// happens to share the last name (`name`).
//
// Both mismatches are warnings, which leave the plan standing. An error would
// stop it, and with it every later run of that configuration (a destroy
// included, since Terraform plans the configuration first) until the
// configuration is corrected. That is only right for a mismatch the API
// refuses on every write, which the provider cannot tell from here.
//
// It reads the raw value because an agent's model decodes an unknown object
// and a null one alike to nil, and the two mean different things here: an
// unknown `mcp_toolset` may use a server, a null one is another kind of tool.
func Check(agent tftypes.Value) diag.Diagnostics {
	var diags diag.Diagnostics
	declared, declaredComplete := mcpServerNames(agent)
	used, usedComplete := mcpToolsetServerNames(agent)

	if declaredComplete {
		for _, toolset := range used {
			if hasName(declared, toolset.name) {
				continue
			}
			diags.AddAttributeWarning(
				path.Root("tools").AtListIndex(toolset.index),
				"MCP toolset names an undeclared MCP server",
				fmt.Sprintf("mcp_servers declares no server named exactly %q, so the apply or the agent's sessions are likely to fail. Declare the server, or correct the name.", toolset.name),
			)
		}
	}
	if usedComplete {
		for _, server := range declared {
			if hasName(used, server.name) {
				continue
			}
			diags.AddAttributeWarning(
				path.Root("mcp_servers").AtListIndex(server.index),
				"MCP server is not used by any MCP toolset",
				fmt.Sprintf("No mcp_toolset in tools uses a server named exactly %q, so the apply or the agent's sessions are likely to fail. Add a tool with mcp_toolset = { mcp_server_name = %q }, or remove the server.", server.name, server.name),
			)
		}
	}
	return diags
}

// mcpServerNames returns the names `mcp_servers` declares. complete is false
// when the list, or a name in it, is not a known string.
func mcpServerNames(agent tftypes.Value) (names []mcpName, complete bool) {
	servers, ok := items(agent, "mcp_servers")
	if !ok {
		return nil, false
	}
	complete = true
	for i, server := range servers {
		name, ok := mcpServerName(server)
		if !ok {
			complete = false
			continue
		}
		names = append(names, mcpName{index: i, name: name})
	}
	return names, complete
}

// mcpServerName returns the name of one item of `mcp_servers`. An item has an
// attribute for each kind of server and sets one of them. The kinds differ by
// platform, and each has a `name`. ok is false unless exactly one kind is set
// and its name is a known string.
func mcpServerName(server tftypes.Value) (name string, ok bool) {
	set := 0
	for _, kind := range attributes(server) {
		if kind.IsNull() {
			continue // another kind of server
		}
		set++
		name, ok = stringAttribute(kind, "name")
	}
	return name, ok && set == 1
}

// mcpToolsetServerNames returns the server names the `mcp_toolset` entries of
// `tools` name. complete is false when the list, a tool that may be an MCP
// toolset, or a toolset's server name is not known.
func mcpToolsetServerNames(agent tftypes.Value) (names []mcpName, complete bool) {
	tools, ok := items(agent, "tools")
	if !ok {
		return nil, false
	}
	complete = true
	for i, tool := range tools {
		toolset, ok := attribute(tool, "mcp_toolset")
		if !ok {
			complete = false
			continue
		}
		if toolset.IsKnown() && toolset.IsNull() {
			continue // another kind of tool
		}
		name, ok := stringAttribute(toolset, "mcp_server_name")
		if !ok {
			complete = false
			continue
		}
		names = append(names, mcpName{index: i, name: name})
	}
	return names, complete
}

// items returns the elements of the named list attribute; a null list has
// none. ok is false when the list is unknown or is not there to read.
func items(object tftypes.Value, name string) (elements []tftypes.Value, ok bool) {
	list, ok := attribute(object, name)
	if !ok {
		return nil, false
	}
	// As reads a null list as no elements, and refuses an unknown one.
	if err := list.As(&elements); err != nil {
		return nil, false
	}
	return elements, true
}

// attribute returns the named attribute of an object. ok is false when the
// object is null or unknown, or has no such attribute; the attribute returned
// may itself be null or unknown.
func attribute(object tftypes.Value, name string) (value tftypes.Value, ok bool) {
	value, ok = attributes(object)[name]
	return value, ok
}

// attributes returns the attributes of an object: none when it is null or
// unknown, or is no object.
func attributes(object tftypes.Value) map[string]tftypes.Value {
	var all map[string]tftypes.Value
	if !object.IsKnown() || object.IsNull() || !object.Type().Is(tftypes.Object{}) || object.As(&all) != nil {
		return nil
	}
	return all
}

// stringAttribute returns the named string attribute of an object. ok is
// false unless it is a known string.
func stringAttribute(object tftypes.Value, name string) (text string, ok bool) {
	value, ok := attribute(object, name)
	if !ok || !value.IsKnown() || value.IsNull() {
		return "", false
	}
	if err := value.As(&text); err != nil {
		return "", false
	}
	return text, true
}

func hasName(names []mcpName, name string) bool {
	return slices.ContainsFunc(names, func(n mcpName) bool { return n.name == name })
}
