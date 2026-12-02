// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Report struct {
	Unedited  []string       `json:"unedited_leaves"`      // settable leaves OLD accepted no second value for
	Required  []string       `json:"never_absent"`         // optional paths OLD never accepts as absent under a present parent, with its reason
	PlanOnly  []string       `json:"never_absent_at_plan"` // optional paths OLD validates a configuration without but will not plan one without, with its reason
	Terraform string         `json:"terraform"`
	Old       string         `json:"old"`
	New       string         `json:"new"`
	Work      string         `json:"work"`
	Seconds   float64        `json:"seconds"`
	Timing    []string       `json:"timing"`
	Economy   Economy        `json:"economy"`
	Rounds    int            `json:"search_rounds"`
	Types     []TypeSummary  `json:"types"`
	Findings  []Finding      `json:"findings"`
	Masked    map[string]int `json:"masked"`
	Servable  bool           `json:"-"` // NEW is a checkout or binary `tfcompat serve` can host, so the report can say how to re-run a finding
}

type TypeSummary struct {
	Type      string `json:"type"`
	Configs   int    `json:"configs"`          // configs OLD accepts
	Settable  int    `json:"settable_paths"`   // paths a user can set
	Set       int    `json:"set_paths"`        // ... set in some accepted config
	Optional  int    `json:"optional_paths"`   // paths a user may leave out
	Absent    int    `json:"absent_paths"`     // ... left out, parent present, in some accepted config
	Edited    int    `json:"edited_leaves"`    // settable leaves OLD let us plan an edit of
	Editable  int    `json:"editable_leaves"`  // ... out of those attempted
	Held      int    `json:"held_leaves"`      // computed leaves OLD accepted a typed state value for
	Computed  int    `json:"computed_leaves"`  // ... out of those attempted
	Destroyed int    `json:"destroys_planned"` // destroys OLD planned
	Destroys  int    `json:"destroys_asked"`   // ... out of those attempted: the rest OLD refused itself
	Values    int    `json:"values"`           // leaf values OLD accepted
	Learned   int    `json:"values_learned"`   // ... of which proposed by OLD's own error messages
}

func NewReport(o Options, oldArg, newArg string, obs *Observed) Report {
	findings, masked := judge(obs)
	r := Report{Terraform: obs.Terraform, Old: oldArg, New: newArg, Work: o.Work, Seconds: obs.Elapsed.Seconds(),
		Timing: obs.Timing, Economy: obs.Economy, Rounds: obs.Rounds, Findings: findings, Masked: masked, Servable: len(o.New.Args) == 0}
	if r.Economy.PlanRounds == nil {
		r.Economy.PlanRounds = map[string]int{}
	}
	reached := obs.reached() // (type, path, edited | held) -> OLD accepted a witness doing that
	asked, planned := obs.destroys()
	count := func(typ string, held, all bool) (n int) {
		for t, ok := range reached {
			if t.Type == typ && t.Held == held && (ok || all) {
				n++
			}
		}
		return n
	}
	for _, tc := range append([]*TypeCorpus{obs.Provider}, obs.Types...) {
		p, n, leaves, optional := tc.Prefix(), len(settable(tc.Root)), 0, 0
		for _, q := range sortedKeys(tc.Required) {
			r.Required = append(r.Required, p+"."+q+" — OLD: "+firstLine(tc.Required[q]))
		}
		for _, q := range sortedKeys(tc.PlanOnly) {
			r.PlanOnly = append(r.PlanOnly, p+"."+q+" — OLD: "+firstLine(tc.PlanOnly[q]))
		}
		for _, l := range settable(tc.Root) {
			if l.Optional {
				optional++
			}
			if _, covered := tc.Covers[l.Dotted()]; covered && l.Children == nil && tc.Kind == "resource" {
				leaves++
				if !reached[target{p, l.Dotted(), false}] {
					r.Unedited = append(r.Unedited, p+"."+l.Dotted())
				}
			}
		}
		values, learned := 0, 0
		for path, vs := range tc.Values {
			values += len(vs)
			for _, v := range vs {
				if holdsRendered(tc.Heard[path], string(mustJSON(v))) {
					learned++
				}
			}
		}
		r.Types = append(r.Types, TypeSummary{p, len(tc.Accepted), n, n - len(tc.Unexercised), optional, len(tc.Absent),
			count(p, false, false), leaves, count(p, true, false), count(p, true, true), planned[p], asked[p], values, learned})
	}
	for i := range r.Findings { // JSON lists are lists even when empty
		if r.Findings[i].Witnesses == nil {
			r.Findings[i].Witnesses = []string{}
		}
	}
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	if r.Unedited == nil {
		r.Unedited = []string{}
	}
	if r.Required == nil {
		r.Required = []string{}
	}
	if r.PlanOnly == nil {
		r.PlanOnly = []string{}
	}
	return r
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func (r Report) JSON(w io.Writer) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(r) // a report that cannot be written has no one to tell
}

func (r Report) Text(w io.Writer) {
	fmt.Fprintf(w, "tfcompat — judged by terraform %s in %.1fs after builds (%s)\n  OLD %s\n  NEW %s\n  workspaces under %s/{old,new}/\n", r.Terraform, r.Seconds, strings.Join(r.Timing, ", "), r.Old, r.New, r.Work)
	e := r.Economy
	repeats := []string{}
	for _, ws := range sortedKeys(e.PlanRounds) {
		if e.PlanRounds[ws] > 1 {
			repeats = append(repeats, fmt.Sprintf("%s planned %d times", ws, e.PlanRounds[ws]))
		}
	}
	if len(repeats) == 0 {
		repeats = []string{"every workspace planned once"}
	}
	fmt.Fprintf(w, "  cost: %.1f CPU-seconds; terraform invocations %d (OLD %d, NEW %d), instances planned %d (%d, %d), blocks validated %d (%d, %d); %s\n\n",
		e.CPUSeconds, e.Old.Invocations+e.New.Invocations, e.Old.Invocations, e.New.Invocations, e.Old.Planned+e.New.Planned, e.Old.Planned, e.New.Planned,
		e.Old.Validated+e.New.Validated, e.Old.Validated, e.New.Validated, strings.Join(repeats, ", "))
	fmt.Fprintf(w, "corpus — per type: configs OLD accepts (%d search rounds); settable paths set; optional paths left out; leaves edited; computed leaves held typed in state; destroys OLD planned:\n", r.Rounds)
	for _, t := range r.Types {
		learned := ""
		if t.Learned > 0 {
			learned = fmt.Sprintf(" (%d learned from OLD's errors)", t.Learned)
		}
		fmt.Fprintf(w, "  %-42s %4d configs  set %3d/%-3d  absent %3d/%-3d  edited %3d/%-3d  held %3d/%d  destroyed %3d/%-3d  values %d%s\n", t.Type, t.Configs, t.Set, t.Settable, t.Absent, t.Optional, t.Edited, t.Editable, t.Held, t.Computed, t.Destroyed, t.Destroys, t.Values, learned)
	}
	if len(r.Required) > 0 {
		fmt.Fprintf(w, "  optional paths OLD itself refuses to have absent (required in all but schema), so their becoming required is no change:\n    %s\n", strings.Join(r.Required, "\n    "))
	}
	if len(r.PlanOnly) > 0 {
		fmt.Fprintf(w, "  optional paths OLD refuses to have absent only at plan: it validates a configuration without the path but will not plan one. A user can still have the path absent (on an imported resource, for example), and NEW rejecting such a configuration at validate is still reported:\n    %s\n", strings.Join(r.PlanOnly, "\n    "))
	}
	if len(r.Unedited) > 0 {
		fmt.Fprintf(w, "  leaves no edit of which OLD would accept (one accepted value, or the changed plan refused), so none was judged:\n    %s\n", strings.Join(r.Unedited, "\n    "))
	}
	fmt.Fprintln(w)
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No findings: every settable path of OLD was exercised, and NEW treats all of it as OLD does.")
	}
	for _, f := range r.Findings {
		who := ""
		if n := len(f.Witnesses); n > 0 {
			ws := f.Witnesses
			if n > 3 {
				ws = append(ws[:3:3], fmt.Sprintf("… %d more", n-3))
			}
			who = " — " + strings.Join(ws, ", ")
		}
		fmt.Fprintf(w, "✗ %s  %s  [%s]%s\n      %s\n", f.Kind, f.Type, strings.Join(f.Stages, ","), who, strings.ReplaceAll(f.What, "\n", "\n      "))
	}
	if len(r.Masked) > 0 {
		var parts []string
		for _, k := range sortedKeys(r.Masked) {
			parts = append(parts, fmt.Sprintf("%d in %s", r.Masked[k], k))
		}
		sort.Strings(parts)
		fmt.Fprintf(w, "\nwitnesses with no verdict of their own: %s.\n", strings.Join(parts, "; "))
	}
	if len(r.Findings) > 0 && r.Servable {
		fmt.Fprintf(w, "\n%d findings. To see one again:\n  tfcompat serve %s    # prints an export TF_REATTACH_PROVIDERS=… line; run that, then\n  cd %s/new/<stage> && terraform validate    # or: terraform plan -refresh=false, with -destroy in destroy; parts/<file> is in <stage>-parts-new\n", len(r.Findings), r.New, r.Work)
	} else if len(r.Findings) > 0 {
		fmt.Fprintf(w, "\n%d findings. The workspaces are under %s/new/<stage>.\n", len(r.Findings), r.Work)
	}
}
