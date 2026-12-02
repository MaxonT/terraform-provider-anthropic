// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// The only thing read from a provider other than through terraform runs is
// OLD's protocol schema (terraform providers schema -json). It is folded into
// one tree of Nodes per resource type so the rest of the tool has a single
// shape to walk: a node is a leaf with a cty type, or an object with children
// and a nesting mode.

import "encoding/json"

type providerSchema struct {
	Provider          *typeSchema                `json:"provider"`
	ResourceSchemas   map[string]*typeSchema     `json:"resource_schemas"`
	DataSourceSchemas map[string]*typeSchema     `json:"data_source_schemas"`
	Ephemeral         map[string]json.RawMessage `json:"ephemeral_resource_schemas"`
	ListResources     map[string]json.RawMessage `json:"list_resource_schemas"`
	Functions         map[string]json.RawMessage `json:"functions"`
	Actions           map[string]json.RawMessage `json:"action_schemas"`
}

// Unsupported names the top-level kinds present in the schema that this tool
// has no witnesses for; a run refuses rather than skip them silently.
func (p *providerSchema) Unsupported() []string {
	var out []string
	kinds := map[string]int{"ephemeral resources": len(p.Ephemeral), "list resources": len(p.ListResources), "functions": len(p.Functions), "actions": len(p.Actions)}
	for _, kind := range sortedKeys(kinds) {
		if kinds[kind] > 0 {
			out = append(out, kind)
		}
	}
	return out
}

type typeSchema struct {
	Version int64  `json:"version"`
	Block   *block `json:"block"`
}

type block struct {
	Attributes map[string]*attribute `json:"attributes"`
	BlockTypes map[string]*struct {
		NestingMode string `json:"nesting_mode"`
		Block       *block `json:"block"`
		MinItems    int    `json:"min_items"`
	} `json:"block_types"`
}

type attribute struct {
	Type       json.RawMessage `json:"type"`
	NestedType *struct {
		Attributes  map[string]*attribute `json:"attributes"`
		NestingMode string                `json:"nesting_mode"`
	} `json:"nested_type"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Optional    bool   `json:"optional"`
	Computed    bool   `json:"computed"`
	Sensitive   bool   `json:"sensitive"`
}

// Node is one schema path.
type Node struct {
	Name        string
	Path        []string
	Required    bool
	Optional    bool // settable but not required
	Computed    bool
	Sensitive   bool
	Block       bool // an HCL block (block_types), not an attribute
	Description string
	Type        any              // decoded cty type, leaves only
	Nesting     string           // "" for a leaf; single | list | set | map
	Children    map[string]*Node // object members, when Nesting != ""
}

func (n *Node) Settable() bool { return n.Required || n.Optional }
func (n *Node) Dotted() string { return join(n.Path) }

// Root returns the schema as a single-nesting object node with no name.
func (s *typeSchema) Root() *Node {
	root := &Node{Nesting: "single", Required: true}
	root.Children = blockChildren(s.Block, nil)
	return root
}

func blockChildren(b *block, path []string) map[string]*Node {
	out := map[string]*Node{}
	if b == nil {
		return out
	}
	for name, a := range b.Attributes {
		out[name] = attrNode(name, a, path)
	}
	for name, bt := range b.BlockTypes {
		p := append(append([]string{}, path...), name)
		out[name] = &Node{Name: name, Path: p, Required: bt.MinItems > 0, Optional: bt.MinItems == 0, Block: true,
			Nesting: nesting(bt.NestingMode), Children: blockChildren(bt.Block, p)}
	}
	return out
}

func attrNode(name string, a *attribute, path []string) *Node {
	p := append(append([]string{}, path...), name)
	n := &Node{Name: name, Path: p, Required: a.Required, Optional: a.Optional, Computed: a.Computed, Sensitive: a.Sensitive, Description: a.Description}
	if a.NestedType != nil {
		n.Nesting = nesting(a.NestedType.NestingMode)
		n.Children = map[string]*Node{}
		for cn, ca := range a.NestedType.Attributes {
			n.Children[cn] = attrNode(cn, ca, p)
		}
		return n
	}
	_ = json.Unmarshal(a.Type, &n.Type) // terraform's own JSON; a type left nil panics in leafValues
	return n
}

func nesting(mode string) string {
	if mode == "group" {
		return "single"
	}
	return mode
}

// At returns the descendant at path, or nil.
func (n *Node) At(path []string) *Node {
	for _, seg := range path {
		if n == nil || n.Children == nil {
			return nil
		}
		n = n.Children[seg]
	}
	return n
}

func join(path []string) string {
	s := ""
	for i, p := range path {
		if i > 0 {
			s += "."
		}
		s += p
	}
	return s
}
