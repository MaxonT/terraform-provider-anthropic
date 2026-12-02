// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// Witnesses are written in terraform's native syntax, not JSON: the JSON
// syntax decides block-versus-argument from the schema, so a block that
// became a nested attribute (or back) reads the same either way and the break
// every native-syntax user would hit stays invisible.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var ident = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_-]*$")

// Lines maps a line of a rendered file to the schema path whose assignment
// starts on it. Terraform reports where in a file an error is; within a
// witness that changes several paths at once, the line says which one.
type lines map[int]string

// printer renders HCL and notes the line every schema path's assignment starts on.
type printer struct {
	b     strings.Builder
	line  int // the line the next write lands on
	lines lines
}

func newPrinter(startLine int) *printer {
	return &printer{line: startLine, lines: lines{}}
}

func (p *printer) write(s string) {
	p.b.WriteString(s)
	p.line += strings.Count(s, "\n")
}

func (p *printer) body(node *Node, cfg map[string]any, indent, path string) {
	for _, k := range sortedKeys(cfg) {
		v := cfg[k]
		if v == nil {
			continue
		}
		var child *Node
		if node != nil {
			child = node.Children[k]
		}
		here := dot(path, k)
		if child != nil && child.Block {
			labelled := map[string]any{"": v}
			if arr, ok := v.([]any); ok {
				labelled = map[string]any{}
				for i, e := range arr {
					labelled[fmt.Sprintf("%04d", i)] = e
				}
			} else if child.Nesting == "map" {
				labelled, _ = v.(map[string]any)
			}
			for _, l := range sortedKeys(labelled) {
				label := ""
				if child.Nesting == "map" {
					label = fmt.Sprintf(" %q", l)
				}
				obj, _ := labelled[l].(map[string]any)
				start := p.line
				p.write(fmt.Sprintf("%s%s%s {\n", indent, k, label))
				p.body(child, obj, indent+"  ", here)
				p.write(indent + "}\n")
				p.span(start, here)
			}
			continue
		}
		start := p.line
		p.write(fmt.Sprintf("%s%s = ", indent, k))
		p.literal(v, indent, here, child)
		p.write("\n")
		p.span(start, here)
	}
}

// span notes path for every line from start to here that nothing more
// specific claimed: a leaf printed over several lines is that leaf on each of
// them, and the line between two elements of a collection is the collection.
func (p *printer) span(start int, path string) {
	for l := start; l < p.line; l++ {
		if _, taken := p.lines[l]; !taken {
			p.lines[l] = path
		}
	}
}

// Literal prints a value as an HCL expression with no interpolation.
func literal(v any, indent string) string {
	p := newPrinter(1)
	p.literal(v, indent, "", nil)
	return p.b.String()
}

// literal prints v; under a nested-object node its members are schema paths
// of their own, one per line, and are noted as such.
func (p *printer) literal(v any, indent, path string, node *Node) {
	switch x := v.(type) {
	case nil:
		p.write("null")
	case string:
		q, _ := json.Marshal(x)
		p.write(strings.NewReplacer("${", "$${", "%{", "%%{").Replace(string(q)))
	case bool:
		p.write(fmt.Sprint(x))
	case float64: // plain decimal always: a value unmarshalled from JSON is a float64 and must print as the integer it was written as did
		p.write(strconv.FormatFloat(x, 'f', -1, 64))
	case int, int64, json.Number:
		p.write(fmt.Sprint(x))
	case []any:
		p.write("[")
		for i, e := range x {
			if i > 0 {
				p.write(", ")
			}
			p.literal(e, indent, path, node)
		}
		p.write("]")
	case map[string]any:
		if len(x) == 0 {
			p.write("{}")
			return
		}
		p.write("{\n")
		for _, k := range sortedKeys(x) {
			key := k
			if !ident.MatchString(k) {
				q, _ := json.Marshal(k)
				key = string(q)
			}
			var child *Node
			here := path
			if node != nil && node.Children != nil {
				if node.Nesting == "map" && node.Children[k] == nil {
					child = node // a map of objects: the key is an element, its value has the node's members
				} else {
					child, here = node.Children[k], dot(path, k)
				}
			}
			start := p.line
			p.write(fmt.Sprintf("%s  %s = ", indent, key))
			p.literal(x[k], indent+"  ", here, child)
			p.write("\n")
			if child != nil {
				p.span(start, here)
			}
		}
		p.write(indent + "}")
	default:
		panic(fmt.Sprintf("tfcompat: cannot print %T", v))
	}
}
