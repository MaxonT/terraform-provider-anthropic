// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// The witness corpus is searched for, not written down: candidate configs are
// proposed from OLD's schema alone and OLD itself decides which are real. An
// accepted config is kept when it is the first to set some path (Covers), the
// first to leave an optional path out under a present parent (Absent — the
// shape that notices it becoming required), or the first to hold a leaf at
// some dictionary value (Values); between them every settable path ends up
// set, absent and valued wherever OLD admits it. What the search could not
// reach is reported by name with OLD's reason, never hidden.

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Witness is one resource, data or provider block. A configuration OLD
// accepted in the search stands on its own; every other witness is such a
// configuration, its Base, changed by Deltas — and one with several deltas is
// a composite, which can be taken apart again delta by delta.
type Witness struct {
	Kind   string // resource | data | provider
	Type   string // resource/data type, or the provider's local name
	Name   string
	Config map[string]any
	Via    string  `json:",omitempty"` // for a resource/data block: the aliased provider block it is configured through, if any
	Base   string  `json:",omitempty"` // name of the accepted configuration this one varies
	Deltas []Delta `json:",omitempty"` // how it varies it
}

// Delta is one way a witness differs from its base: a path set to a value, a
// path removed, or — in the state the witness is planned over, not in its
// configuration — a computed path held at a typed value instead of null.
type Delta struct {
	Path   string `json:"path"`
	Value  any    `json:"value,omitempty"`
	Absent bool   `json:"absent,omitempty"`
	Held   bool   `json:"held,omitempty"`
}

func (d Delta) String() string {
	switch {
	case d.Absent:
		return "− " + d.Path
	case d.Held:
		return d.Path + " held in state"
	case d.Value != nil:
		v := strings.ReplaceAll(literal(d.Value, ""), "\n", " ")
		if len(v) > 48 {
			v = v[:45] + "…"
		}
		return d.Path + " = " + v
	}
	return d.Path
}

// Label says in a line what the witness is: its base and what it changes.
func (w Witness) Label() string {
	if len(w.Deltas) == 0 {
		return ""
	}
	parts := make([]string, 0, 4)
	for i, d := range w.Deltas {
		if i == 3 {
			parts = append(parts, fmt.Sprintf("… %d more", len(w.Deltas)-3))
			break
		}
		parts = append(parts, d.String())
	}
	label := strings.Join(parts, "; ")
	if w.Base != "" {
		label = w.Base + ": " + label
	}
	return label
}

// File is the witness's file stem and, for resources and data sources, its
// terraform address.
func (w Witness) File() string {
	switch w.Kind {
	case "data":
		return "data." + w.Type + "." + w.Name
	case "provider":
		return "provider." + w.Name
	}
	return w.Type + "." + w.Name
}

// HCL renders the block, headed by a comment saying what it is when it is a
// variation, and reports the line each schema path's assignment starts on.
// Provider witnesses other than "min" carry an alias so that several can sit
// in one workspace; "min" is the default configuration every resource in the
// workspace uses.
func (w Witness) HCL(root *Node) (string, lines) {
	p := newPrinter(1)
	if label := w.Label(); label != "" {
		p.write("# " + strings.ReplaceAll(label, "\n", " ") + "\n")
	}
	switch w.Kind {
	case "provider":
		p.write(fmt.Sprintf("provider %q {\n", w.Type))
		if w.Name != "min" {
			p.write(fmt.Sprintf("  alias = %q\n", w.Name))
		}
	case "data":
		p.write(fmt.Sprintf("data %q %q {\n", w.Type, w.Name))
	default:
		p.write(fmt.Sprintf("resource %q %q {\n", w.Type, w.Name))
	}
	if w.Via != "" {
		p.write("  provider = " + w.Via + "\n")
	}
	p.body(root, w.Config, "  ", "")
	p.write("}\n")
	return p.b.String(), p.lines
}

// TypeCorpus is what the search learned about one provider, resource or data source type.
type TypeCorpus struct {
	Kind    string
	Type    string
	Version int64
	Root    *Node
	// Companion, for the provider type, is an accepted resource or data
	// witness to configure through each proposed provider block: terraform
	// never decodes or validates a provider configuration nothing uses.
	Companion    *Witness
	CompRoot     *Node
	Accepted     []Witness
	Unplanned    []Witness           `json:",omitempty"` // configurations OLD validates but refuses to plan: given to NEW at validate only, and not used to cover any path
	Heard        map[string][]string // settable leaf -> values OLD's own words about it proposed, rendered
	Lone         map[string]string   // optional leaf -> accepted config that is its covering config with it alone removed
	Covers       map[string]string   // settable path -> name of the first accepted witness setting it
	Absent       map[string]string   // optional path -> name of an accepted witness with its parent present and it absent
	Values       map[string][]any    // settable leaf -> the dictionary values OLD accepted for it, first first
	Tried        map[string][]string // path (or "-path" for absence) -> a sample of why OLD said no
	Unexercised  []string            // settable paths set in no accepted config
	NeverAbsent  []string            // optional paths no accepted config leaves out under a present parent, though it was proposed
	Unvaried     []string            // settable leaves OLD accepted one ordinary value for, and refused no other: no further value was tried
	Required     map[string]string   // optional paths OLD refuses to have absent -> its first reason: required in all but schema
	PlanOnly     map[string]string   // optional paths OLD validates a configuration without but will not plan one without -> its first reason
	Seeds        []map[string]any    `json:"-"` // configurations to try once the search runs dry
	SeedsRefused []string            // seeds OLD refused for a reason other than lacking a setting, with that reason
}

// uses returns, for an aliased provider witness, the companion block that is
// configured through it (nil otherwise), and the companion's schema root.
func (tc *TypeCorpus) uses(w Witness) (*Witness, *Node) {
	if w.Kind != "provider" || w.Name == "min" || tc.Companion == nil {
		return nil, nil
	}
	u := *tc.Companion
	u.Name, u.Via = "uses_"+w.Name, tc.Type+"."+w.Name
	return &u, tc.CompRoot
}

// config is the accepted configuration of that name.
func (tc *TypeCorpus) config(name string) map[string]any {
	for _, w := range tc.Accepted {
		if w.Name == name {
			return w.Config
		}
	}
	return nil
}

func (tc *TypeCorpus) witness(name string, cfg map[string]any) Witness {
	return Witness{Kind: tc.Kind, Type: tc.Type, Name: name, Config: cfg}
}

// vary builds the witness that is base changed by deltas: values set or
// removed in the configuration; held deltas leave it as it is (they are
// about the state it will be planned over).
func (tc *TypeCorpus) vary(name string, base Witness, deltas ...Delta) Witness {
	cfg := base.Config
	for _, d := range deltas {
		switch {
		case d.Held:
		case d.Absent:
			cfg = setAt(tc.Root, cfg, strings.Split(d.Path, "."), nil)
		case d.Value == nil:
			panic("tfcompat: a delta that sets nothing: " + d.Path)
		default:
			cfg = setAt(tc.Root, cfg, strings.Split(d.Path, "."), d.Value)
		}
	}
	return Witness{Kind: tc.Kind, Type: tc.Type, Name: name, Config: cfg, Base: base.Name, Deltas: deltas}
}

// Prefix is how the type is written in reports: TYPE, data.TYPE or provider.
func (tc *TypeCorpus) Prefix() string {
	p := tc.witness("", nil).File()
	return p[:len(p)-1]
}

// settable lists the paths a user can set: settable nodes under settable ancestors.
func settable(root *Node) []*Node {
	var out []*Node
	var rec func(*Node)
	rec = func(n *Node) {
		for _, k := range sortedKeys(n.Children) {
			if c := n.Children[k]; c.Settable() {
				out = append(out, c)
				rec(c)
			}
		}
	}
	rec(root)
	return out
}

// The bounds below set how far the search reaches; each is generous for the
// trees seen so far, and a path they cut off is reported uncovered, not hidden.
const (
	searchRounds    = 12 // frontier expansions; depth of the deepest settable path, plus packs coming apart and OLD's words coming back
	rootVariants    = 64 // starting configs per type
	growVariants    = 24 // candidate values per uncovered child per round
	armVariants     = 4  // variants tried per optional object member inside one object
	reshapeVariants = 64 // configurations proposed per type per round in answer to OLD refusing objects as written
	maxDepth        = 7  // nesting depth below which objects are proposed in full rather than minimally (but see shapesOf)
	leafStrings     = 32 // dictionary strings kept per leaf: enough for any enum met, bounded against a chatty description
	triedKept       = 3  // rejection reasons remembered per uncovered path
	heardKept       = 16 // values taken from OLD's own words, per leaf
	longString      = 4097
	manyElements    = 65
	bigNumber       = 9007199254740992 // 2^53: exact as an Int64, a Float64 and a Number alike
)

// candidate is a configuration proposed to OLD: an accepted one (or, at the
// start, nothing) varied by a delta — a path newly set, a leaf at a further
// value, or a path removed under a present parent.
type candidate struct {
	tc   *TypeCorpus
	w    Witness
	alt  bool   // proposes a further value of a leaf already covered
	seed bool   // given to the search, and kept if OLD accepts it, whatever it covers
	goal string // the path a shape was proposed to set ("" = the type itself), kept by the shapes that answer its refusal
}

func propose(tc *TypeCorpus, base string, cfg map[string]any, d ...Delta) candidate {
	c := candidate{tc: tc, w: Witness{Kind: tc.Kind, Type: tc.Type, Config: cfg, Base: base, Deltas: d}}
	c.goal = c.target()
	return c
}

// target is the path the candidate was proposed for ("" = the type itself),
// value the further leaf value it proposes, if that is what it does.
func (c candidate) target() string {
	if len(c.w.Deltas) == 0 {
		return ""
	}
	return c.w.Deltas[0].Path
}

func (c candidate) value() any {
	if !c.alt {
		return nil
	}
	return c.delta().Value
}
func (c candidate) absent() bool { return c.delta().Absent }

func (c candidate) delta() Delta {
	if len(c.w.Deltas) == 0 {
		return Delta{}
	}
	return c.w.Deltas[0]
}

// overheard harvests each of OLD's errors about this candidate for the leaf
// it is about — the one on the error's line, or, for a candidate of a single
// delta, its target — and proposes what it learns on the candidate's own
// base where it has one (a configuration OLD accepted, so one learned value
// stands alone in it) and on this very configuration with the leaf replaced,
// repairing it refusal by refusal: the words may hold only in the shape that
// drew them (a leaf inside one arm of a choice, whose base still carries
// another arm). A leaf no dictionary word fits is covered this way or not at
// all.
func (c candidate) overheard(diags []Diag, pack func(*TypeCorpus, string, map[string]any, []Delta, bool)) {
	w := c.w
	_, lines := w.HCL(c.tc.Root)
	onto, ontoBase := c.w.Config, c.w.Base
	here := map[string]any(nil) // this configuration too, when the base is another one
	if base := c.tc.config(c.w.Base); base != nil {
		onto = base
		if !c.absent() {
			here = c.w.Config // a refused removal teaches values for the base only: with the leaf gone there is no shape of its own to repair
		}
	} else {
		ontoBase = ""
	}
	for _, d := range diags {
		if d.Severity == Masked {
			continue
		}
		path := ""
		if d.Range != nil {
			path = lines[d.Range.Start.Line]
		}
		if path == "" && len(c.w.Deltas) == 1 {
			path = c.w.Deltas[0].Path
		}
		n := c.tc.Root.At(strings.Split(path, "."))
		if path == "" || n == nil || n.Children != nil || !n.Settable() {
			continue
		}
		for _, v := range harvest(n, d.String(), valueAt(c.tc.Root, c.w.Config, n.Path)) {
			key := string(mustJSON(v))
			heard := holdsRendered(c.tc.Heard[path], key)
			if !heard && len(c.tc.Heard[path]) < heardKept {
				c.tc.Heard[path] = insertSorted(c.tc.Heard[path], key)
				heard = true
				pack(c.tc, ontoBase, onto, []Delta{{Path: path, Value: v}}, false)
			}
			if heard && here != nil { // a kept value, in the shape that drew the words; pack drops a configuration already asked
				// No base name: this configuration is not the accepted one the
				// name stands for, so the candidate must read as the leaf set
				// in an unnamed configuration — never as the base plus deltas,
				// which would take it apart on the wrong arm, and never as the
				// refused candidate's own deltas, which may be a removal.
				pack(c.tc, "", here, []Delta{{Path: path, Value: v}}, false)
			}
		}
	}
}

// reshaped answers OLD's refusal of an object as written, which no leaf
// value repairs: a member it needs left out (one optional member required
// when the object is set), or an element in none of its arms. Each object an
// error's line names is proposed in its other shapes, rank by rank and all at
// once — each at its k-th other shape while it has one, else at its first —
// so that a configuration refused for several objects can be repaired in one
// round. An object inside another refused one is replaced with it.
func (c candidate) reshaped(diags []Diag) []candidate {
	_, lines := c.w.HCL(c.tc.Root)
	var refused []*Node
	for _, d := range diags {
		if d.Severity == Masked || d.Range == nil {
			continue
		}
		if n := c.tc.Root.At(strings.Split(lines[d.Range.Start.Line], ".")); n != nil && n.Children != nil && n.Settable() {
			refused = append(refused, n)
		}
	}
	sort.SliceStable(refused, func(i, j int) bool { return len(refused[i].Path) < len(refused[j].Path) })
	var objs []*Node
	var shapes [][]any
	for _, n := range refused {
		inside := false
		for _, o := range objs {
			inside = inside || strings.HasPrefix(n.Dotted()+".", o.Dotted()+".")
		}
		if inside {
			continue
		}
		cur := string(mustJSON(valueAt(c.tc.Root, c.w.Config, n.Path)))
		var others []any
		for _, v := range shapesOf(n) {
			if string(mustJSON(v)) != cur {
				others = append(others, v)
			}
		}
		if len(others) > 0 {
			objs, shapes = append(objs, n), append(shapes, others)
		}
	}
	var out []candidate
	for k := 0; len(objs) > 0; k++ {
		cfg, deltas, more := c.w.Config, []Delta(nil), false
		for i, n := range objs {
			v := shapes[i][0]
			if k < len(shapes[i]) {
				v, more = shapes[i][k], true
			}
			cfg = setAt(c.tc.Root, cfg, n.Path, v)
			deltas = append(deltas, Delta{Path: n.Dotted(), Value: v})
		}
		if !more {
			break
		}
		r := propose(c.tc, "", cfg, deltas...)
		r.goal = c.goal
		out = append(out, r)
	}
	return out
}

// tried is the key under which OLD's reasons for rejecting a candidate are kept.
func (c candidate) tried() string {
	if c.absent() {
		return "-" + c.target()
	}
	return c.target()
}

// Search runs the frontier search for the given types against OLD and fills
// in each TypeCorpus, replacing what an earlier search of the type found. mk makes
// a fresh workspace served by OLD; accept runs it and leaves OLD's rejections in
// the workspace. A type's seeds join once the search has run dry, so that they
// take no credit from a shape it finds itself.
func search(types []*TypeCorpus, mk func(name string) (*workspace, error), accept func(*workspace) error) (rounds int, err error) {
	var frontier []candidate
	seeded := false
	seen := map[string]bool{} // every config ever proposed, so none is run twice
	ran := map[string]bool{}  // every config ever put to OLD; a proposal the frontier dropped is not among them
	for _, tc := range types {
		tc.Covers, tc.Absent, tc.Values, tc.Tried, tc.Required, tc.Heard, tc.Lone = map[string]string{}, map[string]string{}, map[string][]any{}, map[string][]string{}, map[string]string{}, map[string][]string{}, map[string]string{}
		tc.PlanOnly = map[string]string{}
		tc.Accepted, tc.Unplanned, tc.Unexercised, tc.NeverAbsent, tc.SeedsRefused = nil, nil, nil, nil, nil
		for _, v := range variants(tc.Root, 0, rootVariants) {
			seen[tc.Prefix()+string(mustJSON(v))] = true
			frontier = append(frontier, propose(tc, "", v))
		}
	}
	why := map[string]string{} // rejected config -> OLD's reason, so a later target proposing it again inherits the answer
	for rounds = 0; len(frontier) > 0 && rounds < searchRounds; rounds++ {
		kind := types[0].Kind
		ws, err := mk(fmt.Sprintf("search-%s-%d", kind, rounds))
		if err != nil {
			return rounds, err
		}
		files := make([]string, len(frontier))
		for i, c := range frontier {
			w := c.w
			w.Name = fmt.Sprintf("c%d", i)
			files[i] = w.File()
			ran[c.tc.Prefix()+string(mustJSON(c.w.Config))] = true
			if err := ws.WriteWitness(w, c.tc.Root); err != nil {
				return rounds, err
			}
			if u, root := c.tc.uses(w); u != nil {
				if err := ws.WriteWitness(*u, root); err != nil {
					return rounds, err
				}
				ws.Deps[w.File()] = append(ws.Deps[w.File()], u.File())
				ws.Deps[u.File()] = append(ws.Deps[u.File()], w.File())
			}
		}
		if err := accept(ws); err != nil {
			return rounds, err
		}
		for _, whole := range []string{Crashed, Wholesale} {
			if diags, bad := ws.Rejected[whole]; bad {
				return rounds, fmt.Errorf("OLD could not validate search round %d as a whole (%s): %v", rounds, whole, diags)
			}
		}
		live := ws.Live()
		var next []candidate
		queued := map[string]bool{} // configs already in next
		pack := func(tc *TypeCorpus, baseName string, base map[string]any, deltas []Delta, fresh bool) {
			cfg := base
			for _, d := range deltas {
				cfg = setAt(tc.Root, cfg, strings.Split(d.Path, "."), d.Value)
			}
			// A fresh pack runs even when its config was proposed before for
			// some shape: the shapes' frontier drops what covers nothing new,
			// and the values must not be lost with it. Re-proposals from a
			// refused pack, by contrast, stop at anything OLD has already
			// answered, or a sweep could circle — but a config the frontier
			// dropped unasked is no answer.
			if key := tc.Prefix() + string(mustJSON(cfg)); fresh || !ran[key] && !queued[key] {
				seen[key], queued[key] = true, true
				next = append(next, candidate{tc: tc, w: Witness{Kind: tc.Kind, Type: tc.Type, Config: cfg, Base: baseName, Deltas: deltas}, alt: true})
			} else if reason, ok := why[key]; ok && len(deltas) == 1 && len(tc.Tried[deltas[0].Path]) < triedKept {
				tc.Tried[deltas[0].Path] = append(tc.Tried[deltas[0].Path], reason) // OLD has answered this config: the value was refused
			}
		}
		// Shapes OLD refused are answered once the round's acceptances are in.
		var refused []int
		for i, c := range frontier { // proposal order: the sparsest candidates come first
			addr := files[i]
			if !live[addr] {
				reason := ws.Rejected[addr][0].String()
				key := c.tc.Prefix() + string(mustJSON(c.w.Config))
				// A user can have a configuration OLD validates but will not plan,
				// for an imported resource, say, so NEW must still validate it.
				if _, said := why[key]; !said && c.tc.Kind == "resource" && ws.Rejected[addr][0].Stage == "plan" {
					c.tc.Unplanned = append(c.tc.Unplanned, c.tc.witness(fmt.Sprintf("v%d", len(c.tc.Unplanned)), c.w.Config))
				}
				why[key] = reason
				// A seed may name what OLD does not have yet: seeds are read from
				// the side a change adds them on.
				if c.seed && !strings.Contains(reason, "is not expected here") {
					c.tc.SeedsRefused = append(c.tc.SeedsRefused, fmt.Sprintf("%s: %s", mustJSON(c.w.Config), reason))
				}
				c.overheard(ws.Rejected[addr], pack) // OLD's words about a leaf name its limits: its literals become the leaf's candidate values
				if !c.alt && !c.absent() {
					refused = append(refused, i)
				}
				if !c.alt || len(c.w.Deltas) == 1 {
					if len(c.tc.Tried[c.tried()]) < triedKept {
						c.tc.Tried[c.tried()] = append(c.tc.Tried[c.tried()], reason)
					}
					continue
				}
				// A pack of leaf values OLD refused: the leaves its errors point
				// at are asked alone next round, the remainder again together.
				w := c.w
				w.Name = strings.TrimPrefix(addr, c.tc.Prefix()+".")
				named, swept := objection(w, c.tc.Root, ws.Rejected[addr], nil, nil)
				var rest []Delta
				base := c.tc.config(c.w.Base) // what the pack varied
				for j, d := range c.w.Deltas {
					switch says := named[j]; {
					case len(says) > 0: // refused by name: that is the answer, recorded like any single refusal
						if len(c.tc.Tried[d.Path]) < triedKept {
							c.tc.Tried[d.Path] = append(c.tc.Tried[d.Path], says[0].String())
						}
					case swept[j]: // its verdict was hidden: asked alone
						pack(c.tc, c.w.Base, base, []Delta{d}, false)
					default:
						rest = append(rest, d)
					}
				}
				if len(rest) > 0 && len(rest) < len(c.w.Deltas) {
					pack(c.tc, c.w.Base, base, rest, false)
				}
				continue
			}
			// An accepted config is kept only if it credits something no earlier
			// one did: a path set, a path absent under a present parent, or a
			// leaf value. Dense shapes come first, so sparser repeats drop out.
			name, credits, mark := fmt.Sprintf("w%d", len(c.tc.Accepted)), c.seed, len(next)
			if len(c.tc.Accepted) == 0 {
				name = "min"
			}
			// A covering config with one optional leaf taken back out is kept
			// for its own sake: it is the only shape in which a rule NEW adds
			// between that leaf and a sibling (one requiring the other) shows.
			if p := c.target(); c.absent() && len(c.w.Deltas) == 1 && c.tc.Lone[p] == "" && c.w.Base == c.tc.Covers[p] {
				c.tc.Lone[p], credits = name, true
			}

			// Everything this config sets is now covered, and every optional path
			// it leaves out under a present parent is covered absent — the shape
			// that notices the path becoming required. An optional path it sets
			// that nothing has yet left out is proposed deleted. A newly covered
			// leaf is proposed at each of its other dictionary values; a newly
			// covered object has each of its children proposed.
			for _, n := range settable(c.tc.Root) {
				p := n.Dotted()
				if _, done := c.tc.Absent[p]; done || !n.Optional || present(c.tc.Root, c.w.Config, n.Path[:len(n.Path)-1]) == nil {
					continue
				}
				if present(c.tc.Root, c.w.Config, n.Path) == nil {
					c.tc.Absent[p], credits = name, true
					continue
				}
				del := propose(c.tc, name, deleteAt(c.tc.Root, c.w.Config, n.Path), Delta{Path: p, Absent: true})
				if key := c.tc.Prefix() + string(mustJSON(del.w.Config)); !seen[key] {
					seen[key] = true
					next = append(next, del)
				} else if reason, ok := why[key]; ok && len(c.tc.Tried[del.tried()]) < triedKept {
					c.tc.Tried[del.tried()] = append(c.tc.Tried[del.tried()], reason)
				}
			}
			// A collection of nested objects at a new element count is a value too.
			for _, n := range settable(c.tc.Root) {
				if n.Children == nil || n.Nesting == "single" {
					continue
				}
				if parent, ok := present(c.tc.Root, c.w.Config, n.Path[:len(n.Path)-1]).(map[string]any); ok && parent[n.Name] != nil {
					card := fmt.Sprint("elements:", collectionLen(parent[n.Name]))
					known := false
					for _, had := range c.tc.Values[n.Dotted()] {
						known = known || had == card
					}
					if !known {
						c.tc.Values[n.Dotted()], credits = append(c.tc.Values[n.Dotted()], card), true
					}
				}
			}
			// k -> every leaf this config is first to set, at its k-th further
			// value; and apart, at its k-th probe — so that the probes, refused
			// by design wherever a leaf is constrained, lengthen no pack train.
			var packs, edges [][]Delta
			rank := func(ps *[][]Delta, p string, cur any, vs []any) {
				k := 0
				for _, alt := range vs {
					if string(mustJSON(alt)) != string(mustJSON(cur)) {
						for len(*ps) <= k {
							*ps = append(*ps, nil)
						}
						(*ps)[k] = append((*ps)[k], Delta{Path: p, Value: alt})
						k++
					}
				}
			}
			for _, n := range append([]*Node{c.tc.Root}, settable(c.tc.Root)...) {
				p := n.Dotted()
				v := present(c.tc.Root, c.w.Config, n.Path)
				if _, done := c.tc.Covers[p]; done || v == nil {
					continue
				}
				c.tc.Covers[p], credits = name, true
				if n.Children == nil {
					c.tc.Values[p] = []any{v}
					rank(&packs, p, v, alternates(c.tc, n))
					rank(&edges, p, v, probes(n))
					continue
				}
				for _, k := range sortedKeys(n.Children) {
					child := n.Children[k]
					if _, done := c.tc.Covers[child.Dotted()]; done || !child.Settable() {
						continue
					}
					for _, cfg := range grow(c.tc.Root, c.w.Config, child) {
						key := c.tc.Prefix() + string(mustJSON(cfg))
						if !seen[key] {
							seen[key] = true
							next = append(next, propose(c.tc, name, cfg, Delta{Path: child.Dotted(), Value: valueAt(c.tc.Root, cfg, child.Path)}))
						} else if reason, ok := why[key]; ok && len(c.tc.Tried[child.Dotted()]) < triedKept {
							c.tc.Tried[child.Dotted()] = append(c.tc.Tried[child.Dotted()], reason)
						}
					}
				}
			}
			// Each optional leaf this config is first to cover is proposed
			// removed from it alone.
			for _, n := range settable(c.tc.Root) {
				p := n.Dotted()
				if !n.Optional || c.tc.Covers[p] != name || c.tc.Lone[p] != "" {
					continue
				}
				del := propose(c.tc, name, deleteAt(c.tc.Root, c.w.Config, n.Path), Delta{Path: p, Absent: true})
				if key := c.tc.Prefix() + string(mustJSON(del.w.Config)); !seen[key] {
					seen[key] = true
					next = append(next, del)
				}
			}
			// Any leaf this config holds at a value not yet seen accepted is a
			// value credited — whether it came as a pack of further values, or
			// as a shape that happened to carry one.
			for _, n := range settable(c.tc.Root) {
				p := n.Dotted()
				if _, covered := c.tc.Covers[p]; !covered || n.Children != nil {
					continue
				}
				if v := present(c.tc.Root, c.w.Config, n.Path); v != nil && !holds(c.tc.Values[p], v) {
					c.tc.Values[p], credits = append(c.tc.Values[p], v), true
				}
			}
			// The further values ride together, one candidate per rank: every
			// newly covered leaf at its k-th other value. OLD's errors carry the
			// line of the leaf they are about, so a refused pack comes apart
			// into what was refused and what merely rode along.
			for _, deltas := range append(packs, edges...) {
				pack(c.tc, name, c.w.Config, deltas, true)
			}
			if credits || len(c.tc.Accepted) == 0 {
				kept := c.tc.witness(name, c.w.Config)
				if c.alt || c.absent() { // a pack of values or a lone removal stays a variation of its base, so a side that objects to part of it can be asked the rest
					kept.Base, kept.Deltas = c.w.Base, c.w.Deltas
				}
				c.tc.Accepted = append(c.tc.Accepted, kept)
			} else {
				for i := mark; i < len(next); i++ { // it is not kept, so what it proposed varies an unnamed config
					next[i].w.Base = ""
				}
			}
		}
		// A refused shape whose goal no shape reached this round has its
		// refused objects proposed in their other shapes.
		reshapes := map[*TypeCorpus]int{}
		for _, i := range refused {
			c := frontier[i]
			if _, done := c.tc.Covers[c.goal]; done {
				continue
			}
			for _, r := range c.reshaped(ws.Rejected[files[i]]) {
				if key := c.tc.Prefix() + string(mustJSON(r.w.Config)); !seen[key] && reshapes[c.tc] < reshapeVariants {
					seen[key] = true
					reshapes[c.tc]++
					next = append(next, r)
				}
			}
		}
		// A candidate is still worth running if it sets anything not yet covered —
		// whatever it was first proposed for — or carries an untried leaf value.
		frontier = frontier[:0]
		for _, c := range next {
			if _, done := c.tc.Absent[c.target()]; c.value() != nil || c.absent() && (!done || c.tc.Lone[c.target()] == "" && c.w.Base == c.tc.Covers[c.target()]) {
				frontier = append(frontier, c)
				continue
			}
			if c.absent() {
				continue
			}
			for _, n := range settable(c.tc.Root) {
				if _, done := c.tc.Covers[n.Dotted()]; !done && present(c.tc.Root, c.w.Config, n.Path) != nil {
					frontier = append(frontier, c)
					break
				}
			}
		}
		if len(frontier) == 0 && !seeded {
			seeded = true
			for _, tc := range types {
				for _, config := range tc.Seeds {
					if key := tc.Prefix() + string(mustJSON(config)); !seen[key] {
						seen[key] = true
						c := propose(tc, "", clone(config))
						c.seed = true
						frontier = append(frontier, c)
					}
				}
			}
		}
	}
	for _, tc := range types {
		tc.Unvaried = unvaried(tc)
		// A leaf's accepted values are kept in dictionary order after the
		// first, whatever order refusals and re-proposals got them accepted
		// in: the earliest are the most user-like, and they are the ones planned.
		for _, n := range settable(tc.Root) {
			if vs := tc.Values[n.Dotted()]; n.Children == nil && len(vs) > 2 {
				rank := map[string]int{}
				for i, v := range leafValues(n.Type, n.Name+" "+n.Description) {
					rank[string(mustJSON(v))] = i + 1
				}
				rest := vs[1:]
				sort.SliceStable(rest, func(i, j int) bool {
					ri, rj := rank[string(mustJSON(rest[i]))], rank[string(mustJSON(rest[j]))]
					return ri != 0 && (rj == 0 || ri < rj)
				})
			}
		}
		for _, n := range settable(tc.Root) {
			if _, ok := tc.Covers[n.Dotted()]; !ok {
				tc.Unexercised = append(tc.Unexercised, n.Dotted())
			} else if _, ok := tc.Absent[n.Dotted()]; !ok && n.Optional {
				// A user can have any resource configuration OLD validates, even one it
				// will not plan. So a path counts as required only if none of those
				// configurations leaves it out.
				switch why := tc.Tried["-"+n.Dotted()]; {
				case len(why) == 0:
					tc.NeverAbsent = append(tc.NeverAbsent, n.Dotted())
				case slices.ContainsFunc(tc.Unplanned, func(w Witness) bool {
					return present(tc.Root, w.Config, n.Path[:len(n.Path)-1]) != nil && present(tc.Root, w.Config, n.Path) == nil
				}):
					tc.PlanOnly[n.Dotted()] = why[0]
				default:
					tc.Required[n.Dotted()] = why[0]
				}
			}
		}
	}
	return rounds, nil
}

// unvaried lists the covered leaves the search never asked OLD about a second
// value of: one ordinary (non-probe) value accepted and none refused. Every
// leaf's dictionary offers a second value, so OLD either took one, refused
// them, or was never asked; only the last is the tool's gap. A leaf's edits and
// further values are judged against NEW only if OLD accepted them.
func unvaried(tc *TypeCorpus) []string {
	var out []string
	for _, n := range settable(tc.Root) {
		p := n.Dotted()
		if _, covered := tc.Covers[p]; !covered || n.Children != nil || len(tc.Tried[p]) > 0 {
			continue
		}
		ordinary, edges := 0, probes(n)
		for _, v := range tc.Values[p] {
			if !holds(edges, v) {
				ordinary++
			}
		}
		if ordinary < 2 {
			out = append(out, p)
		}
	}
	return out
}

// holdsRendered reports whether rendered values vs contain key.
func holdsRendered(vs []string, key string) bool {
	for _, had := range vs {
		if had == key {
			return true
		}
	}
	return false
}

// insertSorted adds key to sorted vs, keeping it sorted.
func insertSorted(vs []string, key string) []string {
	i := sort.SearchStrings(vs, key)
	vs = append(vs, "")
	copy(vs[i+1:], vs[i:])
	vs[i] = key
	return vs
}

// holds reports whether vs contains v, compared as rendered.
func holds(vs []any, v any) bool {
	k := string(mustJSON(v))
	for _, had := range vs {
		if string(mustJSON(had)) == k {
			return true
		}
	}
	return false
}

// collectionLen is the element count of a list or map value.
func collectionLen(v any) int {
	switch x := v.(type) {
	case []any:
		return len(x)
	case map[string]any:
		return len(x)
	}
	return 1
}

// deleteAt returns a copy of cfg without the member at path (its parent present).
func deleteAt(root *Node, cfg map[string]any, path []string) map[string]any {
	out := clone(cfg)
	if parent, ok := present(root, out, path[:len(path)-1]).(map[string]any); ok {
		delete(parent, path[len(path)-1])
	}
	return out
}

// valueAt returns the config value at path as written there — a collection
// whole, not its first element — or nil when absent.
func valueAt(root *Node, cfg map[string]any, path []string) any {
	parent, ok := present(root, cfg, path[:len(path)-1]).(map[string]any)
	if !ok {
		return nil
	}
	return parent[path[len(path)-1]]
}

// present returns the config value at path (unwrapping collections to their
// first element), or nil when absent.
func present(root *Node, cfg any, path []string) any {
	cur, node := cfg, root
	for _, seg := range path {
		obj, ok := cur.(map[string]any)
		if !ok || obj[seg] == nil {
			return nil
		}
		node = node.Children[seg]
		cur = unwrap(node, obj[seg])
	}
	return cur
}

// grow proposes configs that set child, starting from an accepted base in
// which child's parent is present: each candidate value alone; with the
// parent's optional leaf siblings too (AlsoRequires); and both of those with
// the parent's optional object siblings removed (switching a union arm).
func grow(root *Node, base map[string]any, child *Node) []map[string]any {
	parent := root.At(child.Path[:len(child.Path)-1])
	var out []map[string]any
	for _, v := range shapesOf(child) {
		alone := setAt(root, base, child.Path, v)
		out = append(out, alone)
		withLeaves := setAt(root, base, child.Path, v)
		po := present(root, withLeaves, parent.Path).(map[string]any)
		for _, k := range sortedKeys(parent.Children) {
			if s := parent.Children[k]; s != child && s.Optional && s.Children == nil && po[k] == nil {
				po[k] = minimal(s)
			}
		}
		out = append(out, withLeaves)
		for _, b := range []map[string]any{alone, withLeaves} {
			trimmed := clone(b)
			po := present(root, trimmed, parent.Path).(map[string]any)
			changed := false
			for _, k := range sortedKeys(parent.Children) {
				if s := parent.Children[k]; s != child && s.Optional && s.Children != nil && po[k] != nil {
					delete(po, k)
					changed = true
				}
			}
			if changed {
				out = append(out, trimmed)
			}
		}
	}
	return dedupe(out)
}

// shapesOf is values for a node proposed for its own sake: in full even past
// maxDepth, since an object OLD refuses without an optional object member is
// never accepted minimal, and nothing would grow from it.
func shapesOf(n *Node) []any {
	return values(n, min(len(n.Path), maxDepth-1), growVariants)
}

// values proposes candidate values for a node: dictionary values for a leaf,
// wrapped object variants for a nested object — and for a collection of
// objects also none and two, since size rules only show at other cardinalities.
func values(n *Node, depth, limit int) []any {
	if n.Children == nil {
		return leafValues(n.Type, n.Name+" "+n.Description)
	}
	var out []any
	vs := variants(n, depth, limit)
	for i, o := range vs {
		out = append(out, wrap(n, o))
		if i == 0 && n.Nesting != "single" { // cardinality right after the first shape, ahead of any cap
			out = append(out, collect(n.Nesting), collect(n.Nesting, vs[0], vs[len(vs)-1]))
		}
	}
	return out
}

// collect builds a list, set or map holding the given elements (maps under key, key2, …).
func collect(kind any, elems ...any) any {
	if kind == "map" {
		m := map[string]any{}
		for i, e := range elems {
			m["key"+strings.Repeat("2", i)] = e
		}
		return m
	}
	return append([]any{}, elems...)
}

// variants proposes member assignments for an object node: required members
// only; plus each optional leaf alone, then all; plus all optionals; plus one
// optional object member at a time in each of its own first variants, with
// and without the leaves; and last, required members at their other values.
func variants(n *Node, depth, limit int) []map[string]any {
	var req, optLeaf, optObj []*Node
	for _, k := range sortedKeys(n.Children) {
		c := n.Children[k]
		switch {
		case c.Required:
			req = append(req, c)
		case c.Optional && c.Children == nil:
			optLeaf = append(optLeaf, c)
		case c.Optional:
			optObj = append(optObj, c)
		}
	}
	first := map[string]any{}
	alts := map[string][]any{}
	for _, c := range req {
		vs := []any{minimal(c)}
		if depth < maxDepth {
			vs = values(c, depth+1, growVariants)
		}
		alts[c.Name] = vs
		first[c.Name] = vs[0]
	}
	out := []map[string]any{first}
	withLeaves := func(o map[string]any) map[string]any {
		o = clone(o)
		for _, c := range optLeaf {
			if o[c.Name] == nil {
				o[c.Name] = leafValues(c.Type, c.Name+" "+c.Description)[0]
			}
		}
		return o
	}
	out = append(out, withLeaves(first))
	if depth < maxDepth {
		all := withLeaves(first)
		for _, c := range optObj {
			all[c.Name] = values(c, depth+1, 1)[0]
		}
		out = append(out, all)
		// One optional object member at a time, breadth first across members
		// so that no member's variants crowd the others out of the cap.
		alts := map[string][]any{}
		for _, c := range optObj {
			alts[c.Name] = values(c, depth+1, armVariants)
		}
		for i := 0; i < armVariants; i++ {
			for _, c := range optObj {
				if i < len(alts[c.Name]) {
					o := clone(first)
					o[c.Name] = alts[c.Name][i]
					out = append(out, o, withLeaves(o))
				}
			}
		}
	}
	// Optional leaves one at a time — a pair under "exactly one of" admits
	// nothing denser — after the dense shapes, so those stay the structural
	// configs wherever OLD accepts them.
	for _, c := range optLeaf {
		o := clone(first)
		o[c.Name] = leafValues(c.Type, c.Name+" "+c.Description)[0]
		out = append(out, o)
	}
	// Value alternates of required members last: structure before vocabulary.
	for _, c := range req {
		for _, v := range alts[c.Name][1:] {
			o := clone(first)
			o[c.Name] = v
			out = append(out, o)
		}
	}
	out = dedupe(out)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// minimal is the smallest value for a node: a leaf's first dictionary value,
// or an object with only its required members, each minimal.
func minimal(n *Node) any {
	if n.Children == nil {
		return leafValues(n.Type, n.Name+" "+n.Description)[0]
	}
	o := map[string]any{}
	for _, k := range sortedKeys(n.Children) {
		if c := n.Children[k]; c.Required {
			o[k] = minimal(c)
		}
	}
	return wrap(n, o)
}

var quoted = regexp.MustCompile(`"([^"\n]{1,80})"`)

// pathValue matches a description's example of a file argument: a path below
// the module, written as HCL would write it. In a root module both path
// expressions are ".", so the provider is given the file as "./" and the rest.
var pathValue = regexp.MustCompile(`^(?:\$\{path\.(?:module|root)\}|\.)/(.+)$`)

// localFile matches a value that names a file by a path relative to the
// directory the provider runs in; the workspace holds one for it (placeholders).
var localFile = regexp.MustCompile(`^\./(.+)$`)

// sibling is the file beside v's with "-2" before its extension.
func sibling(v string) string {
	dir, base := "", v
	if i := strings.LastIndex(v, "/"); i >= 0 {
		dir, base = v[:i+1], v[i+1:]
	}
	if i := strings.LastIndex(base, "."); i > 0 {
		return dir + base[:i] + "-2" + base[i:]
	}
	return dir + base + "-2"
}

// unquoted is a description without its quoted literals. A quoted literal is
// a value, not a word about the leaf's shape: `Available values: "url"` names
// one string, and does not make the leaf a URL.
func unquoted(desc string) string { return quoted.ReplaceAllString(desc, `""`) }

// hints propose well-known string shapes when a leaf's name or description
// suggests one; two of each, so that an edit has somewhere valid to go.
var hints = []struct {
	re *regexp.Regexp
	vs []any
}{
	{regexp.MustCompile(`(?i)json`), []any{`{"a":1}`, `{"b":2}`}},
	{regexp.MustCompile(`(?i)RFC ?3339|timestamp|date-time|(^\S*_(at|after|before|time)(_|\s))`), []any{"2024-01-02T03:04:05Z", "2025-06-07T08:09:10Z"}},
	{regexp.MustCompile(`(?i)\bur[li]s?\b|https?:|endpoint`), []any{"https://example.com/x", "https://example.com/y"}},
	{regexp.MustCompile(`(?i)uuid`), []any{"00000000-0000-4000-8000-000000000000", "00000000-0000-4000-8000-000000000001"}},
	{regexp.MustCompile(`(?i)email`), []any{"a@example.com", "b@example.com"}},
}

// leafValues is the one heuristic in the tool: the value dictionary. Strings
// come from the attribute's own name and description (shape hints, then every
// quoted literal — descriptions often list enums as Available values: "a", "b") and a
// fixed fallback. Which of them are valid is for OLD to say.
func leafValues(typ any, desc string) []any {
	switch t := typ.(type) {
	case string:
		switch t {
		case "bool":
			return []any{true, false}
		case "number":
			out := []any{1, 0, -1}
			for _, m := range numeral.FindAllString(desc, -1) { // numbers a description names are as good as quoted words
				if f, err := strconv.ParseFloat(m, 64); err == nil && math.Abs(f) <= bigNumber {
					if f == math.Trunc(f) {
						out = append(out, int64(f))
					} else {
						out = append(out, f)
					}
				}
			}
			return dedupe(append(out, 1.5)) // the fraction last: an integer leaf refuses it, and in a pack that costs a shed
		case "string", "dynamic":
			var out []any
			plain := unquoted(desc)
			for _, h := range hints {
				if h.re.MatchString(plain) {
					out = append(out, h.vs...)
				}
			}
			for _, m := range quoted.FindAllStringSubmatch(desc, -1) {
				if f := pathValue.FindStringSubmatch(m[1]); f != nil { // a file: the path the provider is given, and a second file so that an edit has somewhere to go
					out = append(out, "./"+f[1], sibling("./"+f[1]))
					continue
				}
				out = append(out, m[1])
			}
			out = dedupe(append(out, "tfcompat", "tfcompat-2"))
			if len(out) > leafStrings {
				out = out[:leafStrings]
			}
			return out
		}
	case []any:
		kind, _ := t[0].(string)
		switch kind {
		case "list", "set", "map":
			// One element per inner value, then none and two: size rules only show at other cardinalities.
			inner := leafValues(t[1], desc)
			out := []any{collect(kind, inner[0]), collect(kind), collect(kind, inner[0], inner[len(inner)-1])}
			for _, v := range inner[1:min(3, len(inner))] {
				out = append(out, collect(kind, v))
			}
			return out
		case "object":
			members, _ := t[1].(map[string]any)
			o, o2 := map[string]any{}, map[string]any{}
			for _, k := range sortedKeys(members) {
				vs := leafValues(members[k], "")
				o[k], o2[k] = vs[0], vs[len(vs)-1]
			}
			return dedupe([]any{o, o2})
		case "tuple":
			elems, _ := t[1].([]any)
			tup, tup2 := []any{}, []any{}
			for _, e := range elems {
				vs := leafValues(e, "")
				tup, tup2 = append(tup, vs[0]), append(tup2, vs[len(vs)-1])
			}
			return dedupe([]any{tup, tup2})
		}
	}
	panic(fmt.Sprintf("tfcompat: unknown cty type %v", typ))
}

func wrap(n *Node, obj any) any {
	if n.Nesting == "single" {
		return obj
	}
	return collect(n.Nesting, obj)
}

func unwrap(n *Node, v any) any {
	switch n.Nesting {
	case "list", "set":
		if arr, ok := v.([]any); ok && len(arr) > 0 {
			return arr[0]
		}
		return nil
	case "map":
		if m, ok := v.(map[string]any); ok {
			return m["key"]
		}
		return nil
	}
	return v
}

// setAt returns a copy of cfg with path set to v, creating minimal ancestors.
func setAt(root *Node, cfg map[string]any, path []string, v any) map[string]any {
	out := clone(cfg)
	cur, node := out, root
	for i, seg := range path {
		child := node.Children[seg]
		if i == len(path)-1 {
			if v == nil {
				delete(cur, seg) // absent is a value an optional path can take
			} else {
				cur[seg] = v
			}
			break
		}
		if cur[seg] == nil {
			cur[seg] = minimal(child)
		}
		cur, node = unwrap(child, cur[seg]).(map[string]any), child
	}
	return out
}

func clone(m map[string]any) map[string]any {
	var out map[string]any
	if err := json.Unmarshal(mustJSON(m), &out); err != nil {
		panic(err)
	}
	return out
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func dedupe[T any](in []T) []T {
	seen := map[string]bool{}
	var out []T
	for _, v := range in {
		k := string(mustJSON(v))
		if !seen[k] {
			seen[k] = true
			out = append(out, v)
		}
	}
	return out
}

// Ref is one expression over a schema path of an instance, and whether OLD
// marks anything it touches sensitive (a root output over it must say so).
type ref struct {
	Expr      string
	Sensitive bool
}

// Refs lists, per schema path under root (computed paths included), the most
// demanding expression OLD's type admits, rooted at addr: primitives through
// tostring(), lists [0], maps ["key"], sets one(), objects .name. Terraform
// silently drops unknown keys inside nested objects and cannot see a kind
// change through a bare reference, so these are the only way such changes to
// NEW show — and they need no values, so they cover every path.
func refs(root *Node, addr string) map[string]ref {
	out := map[string]ref{}
	var leaf func(path string, typ any, e string, s bool)
	var rec func(n *Node, expr string, sensitive bool)
	rec = func(n *Node, expr string, sensitive bool) {
		for _, k := range sortedKeys(n.Children) {
			c := n.Children[k]
			e, s := expr+"."+k, sensitive || c.Sensitive
			if c.Children != nil {
				e = element1(c.Nesting, e)
				out[c.Dotted()] = ref{e, s}
				rec(c, e, s)
				continue
			}
			leaf(c.Dotted(), c.Type, e, s)
		}
	}
	// A leaf's cty type is walked like a nested object: through collections
	// to their element, into objects member by member, each member demanded.
	var members func(path string, typ any, e string, s bool)
	members = func(path string, typ any, e string, s bool) {
		t, ok := typ.([]any)
		if !ok {
			return
		}
		switch t[0] {
		case "object":
			ms, _ := t[1].(map[string]any)
			for _, k := range sortedKeys(ms) {
				leaf(path+"."+k, ms[k], e+"."+k, s)
			}
		case "list", "set", "map":
			members(path, t[1], element1(t[0], e), s)
		}
	}
	leaf = func(path string, typ any, e string, s bool) {
		out[path] = ref{demand(typ, e), s}
		members(path, typ, e, s)
	}
	rec(root, addr, false)
	return out
}

// element1 is the expression for the one element of collection e that the
// witnesses populate; one() sees through a set without indexing it.
func element1(kind any, e string) string {
	switch kind {
	case "list", "tuple":
		return e + "[0]"
	case "set":
		return "one(" + e + ")"
	case "map":
		return e + `["key"]`
	}
	return e
}

func demand(typ any, e string) string {
	switch t := typ.(type) {
	case string:
		if t == "dynamic" {
			return e
		}
		return "tostring(" + e + ")"
	case []any:
		return element1(t[0], e)
	}
	return e
}

func sortedPaths(m map[string]ref) []string {
	keys := sortedKeys(m)
	sort.SliceStable(keys, func(i, j int) bool { return len(keys[i]) < len(keys[j]) })
	return keys
}

// alternates is everything worth trying a covered leaf at, in the order worth
// trying it: the dictionary (its first two are what the live stage edits to)
// and whatever OLD's own words have proposed so far. Probes ride apart.
func alternates(tc *TypeCorpus, n *Node) []any {
	out := leafValues(n.Type, n.Name+" "+n.Description)
	for _, key := range tc.Heard[n.Dotted()] {
		var v any
		if json.Unmarshal([]byte(key), &v) == nil {
			out = append(out, v)
		}
	}
	return dedupe(out)
}

// probes are the fixed values standing after everything else in a leaf's
// alternates: the edges no description names. Refused, a probe is not a
// finding — it exists to make OLD state its limit in an error, which harvest
// turns into the limit's own value; accepted, it stands guard at validate
// against NEW acquiring one.
func probes(n *Node) []any {
	desc := n.Name + " " + n.Description
	documented := quoted.MatchString(n.Description)
	hinted, plain := false, unquoted(desc)
	for _, h := range hints {
		hinted = hinted || h.re.MatchString(plain)
	}
	switch t := n.Type.(type) {
	case string:
		switch t {
		case "string":
			// A leaf with documented values gets their other case — matching
			// that is case-blind under OLD may not stay so — and nothing else:
			// the dictionary's own misfit words already draw OLD's complaint,
			// and harvest reads the limits out of it. Only a free-form leaf,
			// where OLD has said nothing, gets the edges.
			if documented || hinted {
				for _, v := range leafValues(n.Type, desc) {
					if s, ok := v.(string); ok && strings.ToUpper(s) != s && ident.MatchString(s) {
						return []any{strings.ToUpper(s)}
					}
				}
				return nil
			}
			return []any{"", strings.Repeat("x", longString)}
		case "number":
			return []any{bigNumber, -bigNumber}
		case "dynamic":
			return []any{1, true, []any{"tfcompat"}, map[string]any{"key": "tfcompat"}} // each kind once: what else a dynamic leaf admits is worth knowing
		}
	case []any:
		kind, _ := t[0].(string)
		if kind != "list" && kind != "set" && kind != "map" {
			return nil
		}
		inner, primitive := t[1].(string)
		if !primitive {
			return nil
		}
		if documented { // every documented member at once: a size cap, or one member gone, shows on it
			var all []any
			for _, m := range quoted.FindAllStringSubmatch(n.Description, -1) {
				all = append(all, m[1])
			}
			if inner == "string" && len(all) > 1 {
				return []any{collect(kind, dedupe(all)...)}
			}
			return nil
		}
		if many := elementsOf(inner, manyElements); many != nil {
			return []any{collect(kind, many...)}
		}
	}
	return nil
}

// elementsOf builds n distinct elements of a primitive kind, or nothing when
// the kind has too few values to tell apart.
func elementsOf(kind string, n int) []any {
	out := make([]any, n)
	for i := range out {
		switch kind {
		case "string", "dynamic":
			out[i] = fmt.Sprintf("tfcompat-%d", i+1)
		case "number":
			out[i] = i + 1
		default:
			return nil
		}
	}
	return out
}

var numeral = regexp.MustCompile(`-?\d+(?:\.\d+)?`)

// harvest turns OLD's words about a leaf into candidate values for it: the
// quoted runs as the leaf's kind admits them, the numerals as numbers — or,
// said of a string, as lengths; of a collection, as element counts. The value
// OLD was refusing is dropped (validators echo it back), and so is a numeral
// that is just its length or count. What OLD accepts of these is for OLD to
// say, like any dictionary value.
func harvest(n *Node, words string, refused any) []any {
	var out []any
	quotes := quoted.FindAllStringSubmatch(words, -1)
	numerals := numeral.FindAllString(words, -1)
	limits := numeral.FindAllString(quoted.ReplaceAllString(words, " "), -1) // as a length or a count, a numeral inside a quoted run does not speak: it is part of a value
	echoed := func(v any) bool { return string(mustJSON(v)) == string(mustJSON(refused)) }
	switch t := n.Type.(type) {
	case string:
		switch t {
		case "string", "dynamic":
			was, _ := refused.(string)
			for _, m := range quotes {
				if !echoed(m[1]) {
					out = append(out, m[1])
				}
			}
			// A refusal that names a shape ("is not valid JSON", "must be a
			// valid URL") says as much as a description that does: the
			// shape's dictionary values are the next candidates, for a leaf
			// whose own name and description gave no hint.
			for _, h := range hints {
				if h.re.MatchString(unquoted(words)) {
					for _, v := range h.vs {
						if !echoed(v) {
							out = append(out, v)
						}
					}
				}
			}
			for _, m := range limits {
				if ln, err := strconv.Atoi(m); err == nil && ln >= 0 && ln <= longString && ln != len(was) {
					out = append(out, strings.Repeat("x", ln))
				}
			}
		case "number":
			for _, m := range numerals {
				f, err := strconv.ParseFloat(m, 64)
				if err != nil || math.Abs(f) > bigNumber || echoed(f) {
					continue
				}
				if f == math.Trunc(f) {
					out = append(out, int64(f))
				} else {
					out = append(out, f)
				}
			}
		}
	case []any:
		kind, _ := t[0].(string)
		inner, primitive := t[1].(string)
		if !primitive || kind == "" {
			return nil
		}
		for _, m := range quotes {
			if inner == "string" && !echoed(m[1]) {
				out = append(out, collect(kind, m[1]))
			}
		}
		for _, m := range limits {
			if c, err := strconv.Atoi(m); err == nil && c >= 0 && c <= manyElements && c != collectionLen(refused) {
				if elems := elementsOf(inner, c); elems != nil || c == 0 {
					out = append(out, collect(kind, elems...))
				}
			}
		}
	}
	return dedupe(out)
}
