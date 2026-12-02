// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// A composite witness asks several questions at once; when the side running
// it objects, terraform's structured output — the line an error is reported
// at, the paths a plan would replace for — says which of them it objected
// to. Those are asked again alone and the rest again together. An objection
// that points at nothing in particular takes the composite apart entirely.
// The text of a diagnostic is never consulted for this: only its position.

import (
	"fmt"
	"strings"
)

// objection reports which deltas of w the pass objected to: named are the
// ones its errors' lines or its plan's replace paths point at directly — the
// objection is ABOUT them — and swept the ones it points at only through an
// ancestor, or every other delta when an objection points at nothing at all,
// whose own verdicts are therefore simply not known. A plan objects when it
// replaces for a path the baseline plan (nil: any) does not. No objection,
// two empty answers.
func objection(w Witness, root *Node, rejected []Diag, change, baseline *Change) (named map[int][]Diag, swept map[int]bool) {
	named, swept = map[int][]Diag{}, map[int]bool{}
	rest := func() (map[int][]Diag, map[int]bool) {
		for i := range w.Deltas {
			if _, ok := named[i]; !ok {
				swept[i] = true
			}
		}
		return named, swept
	}
	var saying Diag // the diagnostic in hand, when there is one
	pointAt := func(p string) bool {
		hit := false
		for i, d := range w.Deltas {
			switch {
			case p == "":
			case d.Path == p:
				named[i], hit = append(named[i], saying), true
			case strings.HasPrefix(d.Path, p+"."):
				swept[i], hit = true, true
			}
		}
		return hit
	}
	var errs []Diag
	for _, d := range rejected {
		if d.Severity != Masked { // set aside on another witness's account: not an objection to this one
			errs = append(errs, d)
		}
	}
	if len(errs) > 0 {
		_, lines := w.HCL(root)
		for _, d := range errs {
			line := 0
			if d.Range != nil {
				line = d.Range.Start.Line
			}
			saying = d
			if !pointAt(lines[line]) { // no line, a line that sets no delta, or more errors than were kept: nothing finer is known
				return rest()
			}
		}
		return named, swept
	}
	saying = Diag{}
	if change == nil || change.Action() != "replace" {
		return named, swept
	}
	if len(change.Change.ReplacePaths) == 0 { // a replacement for no named path objects to everything
		return rest()
	}
	had := map[string]bool{}
	if baseline != nil {
		for _, p := range baseline.Change.ReplacePaths {
			had[string(mustJSON(p))] = true
		}
	}
	for _, p := range change.Change.ReplacePaths {
		if had[string(mustJSON(p))] {
			continue
		}
		if !pointAt(schemaPath(p)) {
			return rest()
		}
	}
	return named, swept
}

// schemaPath turns a plan's attribute path (steps of names and element keys)
// into the dotted schema path it runs along. A map KEY that is a string is
// indistinguishable from an attribute name here; a path through one comes out
// wrong, points at no delta, and the composite is taken apart entirely — a
// safe degradation for a shape none of the providers tried has.
func schemaPath(steps []any) string {
	var names []string
	for _, s := range steps {
		if name, ok := s.(string); ok {
			names = append(names, name)
		}
	}
	return strings.Join(names, ".")
}

// expand replaces composite w, built on base, by the witnesses to ask
// instead: each objected-to delta alone (named or swept alike: the one is
// demonstrated, the other answered) and the remainder together — or, when
// every delta was objected to, each alone, and for a witness that only holds
// state, its base at rest over null computed state too. A witness of one
// delta has nothing smaller to offer.
func expand(tc *TypeCorpus, base, w Witness, named map[int][]Diag, swept map[int]bool) []Witness {
	var out []Witness
	var rest []Delta
	onlyHolds := true
	for i, d := range w.Deltas {
		onlyHolds = onlyHolds && d.Held
		_, isNamed := named[i]
		switch {
		case !isNamed && !swept[i]:
			rest = append(rest, d)
		case len(w.Deltas) > 1:
			out = append(out, tc.vary(fmt.Sprintf("%sp%d", w.Name, i), base, d))
		}
		// A leaf named in an objection would, reverted to the base's value,
		// still sit in the remainder; where OLD ever has it absent, the
		// remainder leaves it out instead, so the others are heard even when
		// the objection was to the leaf itself rather than to its value.
		if _, removable := tc.Absent[d.Path]; isNamed && removable && !d.Held && !d.Absent && len(w.Deltas) > 1 && named[i][0].Severity != "" {
			rest = append(rest, Delta{Path: d.Path, Absent: true}) // an error about the leaf, not a plan replacing for it: that remainder keeps the base's value and the update path
		}
	}
	unshed := 0
	for i := range w.Deltas {
		if _, isNamed := named[i]; !isNamed && !swept[i] {
			unshed++
		}
	}
	if unshed > 0 && unshed < len(w.Deltas) {
		out = append(out, tc.vary(w.Name+"r", base, rest...))
	}
	if onlyHolds && len(rest) == 0 && len(w.Deltas) > 1 {
		out = append(out, tc.vary(w.Name+"n", base)) // and the base at rest over null computed state, which is all that is left to stand for it
	}
	return out
}
