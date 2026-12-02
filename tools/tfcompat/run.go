// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package tfcompat reports every way a Terraform provider binary NEW treats
// configurations and state that OLD accepted worse than OLD did, judged by
// running terraform itself against both, offline. Run does the work and
// NewReport says what it found; cmd/tfcompat is the command line around them,
// and tfcompattest runs them from a provider's own tests.
package tfcompat

// The run: OLD is the specification and the factory, NEW is the subject,
// terraform is the judge. A stage is a set of witnesses (and, for plan
// stages, the state each sits on); it is exercised under OLD first — what OLD
// rejects is not something a user could have had, and is dropped — and then
// the survivors, unchanged, under NEW. Both sides go through the same code
// with the provider as the only parameter.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Options struct {
	Old, New  Provider
	Addr      string // registry address both providers are served at
	Terraform string
	Work      string
	// ProviderSeeds are provider blocks for the search to try as well, each a map
	// of attribute to value. They reach settings that are only valid together,
	// which the search cannot find by itself.
	ProviderSeeds []map[string]any
}

// Target names a schema path of a type and how a delta exercises it: edited
// in the configuration, or held typed in state.
type target struct {
	Type, Path string
	Held       bool
}

// Output is a root output over an anchor instance of a type: a tuple of the
// most type-demanding reference expressions over schema paths of it, one per
// line, so that terraform's range says which path NEW no longer offers as OLD
// did. The tuple is marked sensitive when anything in it is — outputs over
// sensitive values must say so — which is why a sensitivity flip shows as a
// plan-time update, never here.
type Output struct {
	Name, Anchor string
	Type         string // the anchor's type prefix
	Sensitive    bool
	Paths, Exprs []string
}

func (o Output) File() string { return "output." + o.Name }

// HCL renders the output and reports the line each path's expression is on.
func (o Output) HCL() (string, lines) {
	p := newPrinter(1)
	p.write(fmt.Sprintf("output %q {\n  value = [\n", o.Name))
	for i, e := range o.Exprs {
		p.lines[p.line] = o.Paths[i]
		p.write("    " + e + ",\n")
	}
	p.write("  ]\n")
	if o.Sensitive {
		p.write("  sensitive = true\n")
	}
	p.write("}\n")
	return p.b.String(), p.lines
}

// pathAt is the schema path whose expression sits on that line, or "".
func (o Output) pathAt(line int) string {
	_, lines := o.HCL()
	return lines[line]
}

// parts are the output taken apart: one output per reference. Terraform
// reports a tuple's first static error and then stops looking, so when NEW
// breaks one reference the others' verdicts are only known this way.
func (o Output) parts() []Output {
	out := make([]Output, len(o.Paths))
	for i := range o.Paths {
		out[i] = Output{Name: fmt.Sprintf("%s_%d", o.Name, i), Anchor: o.Anchor, Type: o.Type, Sensitive: o.Sensitive, Paths: o.Paths[i : i+1], Exprs: o.Exprs[i : i+1]}
	}
	return out
}

// Prior is the state a live witness is planned over: the schema version it
// claims, its attribute values and their sensitivity, as fabricated from OLD.
type Prior struct {
	Version          int64
	Attrs, Sensitive any
}

type Stage struct {
	Name      string
	Plan      bool
	Destroy   bool      `json:",omitempty"` // a plan stage that plans the destroy of State
	Witnesses []Witness // the first is always the provider's minimal block
	Outputs   []Output
	State     map[string]Prior  // by address; plan stages only
	PartOf    map[string]string `json:",omitempty"` // in a parts stage: part file -> the composite (in the stage it takes apart) it came from
}

// all is every stage there is a verdict on: OLD's, and the parts NEW provoked.
func (obs *Observed) all() []*Exercised {
	return append(append([]*Exercised{}, obs.Stages...), obs.Further...)
}

// witness finds the stage's witness by file name.
func (st *Stage) witness(file string) (Witness, bool) {
	for _, w := range st.Witnesses {
		if w.File() == file {
			return w, true
		}
	}
	return Witness{}, false
}

// Pass is what terraform said about a stage under one provider.
type Pass struct {
	Rejected map[string][]Diag
	Changes  map[string]Change
	Live     map[string]bool // the witness files still standing at the end
}

type Exercised struct {
	*Stage
	Old Pass
	New Pass `json:"-"` // not part of OLD's observation
}

// Observed is, once ObserveOld returns, everything learnt from and fabricated
// for OLD — its corpus, every stage laid out, and OLD's verdict on each — and
// nothing else: plain data, a pure function of the OLD provider (binary,
// arguments and environment, the inherited environment included), the
// registry address, the provider seeds, the terraform that judged and this tool,
// which is what would let it be stored and reused. ObserveNew fills in NEW's passes beside
// it, and on a pair where NEW objects to a composite, appends the stages that
// take it apart (asking OLD first, briefly, as everywhere).
type Observed struct {
	Terraform string // version of the judging terraform
	Tool      string // version of this module
	Provider  *TypeCorpus
	Types     []*TypeCorpus // resources and data sources
	Rounds    int
	Stages    []*Exercised
	Further   []*Exercised  `json:"-"` // the parts NEW's objections had laid, OLD's pass on them included: provoked by NEW, so not observation of OLD
	Timing    []string      `json:"-"` // bookkeeping of this run, not observation
	Elapsed   time.Duration `json:"-"`
	Economy   Economy       `json:"-"`
}

// Economy is what a run asked of terraform and the providers — the figures
// its cost follows, which unlike wall-clock time barely move with machine load.
type Economy struct {
	Old        Asked          `json:"old"`
	New        Asked          `json:"new"`
	PlanRounds map[string]int `json:"plan_rounds"` // per workspace (side/stage): plan invocations until one succeeded
	CPUSeconds float64        `json:"cpu_seconds"` // user+system time of this process and every child it reaped during the run: the tool, terraform and both providers
}

// Asked is one side's share: terraform processes started, resource and data
// blocks put through validate and instances put through plan, every pass and
// round counted.
type Asked struct {
	Invocations int `json:"terraform_invocations"`
	Validated   int `json:"blocks_validated"`
	Planned     int `json:"instances_planned"`
}

type runner struct {
	o        Options
	roots    map[string]*Node // type prefix -> schema root
	provider *TypeCorpus
	mu       sync.Mutex
	spaces   []*workspace // every workspace the run made, for the economy tally
}

// workspaceAt makes a workspace under the work directory and remembers it.
func (r *runner) workspaceAt(rel string, host *Host) (*workspace, error) {
	ws, err := newWorkspace(r.o.Terraform, filepath.Join(r.o.Work, rel), host, r.o.Addr)
	if err == nil {
		r.mu.Lock()
		r.spaces = append(r.spaces, ws)
		r.mu.Unlock()
	}
	return ws, err
}

func (r *runner) economy() Economy {
	e := Economy{PlanRounds: map[string]int{}}
	for _, ws := range r.spaces {
		rel, _ := filepath.Rel(r.o.Work, ws.Dir)
		side := &e.Old
		if strings.HasPrefix(rel, "new") {
			side = &e.New
		}
		side.Invocations += ws.Runs
		side.Validated += ws.Validated
		side.Planned += ws.Planned
		if ws.PlanRounds > 0 {
			e.PlanRounds[rel] = ws.PlanRounds
		}
	}
	return e
}

// toolVersion is this module's version as the Go toolchain recorded it.
func toolVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
		return info.Main.Version
	}
	return ""
}

// cpuSeconds is the user+system time consumed so far by this process and the
// children it has reaped.
func cpuSeconds() float64 {
	var total float64
	for _, who := range []int{syscall.RUSAGE_SELF, syscall.RUSAGE_CHILDREN} {
		var ru syscall.Rusage
		if syscall.Getrusage(who, &ru) == nil {
			total += float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
		}
	}
	return total
}

// Run observes OLD — which is everything the tool learns and fabricates, and
// depends on nothing but OLD, the seeds, terraform and the tool itself — then puts what
// OLD left standing to NEW, and tallies the cost. Judging is NewReport's.
func Run(o Options) (*Observed, error) {
	start, cpuStart := time.Now(), cpuSeconds()
	r := &runner{o: o, roots: map[string]*Node{}}
	for _, side := range []string{"old", "new"} {
		if err := os.MkdirAll(filepath.Join(o.Work, side), 0o755); err != nil {
			return nil, err
		}
	}
	obs, err := r.observeOld()
	if err != nil {
		return nil, err
	}
	if err := r.observeNew(obs); err != nil {
		return nil, err
	}
	obs.Elapsed = time.Since(start)
	obs.Economy = r.economy() // every provider this run started has been killed and reaped by now (go-plugin's Kill waits for that), so their time is in the children's
	obs.Economy.CPUSeconds = cpuSeconds() - cpuStart
	return obs, nil
}

// ObserveOld is the first half of Run by itself: OLD's observation, with no
// NEW in sight.
func ObserveOld(o Options) (*Observed, error) {
	if err := os.MkdirAll(filepath.Join(o.Work, "old"), 0o755); err != nil {
		return nil, err
	}
	return (&runner{o: o, roots: map[string]*Node{}}).observeOld()
}

// ObserveNew is the second half: NEW, as o names it, held to an observation
// of OLD, which gains NEW's passes and nothing else.
func ObserveNew(o Options, obs *Observed) error {
	version, err := CheckTerraform(o.Terraform)
	if err != nil {
		return err
	}
	if version != obs.Terraform { // a verdict is terraform's: both halves need the same one
		return fmt.Errorf("OLD was observed under terraform %s, so NEW cannot be judged under terraform %s", obs.Terraform, version)
	}
	for _, side := range []string{"new", "old"} { // old too: what NEW objects to in a composite, OLD is asked in parts first
		if err := os.MkdirAll(filepath.Join(o.Work, side), 0o755); err != nil {
			return err
		}
	}
	return (&runner{o: o, roots: map[string]*Node{}}).observeNew(obs)
}

func (r *runner) lap(obs *Observed, what string, from time.Time) {
	obs.Timing = append(obs.Timing, fmt.Sprintf("%s %.1fs", what, time.Since(from).Seconds()))
}

// observeOld reads OLD's schema, searches for the corpus, lays out every
// stage and runs each under OLD: the specification NEW will be held to.
func (r *runner) observeOld() (*Observed, error) {
	version, err := CheckTerraform(r.o.Terraform)
	if err != nil {
		return nil, err
	}
	o, obs := r.o, &Observed{Terraform: version, Tool: toolVersion()}
	lap := func(what string, from time.Time) { r.lap(obs, what, from) }
	// The search's provider runs in a directory of its own, where the files
	// its rounds name are put (placeholders).
	searchP := o.Old
	searchP.Dir = filepath.Join(o.Work, "old", "search")
	if err := os.MkdirAll(searchP.Dir, 0o755); err != nil {
		return nil, err
	}
	old, err := StartHost(searchP, o.Addr, searchP.Dir+".sock")
	if err != nil {
		return nil, err
	}
	defer old.Close()

	// OLD's protocol schema is the only thing read rather than run.
	t := time.Now()
	ws, err := r.workspaceAt(filepath.Join("old", "schema"), old)
	if err != nil {
		return nil, err
	}
	schema, err := ws.Schemas(o.Addr)
	if err != nil {
		return nil, err
	}
	if u := schema.Unsupported(); len(u) > 0 {
		return nil, fmt.Errorf("OLD declares %v, which tfcompat has no witnesses for", u)
	}
	obs.Provider = &TypeCorpus{Kind: "provider", Type: filepath.Base(o.Addr), Root: (&typeSchema{}).Root(), Seeds: o.ProviderSeeds}
	if schema.Provider != nil {
		obs.Provider.Root = schema.Provider.Root()
	}
	r.provider = obs.Provider
	for _, name := range sortedKeys(schema.ResourceSchemas) {
		s := schema.ResourceSchemas[name]
		obs.Types = append(obs.Types, &TypeCorpus{Kind: "resource", Type: name, Version: s.Version, Root: s.Root()})
	}
	for _, name := range sortedKeys(schema.DataSourceSchemas) {
		obs.Types = append(obs.Types, &TypeCorpus{Kind: "data", Type: name, Root: schema.DataSourceSchemas[name].Root()})
	}
	for _, tc := range append([]*TypeCorpus{obs.Provider}, obs.Types...) {
		r.roots[tc.Prefix()] = tc.Root
	}
	lap("schema", t)

	// Search: every resource and data source together (validate needs no
	// provider block), then the provider block. Terraform only checks a
	// provider configuration some block uses, and fully only at plan, so each
	// candidate carries an accepted resource configured through it and OLD
	// plans them; with no resource type, a data source and validate must do.
	t = time.Now()
	mk := func(name string) (*workspace, error) {
		return r.workspaceAt(filepath.Join("old", name), old)
	}
	validating := func(ws *workspace) error { return ws.Validate() }
	planning := func(ws *workspace) error { _, err := ws.Plan(); return err }
	if obs.Rounds, err = search(obs.Types, mk, validating); err != nil {
		return nil, err
	}
	accept, providerPlanned := validating, false
	for _, tc := range obs.Types {
		if c := obs.Provider.Companion; len(tc.Accepted) > 0 && (c == nil || c.Kind == "data" && tc.Kind == "resource") {
			obs.Provider.Companion, obs.Provider.CompRoot = &tc.Accepted[0], tc.Root
		}
	}
	if c := obs.Provider.Companion; c != nil && c.Kind == "resource" {
		accept, providerPlanned = planning, true
	}
	if _, err := search([]*TypeCorpus{obs.Provider}, mk, accept); err != nil {
		return nil, err
	}
	if len(obs.Provider.Accepted) == 0 {
		return nil, fmt.Errorf("OLD accepts no provider configuration tfcompat can propose (tried: %v)", obs.Provider.Tried[""])
	}
	providerMin := obs.Provider.Accepted[0]
	old.Close()
	lap(fmt.Sprintf("search (%d rounds)", obs.Rounds), t)
	newStage := func(name string, plan bool) *Stage {
		return &Stage{Name: name, Plan: plan, Witnesses: []Witness{providerMin}, State: map[string]Prior{}, PartOf: map[string]string{}}
	}

	byType := map[string]*TypeCorpus{}
	for _, tc := range obs.Types {
		byType[tc.Prefix()] = tc
	}
	t = time.Now()
	vEx, fEx, err := r.shapesUnderOld(obs, newStage, providerPlanned)
	if err != nil {
		return nil, err
	}
	lap("old: validate+fresh", t)

	// OLD may validate a configuration and still refuse to plan it. The plan stages
	// cannot use it, so whatever only it sets or leaves out would go unchecked. Its
	// type is searched again, keeping only what OLD also plans. Planning costs far
	// more than validating, so only these types are searched that way.
	var refusing []*TypeCorpus
	var before []TypeCorpus
	for _, tc := range obs.Types {
		var planned []map[string]any
		refused := false
		for _, w := range tc.Accepted {
			if d := fEx.Old.Rejected[w.File()]; len(d) > 0 && d[0].Severity != Masked {
				refused = true
			} else if _, ok := fEx.Old.Changes[w.File()]; ok {
				planned = append(planned, w.Config)
			}
		}
		if refused {
			refusing, before = append(refusing, tc), append(before, *tc)
			tc.Seeds = planned // adding to one of these may be the only way to find the rest
		}
	}
	if len(refusing) > 0 {
		t = time.Now()
		if old, err = StartHost(searchP, o.Addr, searchP.Dir+".sock"); err != nil {
			return nil, err
		}
		defer old.Close()
		rounds, err := search(refusing, func(name string) (*workspace, error) {
			ws, err := mk(name + "-planned")
			if err == nil {
				err = ws.WriteWitness(providerMin, obs.Provider.Root)
			}
			return ws, err
		}, func(ws *workspace) error {
			if err := validating(ws); err != nil { // on its own first, so that each refusal records whether validate or plan made it
				return err
			}
			return planning(ws)
		})
		if err != nil {
			return nil, err
		}
		old.Close()
		for i, tc := range refusing {
			if len(tc.Accepted) == 0 { // OLD plans nothing of this type: the first search's result still lets NEW be checked at validate
				*tc = before[i]
			}
		}
		obs.Rounds += rounds
		lap(fmt.Sprintf("search by plan (%d rounds)", rounds), t)
		t = time.Now()
		if vEx, fEx, err = r.shapesUnderOld(obs, newStage, providerPlanned); err != nil {
			return nil, err
		}
		lap("old: validate+fresh again", t)
	}

	// live: from OLD's create plans, every structural config over the state
	// it would leave behind — at rest, with each computed leaf its plan left
	// unknown held at a typed value, since a computed leaf's type only matters
	// in state — and, per config that first covers some leaves, those leaves
	// edited together: all to their first other accepted value, all to their
	// second, and the optional ones OLD ever has absent removed, each over
	// that config's state with every computed leaf typed, which is the state
	// a real user edits against. A changed value is all a plan modifier or a
	// plan-time rule responds to. These are composites: where OLD objects to
	// one, the deltas it points at are asked alone and the rest again.
	t = time.Now()
	live := newStage("live", true)
	for _, tc := range obs.Types {
		if tc.Kind != "resource" {
			continue
		}
		rests, edits := 0, 0
		for _, w := range tc.Accepted {
			c, ok := fEx.Old.Changes[w.File()]
			if !ok {
				continue // not structural, or OLD could not plan it: reported
			}
			var holds []Delta
			for _, p := range unknownLeaves(c.Change.AfterUnknown, tc.Root) {
				holds = append(holds, Delta{Path: p, Held: true})
			}
			rw := tc.vary(fmt.Sprintf("r%d", rests), w, holds...)
			rests++
			live.Witnesses = append(live.Witnesses, rw)
			live.State[rw.File()] = r.stateFor(tc, c, rw)
		}
		leaves := map[string][]*Node{} // covering config -> the settable leaves it was first to set
		for _, n := range settable(tc.Root) {
			if name, ok := tc.Covers[n.Dotted()]; ok && n.Children == nil {
				leaves[name] = append(leaves[name], n)
			}
		}
		for _, w := range tc.Accepted { // in acceptance order, so names are stable
			c, ok := fEx.Old.Changes[w.File()]
			if !ok || len(leaves[w.Name]) == 0 {
				continue
			}
			// Two packs: every leaf to its first other accepted value; then the
			// optional leaves OLD ever has absent removed and the rest to their
			// second value. Probes are judged at validate only, never edited
			// to: an edit is a user's move, and no user types the 4097-char string.
			var packs [2][]Delta
			for _, n := range leaves[w.Name] {
				edge := map[string]bool{}
				for _, v := range probes(n) {
					edge[string(mustJSON(v))] = true
				}
				_, removable := tc.Absent[n.Dotted()] // where OLD never has it absent, it said why during the search
				cur, k := present(tc.Root, w.Config, n.Path), 0
				for _, v := range tc.Values[n.Dotted()] {
					if k < 2 && (k != 1 || !removable) && string(mustJSON(v)) != string(mustJSON(cur)) && !edge[string(mustJSON(v))] {
						packs[k] = append(packs[k], Delta{Path: n.Dotted(), Value: v})
						k++
					}
				}
				if removable {
					packs[1] = append(packs[1], Delta{Path: n.Dotted(), Absent: true})
				}
			}
			for _, deltas := range packs {
				if len(deltas) == 0 {
					continue
				}
				ew := tc.vary(fmt.Sprintf("e%d", edits), w, deltas...)
				edits++
				live.Witnesses = append(live.Witnesses, ew)
				live.State[ew.File()] = r.stateFor(tc, c, ew)
			}
		}
	}
	lEx, err := r.underOld(live)
	if err != nil {
		return nil, err
	}
	obs.Stages = []*Exercised{vEx, fEx, lEx}
	pEx, err := r.takeApart(lEx, "old", fEx, byType)
	if err != nil {
		return nil, err
	}
	if pEx != nil {
		obs.Stages = append(obs.Stages, pEx)
	}
	lap("old: live", t)

	// destroy: everything OLD updated or left alone at live, parts included,
	// planned as a destroy over the state that plan leaves, every computed leaf
	// typed. A rule against destroying reads state, and the state such a rule
	// lets through may only exist after an edit: the search sets protection to
	// its default, on, so turning it off is something live does. The block stays
	// in place because terraform gives a refusal of a resource with no block
	// neither file nor address, which would refuse the whole workspace. What OLD
	// refuses here no user could run, so like all OLD rejects it is not put to
	// NEW. Witnesses keep their names, unique across live and its parts, and
	// have no deltas: a destroy has nothing to take apart.
	t = time.Now()
	destroy := newStage("destroy", true)
	destroy.Destroy = true
	for _, ex := range obs.Stages[2:] { // live and its parts
		for _, w := range ex.Witnesses[1:] {
			c := ex.Old.Changes[w.File()]
			if a := c.Action(); a == "no-op" || a == "update" {
				tc := byType[typeOf(w.File())]
				dw := tc.witness(w.Name, w.Config)
				destroy.Witnesses = append(destroy.Witnesses, dw)
				destroy.State[dw.File()] = settled(tc, c, typedFill)
			}
		}
	}
	dEx, err := r.underOld(destroy)
	if err != nil {
		return nil, err
	}
	obs.Stages = append(obs.Stages, dEx)
	lap("old: destroy", t)
	return obs, nil
}

// shapesUnderOld builds the validate and fresh stages from what the search
// accepted, and runs both under OLD.
func (r *runner) shapesUnderOld(obs *Observed, newStage func(name string, plan bool) *Stage, providerPlanned bool) (vEx, fEx *Exercised, err error) {
	// The structural configurations of a type are its minimal one and the
	// first to set, and the first to omit, each path: the shapes. The rest of
	// what the search accepted are further values of leaves, which validators
	// see at validate; they are not planned.
	structural := map[string]bool{}
	for _, tc := range obs.Types {
		structural[tc.Prefix()+".min"] = true
		for _, covered := range []map[string]string{tc.Covers, tc.Absent} {
			for _, name := range covered {
				structural[tc.Prefix()+"."+name] = true
			}
		}
	}

	// validate: each type's minimal config as anchor for one output holding
	// every type-demanding reference over it, every data source config, the
	// value packs, the lone removals and the configs OLD will not plan. fresh: the structural
	// resource configs planned from nothing — also the state factory — with
	// the provider variants, each configuring a companion. Both sides run
	// both; OLD's validate pass can only agree with its own search, and the
	// run stops if it does not.
	validate, fresh := newStage("validate", false), newStage("fresh", true)
	if providerPlanned { // provider variants are judged where terraform checks them
		fresh.Witnesses = append(fresh.Witnesses, obs.Provider.Accepted[1:]...)
	} else {
		validate.Witnesses = append(validate.Witnesses, obs.Provider.Accepted[1:]...)
	}
	for ti, tc := range obs.Types {
		for i, w := range tc.Accepted {
			switch {
			case tc.Kind == "resource" && structural[w.File()]:
				fresh.Witnesses = append(fresh.Witnesses, w)
				if i == 0 {
					validate.Witnesses = append(validate.Witnesses, w) // the anchor
				}
			default:
				validate.Witnesses = append(validate.Witnesses, w)
			}
		}
		validate.Witnesses = append(validate.Witnesses, tc.Unplanned...)
		if len(tc.Accepted) == 0 {
			continue
		}
		anchor := tc.Accepted[0].File()
		refs := refs(tc.Root, anchor)
		out := Output{Name: fmt.Sprintf("t%d", ti), Anchor: anchor, Type: tc.Prefix()}
		for _, p := range sortedPaths(refs) {
			out.Paths, out.Exprs = append(out.Paths, p), append(out.Exprs, refs[p].Expr)
			out.Sensitive = out.Sensitive || refs[p].Sensitive
		}
		if len(out.Paths) > 0 {
			validate.Outputs = append(validate.Outputs, out)
		}
	}
	var vErr, fErr error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); vEx, vErr = r.underOld(validate) }()
	go func() { defer wg.Done(); fEx, fErr = r.underOld(fresh) }()
	wg.Wait()
	if err := either(vErr, fErr); err != nil {
		return nil, nil, err
	}
	// Everything in validate OLD already accepted during the search, and the
	// outputs need no values, so OLD rejecting anything here is this tool's
	// mistake, not a property of the providers.
	for _, file := range sortedKeys(vEx.Old.Rejected) {
		return nil, nil, fmt.Errorf("OLD rejects %s, which it accepted during the search: %s", file, vEx.Old.Rejected[file][0])
	}
	return vEx, fEx, nil
}

// stateFor fabricates the prior state a live witness is planned over, from
// OLD's create plan of its base: the planned values, with the computed
// leaves the plan left unknown held typed — all of them under an edit, the
// ones its deltas name under a hold, none otherwise — and sensitivity as OLD
// planned it.
func (r *runner) stateFor(tc *TypeCorpus, c Change, w Witness) Prior {
	holds, edits := map[string]bool{}, false
	for _, d := range w.Deltas {
		if d.Held {
			holds[d.Path] = true
		} else {
			edits = true
		}
	}
	fill := func(n *Node) any {
		if edits || holds[n.Dotted()] {
			return typedFill(n)
		}
		return nil
	}
	return settled(tc, c, fill)
}

// settled is the state a plan of OLD's leaves, its unknown leaves as fill says.
func settled(tc *TypeCorpus, c Change, fill func(*Node) any) Prior {
	return Prior{tc.Version, encodeDynamic(settle(c.Change.After, c.Change.AfterUnknown, tc.Root, false, fill), tc.Root), c.Change.AfterSensitive}
}

// takeApart is the one parts driver, for either side. What the side running
// a stage objects to in a composite — errors on it; plans to replace where
// the baseline does not (under OLD any replacement, under NEW one OLD did not
// plan); an output tuple it rejects, of which terraform reports only the
// first failing element — is asked again in parts: the deltas terraform
// points at alone, the remainder together, laid in a parts workspace beside
// the stage and planned by OLD (and, on NEW's side, then by NEW). And again
// while a remainder is still objected to. A composite is taken apart once;
// every replacement is strictly smaller, so the depth is bounded by the
// widest composite, and past that bound the run stops with its own name on
// the bug rather than loop. Under OLD a composite taken apart no longer
// stands (NEW is asked its parts instead); under NEW it stays, and the judge
// lets its parts speak for it. One economy: an edit composite NEW objects to
// while pointing at nothing, whose base at rest NEW objects to the same way,
// is not taken apart — the state itself is what NEW cannot read, the rest
// witness's parts say so leaf by leaf, and exploding every edit of the type
// would cost a red run more than the whole green run.
func (r *runner) takeApart(ex *Exercised, side string, fresh *Exercised, byType map[string]*TypeCorpus) (*Exercised, error) {
	suffix := "-parts"
	if side == "new" {
		suffix = "-parts-new"
	}
	parts := &Stage{Name: ex.Name + suffix, Plan: ex.Plan, Witnesses: []Witness{ex.Witnesses[0]}, State: map[string]Prior{}, PartOf: map[string]string{}}
	taken := map[string]bool{}
	bound := 2
	for _, w := range ex.Witnesses {
		bound = max(bound, len(w.Deltas))
	}
	objected := func(e *Exercised, w Witness) (named map[int][]Diag, swept map[int]bool) {
		tc := byType[typeOf(w.File())]
		change := func(m map[string]Change) *Change {
			if c, ok := m[w.File()]; ok {
				return &c
			}
			return nil
		}
		if side == "old" {
			return objection(w, tc.Root, e.Old.Rejected[w.File()], change(e.Old.Changes), nil)
		}
		return objection(w, tc.Root, e.New.Rejected[w.File()], change(e.New.Changes), change(e.Old.Changes))
	}
	atNothing := func(w Witness, named map[int][]Diag, swept map[int]bool) bool {
		return len(named) == 0 && len(swept) == len(w.Deltas) && len(swept) > 0
	}
	// A composite that only holds state and is objected to as a whole, nothing
	// pointed at, is first asked again with nothing held: if that stands, the
	// held leaves are asked one by one next round; if it falls too, the state
	// itself is what the side cannot take, and no single leaf would say more.
	type deferral struct {
		composite string
		singles   []Witness
	}
	deferred := map[string]deferral{} // by the nothing-held part's file
	rejectedBy := func(e *Exercised, file string) bool {
		rej := e.Old.Rejected[file]
		if side == "new" {
			rej = e.New.Rejected[file]
		}
		for _, d := range rej {
			if d.Severity != Masked {
				return true
			}
		}
		return false
	}
	gather := func(e *Exercised) []Witness {
		var out []Witness
		for _, file := range sortedKeys(deferred) {
			d := deferred[file]
			if _, laid := e.witness(file); !laid {
				continue
			}
			if !rejectedBy(e, file) {
				for _, p := range d.singles {
					parts.PartOf[p.File()] = d.composite
					out = append(out, p)
				}
			}
			delete(deferred, file)
		}
		anchors := map[string]bool{}
		if side == "new" {
			for _, o := range e.Outputs {
				if rej := e.New.Rejected[o.File()]; len(rej) > 0 && len(o.Paths) > 1 && rej[0].Severity != Masked && !taken[o.File()] {
					taken[o.File()] = true
					for _, p := range o.parts() {
						parts.Outputs = append(parts.Outputs, p)
						parts.PartOf[p.File()] = o.File()
					}
					anchors[o.Anchor] = true
				}
			}
		}
		restUnreadable := map[string]bool{} // base -> NEW objects to its rest witness pointing at nothing
		if side == "new" {
			for _, w := range e.Witnesses {
				if len(w.Deltas) > 0 && w.Deltas[0].Held && e.Old.Live[w.File()] {
					if named, swept := objected(e, w); atNothing(w, named, swept) {
						restUnreadable[typeOf(w.File())+"."+w.Base] = true
					}
				}
			}
		}
		for _, w := range e.Witnesses[1:] {
			if anchors[w.File()] {
				out = append(out, w) // an anchor rides along unchanged for its outputs' parts
			}
			tc := byType[typeOf(w.File())]
			if len(w.Deltas) == 0 || tc == nil || taken[w.File()] || side == "new" && !e.Old.Live[w.File()] {
				continue
			}
			named, swept := objected(e, w)
			if len(named)+len(swept) == 0 {
				continue
			}
			if side == "new" && !w.Deltas[0].Held && atNothing(w, named, swept) && restUnreadable[typeOf(w.File())+"."+w.Base] {
				continue
			}
			// both kinds are asked alone: what was named is demonstrated, what was swept is answered
			base := Witness{Kind: w.Kind, Type: w.Type, Name: w.Base, Config: tc.config(w.Base)}
			expanded := expand(tc, base, w, named, swept)
			if len(expanded) == 0 {
				continue
			}
			taken[w.File()] = true
			if side == "old" {
				e.Old.Live[w.File()] = false // taken apart: its parts stand for it, and NEW is asked those
			}
			if last := expanded[len(expanded)-1]; w.Deltas[0].Held && len(last.Deltas) == 0 && atNothing(w, named, swept) {
				deferred[last.File()] = deferral{w.File(), expanded[:len(expanded)-1]}
				expanded = expanded[len(expanded)-1:]
			}
			for _, p := range expanded {
				parts.PartOf[p.File()] = w.File()
				out = append(out, p)
			}
		}
		return out
	}
	var pEx *Exercised
	pending := gather(ex)
	for iter := 0; len(pending) > 0; iter++ {
		if iter > bound {
			return nil, fmt.Errorf("the parts of a composite in %s were still being taken apart after %d rounds; this is a bug in tfcompat, not a property of the providers", ex.Name, bound)
		}
		for _, p := range pending {
			if tc := byType[typeOf(p.File())]; ex.Plan && fresh != nil && tc != nil && p.Base != "" {
				parts.State[p.File()] = r.stateFor(tc, fresh.Old.Changes[tc.Prefix()+"."+p.Base], p)
			}
		}
		parts.Witnesses = append(parts.Witnesses, pending...)
		var err error
		if pEx, err = r.underOld(parts); err != nil {
			return nil, err
		}
		if side == "new" {
			if err := r.underNew(pEx); err != nil {
				return nil, err
			}
		}
		pending = gather(pEx)
	}
	return pEx, nil
}

// observeNew puts every stage's survivors, unchanged, to NEW. The stages are
// independent of one another by now, so they run side by side.
func (r *runner) observeNew(obs *Observed) error {
	t := time.Now()
	r.provider = obs.Provider
	for _, tc := range append([]*TypeCorpus{obs.Provider}, obs.Types...) {
		r.roots[tc.Prefix()] = tc.Root
	}
	errs := make([]error, len(obs.Stages))
	var wg sync.WaitGroup
	wg.Add(len(obs.Stages))
	for i, ex := range obs.Stages {
		go func() { defer wg.Done(); errs[i] = r.underNew(ex) }()
	}
	wg.Wait()
	if err := either(errs...); err != nil {
		return err
	}
	// What NEW objects to in a composite is asked again in parts, by the same
	// driver that took OLD's apart; the parts stand beside OLD's observation,
	// never in it.
	byType := map[string]*TypeCorpus{}
	for _, tc := range obs.Types {
		byType[tc.Prefix()] = tc
	}
	var fresh *Exercised
	for _, ex := range obs.Stages {
		if ex.Name == "fresh" {
			fresh = ex
		}
	}
	obs.Further = nil
	for _, ex := range obs.Stages {
		pEx, err := r.takeApart(ex, "new", fresh, byType)
		if err != nil {
			return err
		}
		if pEx != nil {
			obs.Further = append(obs.Further, pEx)
		}
	}
	r.lap(obs, "new", t)
	return nil
}

// typedFill is a value of the right shape for a computed node held in state:
// a leaf's first dictionary value, or an object with every member filled.
func typedFill(n *Node) any {
	if n.Children == nil {
		return minimal(n)
	}
	o := map[string]any{}
	for k, c := range n.Children {
		o[k] = typedFill(c)
	}
	return wrap(n, o)
}

// unknownLeaves lists the schema paths a create plan leaves unknown: computed
// leaves, and computed objects unknown as a whole.
func unknownLeaves(unknown any, node *Node) []string {
	var out []string
	switch u := unknown.(type) {
	case bool:
		if u && node != nil && len(node.Path) > 0 {
			out = append(out, node.Dotted())
		}
	case map[string]any:
		for _, k := range sortedKeys(u) {
			if node != nil && node.Children != nil {
				if node.Nesting == "map" && node.Children[k] == nil {
					out = append(out, unknownLeaves(u[k], element(node))...)
				} else {
					out = append(out, unknownLeaves(u[k], node.Children[k])...)
				}
			}
		}
	case []any:
		for _, v := range u {
			out = append(out, unknownLeaves(v, element(node))...)
		}
	}
	return dedupe(out)
}

// underOld runs a stage under OLD, against a provider process of its own.
// What OLD rejects here is not something a user could have had; OLD dying or
// terraform refusing the workspace wholesale leaves nothing to hold NEW to.
func (r *runner) underOld(st *Stage) (*Exercised, error) {
	ex := &Exercised{Stage: st}
	ws, err := r.workspace("old", r.o.Old, st, func(string) bool { return true })
	if err != nil {
		return nil, err
	}
	defer ws.host.Close()
	if ex.Old, err = pass(ws, st.Plan); err != nil {
		return nil, err
	}
	if diags, crashed := ex.Old.Rejected[Crashed]; crashed {
		return nil, fmt.Errorf("OLD's provider exited during %s, so that stage could not be exercised: %v", st.Name, diags)
	}
	if diags, whole := ex.Old.Rejected[Wholesale]; whole {
		return nil, fmt.Errorf("%s under OLD: an error terraform attributes to no witness: %v", st.Name, diags)
	}
	return ex, nil
}

// underNew runs what OLD left standing of a stage, unchanged, under NEW.
func (r *runner) underNew(ex *Exercised) error {
	ws, err := r.workspace("new", r.o.New, ex.Stage, func(f string) bool { return ex.Old.Live[f] })
	if err != nil {
		return err
	}
	defer ws.host.Close()
	if ex.New, err = pass(ws, ex.Plan); err != nil {
		return err
	}
	return ws.Restore() // NEW's workspaces are for re-running by hand; OLD's stay peeled, showing what was set aside
}

func pass(ws *workspace, plan bool) (Pass, error) {
	p := Pass{Rejected: ws.Rejected}
	var err error
	if plan {
		p.Changes, err = ws.Plan()
	} else {
		err = ws.Validate()
	}
	p.Live = ws.Live()
	return p, err
}

// workspace lays a stage out on disk for one side, keeping only the files
// keep admits, with a freshly started provider to serve it.
func (r *runner) workspace(side string, p Provider, st *Stage, keep func(string) bool) (*workspace, error) {
	ws, err := r.workspaceAt(filepath.Join(side, st.Name), nil)
	if err != nil {
		return nil, err
	}
	p.Dir = ws.Dir // as terraform runs a provider where terraform runs: a relative path the provider opens is found there
	if ws.host, err = StartHost(p, r.o.Addr, ws.Dir+".sock"); err != nil {
		return nil, err
	}
	if st.Plan {
		ws.State, ws.Destroy = newState(r.o.Addr), st.Destroy
	}
	providerMin := st.Witnesses[0].File()
	for _, w := range st.Witnesses {
		f := w.File()
		if !keep(f) {
			continue
		}
		if err := ws.WriteWitness(w, r.roots[typeOf(f)]); err != nil {
			return nil, err
		}
		if f != providerMin {
			ws.Deps[providerMin] = append(ws.Deps[providerMin], f)
		}
		if u, root := r.provider.uses(w); u != nil { // an aliased provider block is only judged if something uses it
			if err := ws.WriteWitness(*u, root); err != nil {
				return nil, err
			}
			ws.Deps[f] = append(ws.Deps[f], u.File())
			ws.Deps[u.File()] = append(ws.Deps[u.File()], f) // and a provider block nothing uses goes unjudged
		}
		if h, ok := st.State[f]; ok {
			ws.State.Add(f, h.Version, h.Attrs, h.Sensitive)
		}
	}
	for _, o := range st.Outputs {
		if keep(o.File()) && keep(o.Anchor) {
			hcl, _ := o.HCL()
			if err := ws.Write(o.File(), hcl); err != nil {
				return nil, err
			}
			ws.Deps[o.Anchor] = append(ws.Deps[o.Anchor], o.File())
		}
	}
	return ws, nil
}

func either(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
