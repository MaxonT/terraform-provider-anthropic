// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package tfcompattest runs tfcompat from a Go test: given any
// terraform-plugin-framework provider and, per case, a change to it, it
// serves the provider as released (OLD) and as changed (NEW) from the test
// binary itself — no go build, no second module — runs the real pipeline
// between them with the terraform on PATH, and checks that tfcompat says
// exactly what the case expects: these findings and no others, or silence.
//
//	func TestCompat(t *testing.T) {
//		tfcompattest.Run(t, internal.NewProvider("0.0.0"), []tfcompattest.Case{
//			{Name: "unchanged"}, // OLD against itself: nothing found, nothing left unexercised
//			{Name: "description_removed",
//				Change: tfcompattest.Resource("anthropic_beta_environment", func(s *rschema.Schema) { delete(s.Attributes, "description") }),
//				Want: []tfcompattest.Want{
//					{Kind: "rejected", Type: "anthropic_beta_environment", Stage: "validate", Text: `"description" is not expected`},
//					{Kind: "reference", Type: "anthropic_beta_environment", Text: `named "description"`}}},
//		})
//	}
package tfcompattest

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"tfcompat"
)

// Case is one change to the base provider and everything tfcompat says about
// it. Want is exact — every finding must be wanted and every want found — so
// the table documents all the tool says about each change, and a change that
// starts saying more fails. Masked admits witnesses left without a verdict
// (NEW rejects the type's anchor, or the provider block itself). The zero
// Change is the identity: NEW is the base, and the case passes only if OLD
// against itself is fully exercised and silent.
type Case struct {
	Name   string
	Change Change
	Masked bool
	Want   []Want
}

// Want is one finding: Kind (rejected, reference, worse, values,
// provider_exited or uncovered) on Type (a resource type, data.TYPE, or
// provider), seen at Stage (validate, fresh, live or destroy; empty for
// any), its text containing Text — terraform's own words, or the path. Run a
// case with -v to read the report the wants are copied from.
type Want struct{ Kind, Type, Stage, Text string }

// terraformOrSkip is the terraform on PATH, or a skip that says why there is
// none to run: not on PATH, or on PATH and unable to run (a shim that fetches
// terraform on first use cannot, without a network). A terraform too old to
// judge fails the test, once rather than once per case.
func terraformOrSkip(t *testing.T) string {
	t.Helper()
	terraform, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("terraform not on PATH")
	}
	if version, err := tfcompat.CheckTerraform(terraform); err != nil {
		if version == "" { // it printed no version: it does not run
			first, _, _ := strings.Cut(err.Error(), "\n")
			t.Skipf("terraform on PATH does not run: %s", first)
		}
		t.Fatal(err)
	}
	return terraform
}

// envServe names, as "Test/case", the table and the case whose NEW this
// process is to serve instead of testing; "Test/" serves the base itself.
const envServe = "TFCOMPATTEST_SERVE"

// Run runs each case as a parallel subtest of t, which must be a top-level
// test that calls Run once, before doing anything else: the provider
// processes are this test binary executed again, running only t (after any
// TestMain), and finding the case to serve by name in the same table — so
// the table must be the same on every execution, and nothing may write to
// standard output before Run, where the plugin handshake is read. Only
// plugin-framework providers can be served. Run needs terraform on PATH and
// skips without it. go test's -parallel (by default the CPU count) is how
// many cases run at once; each is several terraform and provider processes.
func Run(t *testing.T, base func() provider.Provider, cases []Case) {
	runCases(t, base, nil, cases, nil)
}

// RunSeeded is Run with provider blocks for the search to start from as well.
func RunSeeded(t *testing.T, base func() provider.Provider, seeds []map[string]any, cases []Case) {
	runCases(t, base, seeds, cases, nil)
}

// also is tfcompat's own further assertion about the toy; nothing else has one.
func runCases(t *testing.T, base func() provider.Provider, seeds []map[string]any, cases []Case, also func(*testing.T, Case, tfcompat.Report)) {
	t.Helper()
	if what, ok := os.LookupEnv(envServe); ok {
		test, name, _ := strings.Cut(what, "/")
		if test != t.Name() {
			fmt.Fprintf(os.Stderr, "tfcompattest: told to serve for %s but running %s\n", test, t.Name())
			os.Exit(2)
		}
		serve(base, cases, name) // does not return
	}
	if strings.Contains(t.Name(), "/") {
		t.Fatal("tfcompattest.Run must be called by a top-level test, not a subtest")
	}
	terraform := terraformOrSkip(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	top, typ := t.Name(), typeName(base)
	side := func(name string, stderr io.Writer) tfcompat.Provider {
		return tfcompat.Provider{Path: self, Args: []string{"-test.run=^" + top + "$"}, Env: []string{envServe + "=" + top + "/" + name}, Stderr: stderr}
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if c.Name == "" || strings.Contains(c.Name, "/") || seen[c.Name] {
			t.Fatalf("case name %q is empty, has a slash, or repeats", c.Name)
		}
		seen[c.Name] = true
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			if err := c.Change.try(base()); err != nil {
				t.Fatal(err)
			}
			var stderr tail
			o := tfcompat.Options{Old: side("", &stderr), New: side(c.Name, &stderr), Addr: "registry.terraform.io/tfcompattest/" + typ, Terraform: terraform, ProviderSeeds: seeds}
			run(t, c, o, typ, &stderr, also)
		})
	}
}

func run(t *testing.T, c Case, o tfcompat.Options, typ string, stderr *tail, also func(*testing.T, Case, tfcompat.Report)) {
	t.Helper()
	work, err := os.MkdirTemp("", "tfc") // short: unix socket paths must stay under 108 bytes
	if err != nil {
		t.Fatal(err)
	}
	o.Work = work
	obs, err := tfcompat.Run(o)
	if err != nil {
		if strings.Contains(err.Error(), "Unrecognized remote plugin message") {
			err = fmt.Errorf("%w\n(something in this test binary writes to standard output before tfcompattest.Run: a TestMain, an init)", err)
		}
		t.Fatalf("tfcompat could not run (work directory kept: %s): %v%s", work, err, stderr)
	}
	r := tfcompat.NewReport(o, typ, typ+" + "+c.Name, obs)
	var b strings.Builder
	r.Text(&b)
	check(t, c, r)
	if also != nil {
		also(t, c, r)
	}
	switch {
	case t.Failed():
		t.Logf("work directory kept: %s; the report was:\n%s%s", work, b.String(), stderr)
	case testing.Verbose():
		t.Logf("\n%s", b.String())
		fallthrough
	default:
		_ = os.RemoveAll(work)
	}
}

func check(t *testing.T, c Case, r tfcompat.Report) {
	t.Helper()
	matches := func(f tfcompat.Finding, w Want) bool {
		return f.Kind == w.Kind && f.Type == w.Type && (w.Stage == "" || slices.Contains(f.Stages, w.Stage)) && strings.Contains(f.What, w.Text)
	}
	for _, w := range c.Want {
		if !slices.ContainsFunc(r.Findings, func(f tfcompat.Finding) bool { return matches(f, w) }) {
			t.Errorf("missing: a %s finding on %s at %s saying %q", w.Kind, w.Type, cmp.Or(w.Stage, "any stage"), w.Text)
		}
	}
	for _, f := range r.Findings {
		if !slices.ContainsFunc(c.Want, func(w Want) bool { return matches(f, w) }) {
			t.Errorf("unexpected: %s on %s at %v: %s", f.Kind, f.Type, f.Stages, f.What)
		}
	}
	if len(r.Masked) > 0 != c.Masked {
		t.Errorf("witnesses without a verdict: %v, expected some: %v", r.Masked, c.Masked)
	}
}

func typeName(base func() provider.Provider) string {
	var resp provider.MetadataResponse
	base().Metadata(context.Background(), provider.MetadataRequest{}, &resp)
	return resp.TypeName
}

// serve is the provider process: the base, changed as the named case says
// (or as is, for no name), served as an ordinary plugin until killed.
func serve(base func() provider.Provider, cases []Case, name string) {
	mk := base
	if name != "" {
		i := slices.IndexFunc(cases, func(c Case) bool { return c.Name == name })
		if i < 0 {
			fmt.Fprintf(os.Stderr, "tfcompattest: no case named %q\n", name)
			os.Exit(2)
		}
		mk = func() provider.Provider { return cases[i].Change.apply(base()) }
	}
	if err := providerserver.Serve(context.Background(), mk, providerserver.ServeOpts{Address: "registry.terraform.io/tfcompattest/" + typeName(base)}); err != nil {
		fmt.Fprintf(os.Stderr, "tfcompattest: %v\n", err)
		os.Exit(2)
	}
	os.Exit(0)
}

// tail keeps the last 8 KiB the provider processes write to stderr and
// prints the last panic in it, if any: a provider that panics is restarted
// and asked again, so the buffer ends in copies of one trace. The rest is the
// plugin machinery's own chatter and not shown.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.b = append(t.b, p...); len(t.b) > 8<<10 {
		t.b = t.b[len(t.b)-8<<10:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := string(t.b)
	if i := max(strings.LastIndex(s, "panic: "), strings.LastIndex(s, "fatal error: ")); i >= 0 {
		return "\na provider process crashed:\n" + s[i:]
	}
	return ""
}
