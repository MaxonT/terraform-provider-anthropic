// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

import (
	"strings"
	"testing"
)

// The destroys OLD refuses are no findings, but a type with no destroy left
// to ask NEW about is one: it went unjudged. The toy cannot show this, as
// every type of it has a state OLD lets go.
func TestDestroysRefused(t *testing.T) {
	root := &Node{Children: map[string]*Node{}}
	corpus := func(typ string) *TypeCorpus {
		return &TypeCorpus{Kind: "resource", Type: typ, Root: root, Accepted: []Witness{{Kind: "resource", Type: typ, Name: "min"}}}
	}
	refused := []Diag{{Severity: "error", Summary: "Protected", Detail: "turn it off first"}}
	ex := &Exercised{
		Stage: &Stage{Name: "destroy", Plan: true, Destroy: true, Witnesses: []Witness{
			{Kind: "provider", Type: "toy", Name: "min"},
			{Kind: "resource", Type: "toy_held", Name: "r0"},
			{Kind: "resource", Type: "toy_held", Name: "r1"},
			{Kind: "resource", Type: "toy_open", Name: "r0"},
			{Kind: "resource", Type: "toy_open", Name: "r1"},
		}},
		Old: Pass{
			Rejected: map[string][]Diag{"toy_held.r0": refused, "toy_held.r1": refused, "toy_open.r0": refused},
			Changes:  map[string]Change{"toy_open.r1": {}},
		},
		New: Pass{Live: map[string]bool{"toy_open.r1": true}},
	}
	obs := &Observed{Provider: &TypeCorpus{Kind: "provider", Type: "toy", Root: root, Accepted: []Witness{{Kind: "provider", Type: "toy", Name: "min"}}},
		Types: []*TypeCorpus{corpus("toy_held"), corpus("toy_open"), corpus("toy_untried")}, Stages: []*Exercised{ex}}
	found, _ := judge(obs)
	if len(found) != 2 {
		t.Fatalf("want one finding each on toy_held and toy_untried, got %+v", found)
	}
	for i, want := range []struct{ typ, says string }{{"toy_held", "Protected: turn it off first"}, {"toy_untried", "no plan of OLD's left a state to destroy"}} {
		if f := found[i]; f.Kind != "uncovered" || f.Type != want.typ || !strings.Contains(f.What, want.says) {
			t.Errorf("finding %d: want uncovered on %s saying %q, got %+v", i, want.typ, want.says, f)
		}
	}
}
