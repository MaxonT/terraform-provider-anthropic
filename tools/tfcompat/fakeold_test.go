// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// A fake OLD for the search: the provider's own validators, run in process
// by the framework, judge the witnesses the search writes, so that a search
// can be tested without terraform. It stands in only for what the search
// takes from terraform validate: which blocks are refused, in whose words,
// and on which line — the line of the deepest part of the refused path the
// file sets, as terraform reports an error about an attribute left out.

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type fakeOLD struct {
	t       *testing.T
	server  tfprotov6.ProviderServer
	schemas map[string]*tfprotov6.Schema // by witness file prefix: TYPE or data.TYPE
	roots   map[string]*Node
}

// newFakeOLD serves p in process and returns a corpus per resource and data
// source type, its schema read the way terraform providers schema -json
// would print it.
func newFakeOLD(t *testing.T, p provider.Provider) (*fakeOLD, []*TypeCorpus) {
	t.Helper()
	f := &fakeOLD{t: t, server: providerserver.NewProtocol6(p)(), schemas: map[string]*tfprotov6.Schema{}, roots: map[string]*Node{}}
	resp, err := f.server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		t.Fatalf("schema: %s: %s", d.Summary, d.Detail)
	}
	var types []*TypeCorpus
	add := func(kind string, schemas map[string]*tfprotov6.Schema) {
		for _, name := range sortedKeys(schemas) {
			var ts typeSchema
			if err := json.Unmarshal(mustJSON(map[string]any{"block": blockJSON(schemas[name].Block)}), &ts); err != nil {
				t.Fatal(err)
			}
			tc := &TypeCorpus{Kind: kind, Type: name, Root: ts.Root()}
			f.schemas[tc.Prefix()], f.roots[tc.Prefix()] = schemas[name], tc.Root
			types = append(types, tc)
		}
	}
	add("resource", resp.ResourceSchemas)
	add("data", resp.DataSourceSchemas)
	return f, types
}

func blockJSON(b *tfprotov6.SchemaBlock) map[string]any {
	attrs, blocks := map[string]any{}, map[string]any{}
	for _, a := range b.Attributes {
		attrs[a.Name] = attributeJSON(a)
	}
	for _, nb := range b.BlockTypes {
		blocks[nb.TypeName] = map[string]any{"nesting_mode": strings.ToLower(nb.Nesting.String()), "block": blockJSON(nb.Block), "min_items": nb.MinItems}
	}
	return map[string]any{"attributes": attrs, "block_types": blocks}
}

func attributeJSON(a *tfprotov6.SchemaAttribute) map[string]any {
	out := map[string]any{"description": a.Description, "required": a.Required, "optional": a.Optional, "computed": a.Computed, "sensitive": a.Sensitive}
	if a.NestedType == nil {
		out["type"] = a.Type
		return out
	}
	nested := map[string]any{}
	for _, na := range a.NestedType.Attributes {
		nested[na.Name] = attributeJSON(na)
	}
	out["nested_type"] = map[string]any{"attributes": nested, "nesting_mode": strings.ToLower(a.NestedType.Nesting.String())}
	return out
}

func (f *fakeOLD) mk(name string) (*workspace, error) {
	dir := filepath.Join(f.t.TempDir(), name)
	return &workspace{Dir: dir, Rejected: map[string][]Diag{}, Deps: map[string][]string{}}, os.MkdirAll(dir, 0o755)
}

// validate sets aside every witness file the provider refuses, as
// terraform validate would leave it.
func (f *fakeOLD) validate(ws *workspace) error {
	ctx := context.Background()
	entries, err := os.ReadDir(ws.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		stem, ok := strings.CutSuffix(e.Name(), ".tf")
		if !ok {
			continue
		}
		file := filepath.Join(ws.Dir, e.Name())
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		prefix := stem[:strings.LastIndex(stem, ".")]
		p := &parser{toks: lex(string(src)), lines: map[string]int{}}
		cfg := p.block(f.roots[prefix])
		schema := f.schemas[prefix]
		dv, err := tfprotov6.NewDynamicValue(schema.ValueType(), tfValue(schema.ValueType(), cfg))
		if err != nil {
			return fmt.Errorf("%s: %w", stem, err)
		}
		var diags []*tfprotov6.Diagnostic
		if strings.HasPrefix(prefix, "data.") {
			resp, err := f.server.ValidateDataResourceConfig(ctx, &tfprotov6.ValidateDataResourceConfigRequest{TypeName: strings.TrimPrefix(prefix, "data."), Config: &dv})
			if err != nil {
				return err
			}
			diags = resp.Diagnostics
		} else {
			resp, err := f.server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{TypeName: prefix, Config: &dv, ClientCapabilities: &tfprotov6.ValidateResourceConfigClientCapabilities{WriteOnlyAttributesAllowed: true}})
			if err != nil {
				return err
			}
			diags = resp.Diagnostics
		}
		for _, d := range diags {
			if d.Severity != tfprotov6.DiagnosticSeverityError {
				continue
			}
			diag := Diag{Severity: "error", Summary: d.Summary, Detail: d.Detail, Stage: "validate"}
			diag.Range = &struct {
				Filename string `json:"filename"`
				Start    struct {
					Line int `json:"line"`
				} `json:"start"`
			}{Filename: e.Name()}
			diag.Range.Start.Line = p.lineOf(d.Attribute)
			ws.Rejected[stem] = append(ws.Rejected[stem], diag)
		}
		if len(ws.Rejected[stem]) > 0 {
			if err := os.Rename(file, file+".rejected"); err != nil {
				return err
			}
		}
	}
	return nil
}

// tfValue is a parsed configuration value as the framework receives it.
func tfValue(typ tftypes.Type, v any) tftypes.Value {
	if v == nil {
		return tftypes.NewValue(typ, nil)
	}
	switch t := typ.(type) {
	case tftypes.Object:
		obj, _ := v.(map[string]any)
		vals := map[string]tftypes.Value{}
		for name, at := range t.AttributeTypes {
			vals[name] = tfValue(at, obj[name])
		}
		return tftypes.NewValue(typ, vals)
	case tftypes.List:
		var vals []tftypes.Value
		for _, e := range v.([]any) {
			vals = append(vals, tfValue(t.ElementType, e))
		}
		return tftypes.NewValue(typ, vals)
	case tftypes.Set:
		var vals []tftypes.Value
		for _, e := range v.([]any) {
			vals = append(vals, tfValue(t.ElementType, e))
		}
		return tftypes.NewValue(typ, vals)
	case tftypes.Map:
		vals := map[string]tftypes.Value{}
		for k, e := range v.(map[string]any) {
			vals[k] = tfValue(t.ElementType, e)
		}
		return tftypes.NewValue(typ, vals)
	}
	switch {
	case typ.Is(tftypes.Number):
		n, _, err := big.ParseFloat(fmt.Sprint(v), 10, 512, big.ToNearestEven)
		if err != nil {
			panic(err)
		}
		return tftypes.NewValue(typ, n)
	}
	return tftypes.NewValue(typ, v)
}

// A minimal reader for what Witness.HCL prints, noting the line each
// assignment and collection element starts on.

type token struct {
	kind byte // 'i' identifier, 's' string, 'n' number, or the punctuation itself
	text string
	line int
}

func lex(src string) []token {
	var out []token
	line := 1
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '#':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '"':
			j := i + 1
			for ; src[j] != '"'; j++ {
				if src[j] == '\\' {
					j++
				}
			}
			var s string
			if err := json.Unmarshal([]byte(src[i:j+1]), &s); err != nil {
				panic(err)
			}
			out = append(out, token{'s', strings.NewReplacer("$${", "${", "%%{", "%{").Replace(s), line})
			i = j + 1
		case strings.IndexByte("={}[],", c) >= 0:
			out = append(out, token{c, string(c), line})
			i++
		default:
			j := i
			for j < len(src) && strings.IndexByte(" \t\r\n={}[],#\"", src[j]) < 0 {
				j++
			}
			kind := byte('i')
			if c == '-' || c >= '0' && c <= '9' {
				kind = 'n'
			}
			out = append(out, token{kind, src[i:j], line})
			i = j
		}
	}
	return out
}

type parser struct {
	toks  []token
	at    int
	lines map[string]int // "a.b[0].c" -> the line its assignment or element starts on
}

func (p *parser) next() token { p.at++; return p.toks[p.at-1] }
func (p *parser) peek() token { return p.toks[p.at] }

func (p *parser) note(path string, line int) {
	if _, ok := p.lines[path]; !ok {
		p.lines[path] = line
	}
}

// block reads `resource "T" "N" { ... }` (or data) and returns its body.
func (p *parser) block(root *Node) map[string]any {
	p.next()
	for p.peek().kind == 's' {
		p.next()
	}
	p.next() // {
	return p.body(root, "")
}

func (p *parser) body(n *Node, path string) map[string]any {
	out := map[string]any{}
	for p.peek().kind != '}' {
		key := p.next()
		child := n.Children[key.text]
		here := key.text
		if path != "" {
			here = path + "." + key.text
		}
		p.note(here, key.line)
		if p.peek().kind == '=' {
			p.next()
			out[key.text] = p.value(child, here)
			continue
		}
		label := ""
		if p.peek().kind == 's' {
			label = p.next().text
		}
		p.next() // {
		switch child.Nesting {
		case "single":
			out[key.text] = p.body(child, here)
		case "map":
			m, _ := out[key.text].(map[string]any)
			if m == nil {
				m = map[string]any{}
			}
			m[label] = p.body(child, fmt.Sprintf("%s[%q]", here, label))
			out[key.text] = m
		default:
			l, _ := out[key.text].([]any)
			out[key.text] = append(l, p.body(child, fmt.Sprintf("%s[%d]", here, len(l))))
		}
	}
	p.next() // }
	return out
}

// value reads an expression; n is the schema node whose value it is, when it
// is one with members of its own.
func (p *parser) value(n *Node, path string) any {
	t := p.next()
	switch t.kind {
	case 's':
		return t.text
	case 'n':
		return json.Number(t.text)
	case 'i':
		switch t.text {
		case "true":
			return true
		case "false":
			return false
		}
		return nil
	case '[':
		out := []any{}
		for p.peek().kind != ']' {
			if p.peek().kind == ',' {
				p.next()
				continue
			}
			here := fmt.Sprintf("%s[%d]", path, len(out))
			p.note(here, p.peek().line)
			out = append(out, p.value(n, here))
		}
		p.next()
		return out
	case '{':
		out := map[string]any{}
		for p.peek().kind != '}' {
			key := p.next()
			p.next() // =
			if n != nil && n.Children != nil && !(n.Nesting == "map" && n.Children[key.text] == nil) {
				here := path + "." + key.text
				p.note(here, key.line)
				out[key.text] = p.value(n.Children[key.text], here)
				continue
			}
			here := fmt.Sprintf("%s[%q]", path, key.text)
			p.note(here, key.line)
			out[key.text] = p.value(n, here)
		}
		p.next()
		return out
	}
	panic(fmt.Sprintf("fake OLD: unexpected %q on line %d", t.text, t.line))
}

// lineOf is the line of the deepest part of path that the file sets.
func (p *parser) lineOf(path *tftypes.AttributePath) int {
	line, here := 0, ""
	if path == nil {
		return line
	}
	for _, step := range path.Steps() {
		switch s := step.(type) {
		case tftypes.AttributeName:
			if here == "" {
				here = string(s)
			} else {
				here += "." + string(s)
			}
		case tftypes.ElementKeyInt:
			here += "[" + strconv.FormatInt(int64(s), 10) + "]"
		case tftypes.ElementKeyString:
			here += fmt.Sprintf("[%q]", string(s))
		default:
			return line
		}
		l, ok := p.lines[here]
		if !ok {
			return line
		}
		line = l
	}
	return line
}
