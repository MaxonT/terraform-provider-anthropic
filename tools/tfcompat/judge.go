// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// A finding is a witness OLD accepted on which NEW does worse in terraform's
// own ordering of outcomes (error > replace > update > no-op), or for which
// both planned and the plans differ somewhere OLD had a known value. The
// explanation is whatever terraform said. The same verdict on many witnesses
// is one finding with many witnesses. A path no accepted witness exercised is
// a finding too: exit 0 has to mean every path was tried.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

type Finding struct {
	Kind      string   `json:"kind"`   // rejected | reference | worse | values | provider_exited | uncovered
	Stages    []string `json:"stages"` // workspaces under -work/new/ where it shows
	Type      string   `json:"type"`   // TYPE, data.TYPE or provider
	What      string   `json:"what"`   // terraform's words (or, for uncovered, the path and why)
	Witnesses []string `json:"witnesses"`
}

var rank = map[string]int{"no-op": 0, "read": 0, "create": 0, "update": 1, "replace": 2}

type findings map[string]*Finding

// add files one observation; the same words about the same type are one
// finding however many stages and witnesses show it.
func (fs findings) add(kind, stage, typ, what, witness string) {
	key := strings.Join([]string{kind, typ, what}, "\x00")
	f := fs[key]
	if f == nil {
		f = &Finding{Kind: kind, Type: typ, What: what}
		fs[key] = f
	}
	f.Stages = with(f.Stages, stage)
	f.Witnesses = with(f.Witnesses, witness)
}

func with(list []string, s string) []string {
	if s == "" {
		return list
	}
	for _, x := range list {
		if x == s {
			return list
		}
	}
	return append(list, s)
}

// Judge turns observations into findings, and counts witnesses that got no
// verdict of their own because something they depend on failed first.
func judge(obs *Observed) (out []Finding, masked map[string]int) {
	fs, masked := findings{}, map[string]int{}
	var crashedIn, crashSaid []string // which requests were in flight when NEW died varies; the death does not
	reached := obs.reached()
	_, destroyed := obs.destroys()
	refused := map[string]string{} // type -> OLD's first refusal of a destroy of it
	// A composite taken apart under NEW is spoken for by its parts: a verdict
	// some part draws too is reported there, attributed to the part, and not
	// again on the composite; a verdict no part draws is the combination's own
	// and is reported on the composite, marked as such. So the verdicts on
	// parts are collected first.
	hasParts, partSays := map[string]bool{}, map[string]map[string]bool{} // by whole-stage/composite; then by finding key
	for _, ex := range obs.all() {
		if whole, _, isParts := strings.Cut(ex.Name, "-parts"); isParts {
			for _, composite := range ex.PartOf {
				hasParts[whole+"/"+composite] = true
			}
		}
	}
	for _, recording := range []bool{true, false} {
		for _, ex := range obs.all() {
			stage, _, isParts := strings.Cut(ex.Name, "-parts") // a composite's parts speak for the stage it was in
			// say routes one verdict on one file: recorded as a part's, dropped
			// as a composite's that its parts already drew, or added as a finding.
			// claims are what the verdict asserts, compared structurally — for a
			// replacement, each path newly replaced for, so a composite whose
			// paths its parts draw one each is spoken for although no part's
			// words equal its own; nil means the words themselves are the claim.
			say := func(file, kind, typ, what, witness string, claims []string) {
				if claims == nil {
					claims = []string{kind + "\x00" + typ + "\x00" + what}
				}
				if recording {
					if composite, ok := ex.PartOf[file]; ok && isParts {
						k := stage + "/" + composite
						if partSays[k] == nil {
							partSays[k] = map[string]bool{}
						}
						for _, c := range claims {
							partSays[k][c] = true
						}
					}
					return
				}
				if hasParts[stage+"/"+file] {
					drawn := true
					for _, c := range claims {
						drawn = drawn && partSays[stage+"/"+file][c]
					}
					if drawn {
						return
					}
					what += "\n(only in combination: no part of this composite draws it alone)"
				}
				fs.add(kind, stage, typ, what, witness)
			}
			if ex.New.Live == nil { // an observation NEW was never put to must not read as NEW agreeing
				if !recording {
					fs.add("rejected", stage, "workspace", "NEW was not run against this stage", "")
				}
				continue
			}
			outputs := map[string]Output{}
			for _, o := range ex.Outputs {
				outputs[o.File()] = o
			}
			for _, file := range sortedKeys(ex.New.Rejected) {
				for _, d := range ex.New.Rejected[file] {
					switch {
					case d.Severity == Masked:
						if !recording {
							masked[stage+": "+d.Summary]++
						}
					case file == Crashed:
						// reported once per stage below, whatever requests were in flight
					case file == Wholesale:
						if !recording {
							fs.add("rejected", stage, "workspace", "NEW fails the whole workspace with an error tied to no one witness — "+d.String(), "")
						}
					case outputs[file].Name != "":
						o, line := outputs[file], 0
						if d.Range != nil {
							line = d.Range.Start.Line
						}
						path := o.pathAt(line)
						if path == "" {
							path = fmt.Sprintf("(one of %d references)", len(o.Paths))
						}
						say(file, "reference", o.Type, path+" — "+d.String(), ex.label(file), nil)
					default:
						say(file, "rejected", typeOf(file), d.String(), ex.label(file), nil)
					}
				}
			}
			if diags, crashed := ex.New.Rejected[Crashed]; crashed && !recording {
				crashedIn = with(crashedIn, stage)
				for _, d := range diags {
					crashSaid = with(crashSaid, d.String())
				}
			}
			for _, addr := range sortedKeys(ex.Old.Changes) {
				oc := ex.Old.Changes[addr]
				nc, ok := ex.New.Changes[addr]
				if !ok {
					continue // rejected under NEW: reported above
				}
				oa, na := oc.Action(), nc.Action()
				// Both replacing is not the same verdict when NEW replaces for a
				// path OLD does not: a composite edits several leaves, and one that
				// already forced replacement under OLD would hide one that newly does.
				had := map[string]bool{}
				for _, p := range oc.Change.ReplacePaths {
					had[string(mustJSON(p))] = true
				}
				var newly []string // the paths NEW replaces for that OLD did not: what a replace verdict claims
				for _, p := range nc.Change.ReplacePaths {
					if j := string(mustJSON(p)); !had[j] {
						newly = append(newly, "replace\x00"+typeOf(addr)+"\x00"+j)
					}
				}
				more := oa == "replace" && na == "replace" && len(newly) > 0
				diffs := planDiffs(oc.Change.After, oc.Change.AfterUnknown, nc.Change.After, nc.Change.AfterUnknown, "")
				if rank[na] > rank[oa] || more {
					what := fmt.Sprintf("OLD plans %s, NEW plans %s", oa, na)
					if more {
						what = fmt.Sprintf("OLD plans replace — replace_paths %s; NEW plans replace for more", mustJSON(oc.Change.ReplacePaths))
					}
					if len(nc.Change.ReplacePaths) > 0 {
						what += fmt.Sprintf(" — replace_paths %s", mustJSON(nc.Change.ReplacePaths))
					}
					for _, d := range diffs {
						if na == "replace" && strings.HasSuffix(d, "→ (known after apply)") {
							continue // a replacement recomputes every computed leaf; saying so per leaf adds nothing
						}
						what += "\n" + d
					}
					say(addr, "worse", typeOf(addr), what, ex.label(addr), newly)
					continue // the value differences are part of that verdict's text
				}
				for _, d := range diffs {
					say(addr, "values", typeOf(addr), d, ex.label(addr), nil)
				}
			}
			if recording {
				continue
			}
			// What OLD itself cannot plan was not exercised: a whole accepted
			// config (everything it covers, in every plan stage), or a per-path
			// witness (that path, in that stage). Edits OLD refuses are value
			// coverage — no user could make them either — reported, not judged.
			for _, file := range sortedKeys(ex.Old.Rejected) {
				d := ex.Old.Rejected[file]
				w, _ := ex.witness(file)
				switch { // (validate-stage OLD rejections never get here: Run refuses them)
				case d[0].Severity == Masked: // its base at rest is what OLD refused; said there
				case ex.Destroy: // no user could run this destroy either; a type with none OLD planned is reported below
					refused[typeOf(file)] = cmp.Or(refused[typeOf(file)], d[0].String())
				case len(w.Deltas) == 0:
					what := "OLD cannot plan a configuration it accepts, so nothing it covers was planned"
					if w.Base != "" {
						what = "OLD cannot plan a configuration it accepts over the state it would leave, so nothing about it at rest was judged"
					}
					fs.add("uncovered", "plan", typeOf(file), what+": "+d[0].String(), ex.label(file))
				case len(w.Deltas) == 1 && w.Deltas[0].Held:
					t := target{typeOf(file), w.Deltas[0].Path, true}
					if !reached[t] {
						reached[t] = true // said once per path
						fs.add("uncovered", stage, t.Type, fmt.Sprintf("%s — OLD itself rejects every witness with it held in state: %s", t.Path, d[0]), "")
					}
				}
				// A composite OLD objects to was asked again in parts, which speak
				// for its deltas; an edit OLD refuses is one no user could make.
			}
		}
	}
	if len(crashedIn) > 0 {
		sort.Strings(crashSaid)
		f := &Finding{Kind: "provider_exited", Type: "provider", Stages: crashedIn,
			What: "NEW's provider process exited mid-run; across those stages terraform said:\n" + strings.Join(crashSaid, "\n")}
		fs[f.Kind] = f
	}
	for _, tc := range append([]*TypeCorpus{obs.Provider}, obs.Types...) {
		if len(tc.Accepted) == 0 {
			fs.add("uncovered", "search", tc.Prefix(), "OLD accepted no configuration tfcompat proposed, so nothing about this type was exercised; OLD said: "+strings.Join(tc.Tried[""], "; "), "")
			continue
		}
		for _, seed := range tc.SeedsRefused {
			fs.add("uncovered", "search", tc.Prefix(), "seed refused by OLD: "+seed, "")
		}
		for _, p := range tc.Unexercised {
			why := "never proposed: no accepted configuration reached its parent"
			if t := tc.Tried[p]; len(t) > 0 {
				why = fmt.Sprintf("proposed, and OLD rejected each candidate; the first: %s", t[0])
			}
			fs.add("uncovered", "search", tc.Prefix(), p+" — set in no accepted configuration; "+why, "")
		}
		for _, p := range tc.Unvaried {
			fs.add("uncovered", "search", tc.Prefix(), p+" — OLD accepted one value, and no other value was tried, so its edits and further values went unjudged", "")
		}
		// An optional path that OLD never accepts as absent is listed in the report
		// and is not a finding. Usually no user has it absent, so NEW making it
		// required breaks no one. The exception is a path that OLD validates a
		// configuration without but will not plan one without. A user can have that
		// configuration, for an imported resource, for example, so NEW is asked to
		// validate it. A path that was never even tried absent is a gap in the
		// tool, and a finding.
		for _, p := range tc.NeverAbsent {
			fs.add("uncovered", "search", tc.Prefix(), p+" — never absent with its parent present in any accepted configuration, and no such configuration was proposed, so its becoming required would go unseen", "")
		}
		if tc.Kind == "resource" && destroyed[tc.Prefix()] == 0 {
			fs.add("uncovered", "destroy", tc.Prefix(), "OLD planned no destroy of this type, so NEW refusing one would go unseen: "+cmp.Or(refused[tc.Prefix()], "no plan of OLD's left a state to destroy"), "")
		}
	}
	for _, k := range sortedKeys(fs) {
		sort.Strings(fs[k].Witnesses)
		out = append(out, *fs[k])
	}
	sort.SliceStable(out, func(i, j int) bool { return kindOrder[out[i].Kind] < kindOrder[out[j].Kind] })
	return out, masked
}

// reached reports, per path some planned witness edits (sets or removes) or
// holds in state, whether OLD accepted at least one witness doing so.
func (obs *Observed) reached() map[target]bool {
	out := map[target]bool{}
	for _, ex := range obs.all() {
		if !strings.HasPrefix(ex.Name, "live") { // edits and holds are live's; a value pack planned fresh is not an edit
			continue
		}
		for _, w := range ex.Witnesses {
			_, rej := ex.Old.Rejected[w.File()]
			for _, d := range w.Deltas {
				t := target{typeOf(w.File()), d.Path, d.Held}
				out[t] = out[t] || !rej
			}
		}
	}
	return out
}

// destroys counts each resource type's destroy plans under OLD: asked is how
// many were tried, planned is how many succeeded.
func (obs *Observed) destroys() (asked, planned map[string]int) {
	asked, planned = map[string]int{}, map[string]int{}
	for _, ex := range obs.Stages {
		if ex.Destroy {
			for _, w := range ex.Witnesses[1:] {
				asked[typeOf(w.File())]++
			}
			for addr := range ex.Old.Changes {
				planned[typeOf(addr)]++
			}
		}
	}
	return asked, planned
}

// label names a witness and, for a variation, what it varies.
func (ex *Exercised) label(file string) string {
	name := file
	if strings.Contains(ex.Name, "-parts") {
		name = "parts/" + file
	}
	if w, ok := ex.witness(file); ok && len(w.Deltas) > 0 {
		return fmt.Sprintf("%s (%s)", name, w.Label())
	}
	return name
}

var kindOrder = map[string]int{"provider_exited": 0, "rejected": 1, "reference": 2, "worse": 3, "values": 4, "uncovered": 5}

// planDiffs lists "path: old → new" wherever, walking OLD's planned value,
// NEW's differs: a different known value, a value gone, or known under OLD
// but unknown under NEW. Paths only NEW has, and anything OLD itself left
// unknown, are not OLD's to judge.
func planDiffs(old, oldUnknown, newV, newUnknown any, path string) []string {
	if b, _ := oldUnknown.(bool); b {
		return nil
	}
	if b, _ := newUnknown.(bool); b {
		return []string{fmt.Sprintf("%s: %s → (known after apply)", path, show(old))}
	}
	switch o := old.(type) {
	case map[string]any:
		n, same := newV.(map[string]any)
		if !same {
			return []string{fmt.Sprintf("%s: %s → %s", path, show(old), show(newV))}
		}
		ou, _ := oldUnknown.(map[string]any)
		nu, _ := newUnknown.(map[string]any)
		keys := map[string]bool{}
		for k := range o {
			keys[k] = true
		}
		for k := range ou {
			keys[k] = true
		}
		var out []string
		for _, k := range sortedKeys(keys) {
			if _, ok := n[k]; !ok && nu[k] == nil && o[k] != nil {
				out = append(out, fmt.Sprintf("%s: %s → (gone)", dot(path, k), show(o[k])))
				continue
			}
			out = append(out, planDiffs(o[k], ou[k], n[k], nu[k], dot(path, k))...)
		}
		return out
	case []any:
		n, same := newV.([]any)
		if !same {
			return []string{fmt.Sprintf("%s: %s → %s", path, show(old), show(newV))}
		}
		ou, _ := oldUnknown.([]any)
		nu, _ := newUnknown.([]any)
		var out []string
		for i := range o {
			out = append(out, planDiffs(o[i], at(ou, i), at(n, i), at(nu, i), fmt.Sprintf("%s[%d]", path, i))...)
		}
		if len(n) != len(o) {
			out = append(out, fmt.Sprintf("%s: %d → %d elements", path, len(o), len(n)))
		}
		return out
	}
	if string(mustJSON(old)) != string(mustJSON(newV)) {
		return []string{fmt.Sprintf("%s: %s → %s", path, show(old), show(newV))}
	}
	return nil
}

func at(arr []any, i int) any {
	if i < len(arr) {
		return arr[i]
	}
	return nil
}

func dot(path, k string) string {
	if path == "" {
		return k
	}
	return path + "." + k
}

func show(v any) string {
	b, _ := json.Marshal(v)
	if len(b) <= 160 {
		return string(b)
	}
	n := 157
	for n > 0 && !utf8.RuneStart(b[n]) {
		n--
	}
	return string(b[:n]) + "..."
}

// typeOf maps a witness file or address to its type prefix: TYPE, data.TYPE or provider.
func typeOf(addr string) string {
	parts := strings.Split(addr, ".")
	if parts[0] == "data" && len(parts) > 2 {
		return "data." + parts[1]
	}
	return parts[0]
}
