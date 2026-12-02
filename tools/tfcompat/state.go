// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// State a user could have is never hand-made: it is what OLD itself planned to
// write for a config (the "after" of a create from nothing), with the leaves
// OLD could not know before apply filled in. Written in the v4 state format
// with only the fields terraform requires.

import (
	"encoding/json"
	"os"
	"strings"
)

type stateFile struct {
	addr      string
	instances map[string]stateResource // by address TYPE.NAME
	dropped   map[string]stateResource // set aside with their witnesses; Restore puts them back
}

type stateResource struct {
	Mode      string     `json:"mode"`
	Type      string     `json:"type"`
	Name      string     `json:"name"`
	Provider  string     `json:"provider"`
	Instances []instance `json:"instances"`
}

type instance struct {
	SchemaVersion int64 `json:"schema_version"`
	Attributes    any   `json:"attributes"`
	Sensitive     []any `json:"sensitive_attributes"`
}

func newState(addr string) *stateFile {
	return &stateFile{addr: addr, instances: map[string]stateResource{}, dropped: map[string]stateResource{}}
}

// Add records managed resource TYPE.NAME at schema version v, with the
// attribute values and the sensitivity marks OLD planned for it.
func (s *stateFile) Add(address string, version int64, attrs, sensitive any) {
	typ, name, _ := strings.Cut(address, ".")
	r := stateResource{Mode: "managed", Type: typ, Name: name, Provider: "provider[\"" + s.addr + "\"]"}
	r.Instances = []instance{{version, attrs, sensitivePaths(sensitive, nil)}}
	s.instances[address] = r
}

// sensitivePaths turns a plan's after_sensitive marks into the state file's
// list of attribute paths, so OLD is at rest on its own sensitive values.
func sensitivePaths(marks any, prefix []any) []any {
	out := []any{}
	switch m := marks.(type) {
	case bool:
		if m && len(prefix) > 0 {
			out = append(out, append([]any{}, prefix...))
		}
	case map[string]any:
		for _, k := range sortedKeys(m) {
			out = append(out, sensitivePaths(m[k], append(append([]any{}, prefix...), map[string]any{"type": "get_attr", "value": k}))...)
		}
	case []any:
		for i, v := range m {
			out = append(out, sensitivePaths(v, append(append([]any{}, prefix...), map[string]any{"type": "index", "value": map[string]any{"value": i, "type": "number"}}))...)
		}
	}
	return out
}

// Keep drops every instance whose witness file is no longer live.
func (s *stateFile) Keep(live map[string]bool) {
	for a, r := range s.instances {
		if !live[a] {
			s.dropped[a] = r
			delete(s.instances, a)
		}
	}
}

// Restore puts every dropped instance back.
func (s *stateFile) Restore() {
	for a, r := range s.dropped {
		s.instances[a] = r
		delete(s.dropped, a)
	}
}

func (s *stateFile) WriteFile(path string) error {
	doc := map[string]any{"version": 4, "serial": 1, "lineage": "tfcompat", "resources": []stateResource{}}
	rs := []stateResource{}
	for _, k := range sortedKeys(s.instances) {
		rs = append(rs, s.instances[k])
	}
	doc["resources"] = rs
	b, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// EncodeDynamic wraps, within fabricated state attributes, every
// dynamic-typed leaf's value the way the state file stores one: as
// {"value": v, "type": t} with the cty type inferred from the value's JSON
// shape, since without it terraform cannot know what type a dynamic value
// was. Everything else passes through untouched.
func encodeDynamic(attrs any, node *Node) any {
	if node == nil || attrs == nil {
		return attrs
	}
	if node.Children == nil {
		if t, _ := node.Type.(string); t == "dynamic" {
			return map[string]any{"value": attrs, "type": ctyType(attrs)}
		}
		return attrs
	}
	switch v := attrs.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range v {
			if node.Nesting == "map" && node.Children[k] == nil {
				out[k] = encodeDynamic(e, element(node))
			} else {
				out[k] = encodeDynamic(e, node.Children[k])
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = encodeDynamic(e, element(node))
		}
		return out
	}
	return attrs
}

// ctyType is the cty type, as state encodes one, of a JSON value's shape.
func ctyType(v any) any {
	switch x := v.(type) {
	case string:
		return "string"
	case bool:
		return "bool"
	case map[string]any:
		members := map[string]any{}
		for k, e := range x {
			members[k] = ctyType(e)
		}
		return []any{"object", members}
	case []any:
		elems := make([]any, len(x))
		for i, e := range x {
			elems[i] = ctyType(e)
		}
		return []any{"tuple", elems}
	case nil:
		return "string" // a null's type is unknowable and unchecked
	}
	return "number"
}

// element is the object node for one member of a collection-nested node.
func element(n *Node) *Node {
	if n == nil {
		return nil
	}
	e := *n
	e.Nesting = "single"
	return &e
}

// settle fills the unknown leaves of a planned value so the result is a state
// at rest: where the plan says a leaf is unknown, use fill(node) — and null
// where there is no schema node to type it by.
func settle(after, unknown any, node *Node, inMap bool, fill func(*Node) any) any {
	switch u := unknown.(type) {
	case bool:
		if !u {
			return after
		}
		if node == nil {
			return nil
		}
		return fill(node)
	case map[string]any:
		obj, _ := after.(map[string]any)
		out := map[string]any{}
		for k, v := range obj {
			out[k] = v
		}
		for k, uk := range u {
			var child *Node
			if inMap {
				child = element(node)
			} else if node != nil && node.Children != nil {
				child = node.Children[k]
			}
			out[k] = settle(obj[k], uk, child, child != nil && child.Nesting == "map", fill)
		}
		return out
	case []any:
		arr, _ := after.([]any)
		out := make([]any, len(u))
		for i := range u {
			var elem any
			if i < len(arr) {
				elem = arr[i]
			}
			out[i] = settle(elem, u[i], element(node), false, fill)
		}
		return out
	}
	return after
}
