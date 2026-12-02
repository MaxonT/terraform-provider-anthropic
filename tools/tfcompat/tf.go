// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

// Whatever is asked of NEW is asked through the terraform CLI, in a workspace
// of plain .tf files — one block per file, named after the block's address,
// so that a diagnostic is attributed to a witness by the file (or address)
// terraform reports it against, never by reading its text. A human can cd
// into any workspace and run the same command again.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Diag is a terraform diagnostic as emitted by validate -json / plan -json.
type Diag struct {
	Severity string `json:"severity"`
	Summary  string `json:"summary"`
	Detail   string `json:"detail"`
	Address  string `json:"address,omitempty"`
	Range    *struct {
		Filename string `json:"filename"`
		Start    struct {
			Line int `json:"line"`
		} `json:"start"`
	} `json:"range,omitempty"`
	Stage string `json:"stage"` // validate | plan — set here, not by terraform
}

func (d Diag) String() string { return d.Summary + ": " + d.Detail }

// key orders diagnostics: by file and line, then address, then what they say.
// The line matters even between diagnostics that say the same words: only one
// of them is kept, and which one must not depend on terraform's walk order.
func (d Diag) key() string {
	file, line := "", 0
	if d.Range != nil {
		file, line = d.Range.Filename, d.Range.Start.Line
	}
	return fmt.Sprintf("%s\x00%09d\x00%s\x00%s\x00%s", file, line, d.Address, d.Summary, d.Detail)
}

const (
	// Masked marks a witness set aside without a verdict of its own, because
	// a witness it depends on was rejected or the provider died mid-run.
	Masked = "masked"
	// Crashed is the pseudo-witness a provider exit during a run is recorded against.
	Crashed = "_provider_exited"
	// Wholesale is the pseudo-witness for an error terraform ties to no file or
	// address (a state "managed by a newer provider version", say): the whole
	// workspace is refused and nothing finer can be said.
	Wholesale = "_workspace"
	// peelRounds bounds how many layers of errors one workspace is peeled
	// through; terraform's own phases need about four.
	peelRounds = 12
	// keptDiags bounds the distinct diagnostics remembered per witness.
	keptDiags = 32
	// runTimeout bounds one terraform invocation; a NEW that hangs is not a verdict the tool can wait for.
	runTimeout = 10 * time.Minute
)

// Change is one resource_changes entry of terraform show -json.
type Change struct {
	Address string `json:"address"`
	Type    string `json:"type"`
	Change  struct {
		Actions        []string `json:"actions"`
		Before         any      `json:"before"`
		After          any      `json:"after"`
		AfterUnknown   any      `json:"after_unknown"`
		AfterSensitive any      `json:"after_sensitive"`
		ReplacePaths   [][]any  `json:"replace_paths"`
	} `json:"change"`
}

// Action folds terraform's action list into one word of its own vocabulary.
func (c Change) Action() string {
	a := strings.Join(c.Change.Actions, "+")
	if strings.Contains(a, "delete") && strings.Contains(a, "create") {
		return "replace"
	}
	return a
}

// Workspace is a directory of witness files exercised against one provider.
type workspace struct {
	Dir       string
	terraform string
	host      *Host
	State     *stateFile          // written as terraform.tfstate before each plan when non-nil
	Destroy   bool                // plans destroy what is in State
	Rejected  map[string][]Diag   // witness -> why it was set aside
	Deps      map[string][]string // witness -> witnesses that mean nothing without it
	// What this workspace asked for, the figures its cost follows: terraform
	// processes started, plan invocations, and resource and data blocks put
	// through validate and through plan (counting every pass and round).
	Runs, PlanRounds, Validated, Planned int
}

func newWorkspace(terraform, dir string, host *Host, addr string) (*workspace, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	w := &workspace{Dir: dir, terraform: terraform, host: host, Rejected: map[string][]Diag{}, Deps: map[string][]string{}}
	local := addr[strings.LastIndex(addr, "/")+1:]
	src := strings.TrimPrefix(addr, "registry.terraform.io/")
	return w, w.Write("_terraform", fmt.Sprintf("terraform {\n  required_providers {\n    %s = { source = %q }\n  }\n}\n", local, src))
}

// Write puts one block in <name>.tf.
func (w *workspace) Write(name, hcl string) error {
	return os.WriteFile(filepath.Join(w.Dir, name+".tf"), []byte(hcl), 0o644)
}

// Restore puts a judged workspace back the way it was laid: every witness
// terraform rejected is a .tf file again (its verdict still appended as a
// comment) and the state holds every instance, so that running terraform
// there by hand says again what the report quotes. The record of what was
// rejected is untouched.
func (w *workspace) Restore() error {
	entries, err := os.ReadDir(w.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".rejected"); ok {
			if err := os.Rename(filepath.Join(w.Dir, e.Name()), filepath.Join(w.Dir, name)); err != nil {
				return err
			}
		}
	}
	if w.State != nil {
		w.State.Restore()
		return w.State.WriteFile(filepath.Join(w.Dir, "terraform.tfstate"))
	}
	return nil
}

// WriteWitness renders a witness into its file.
func (w *workspace) WriteWitness(wit Witness, root *Node) error {
	hcl, _ := wit.HCL(root)
	if err := w.Write(wit.File(), hcl); err != nil {
		return err
	}
	w.placeholders(wit.Config)
	return nil
}

// placeholders writes a file for every value under v that names one by a
// relative path (localFile), in the directory the provider process runs in,
// so that a provider reading the file at plan finds it. Its bytes are the
// tool's, not a user's. A name terraform itself would read, or one outside
// that directory, gets no file. So does one that cannot be written, such as a
// file below a path another value took for a file: a plan that needs it fails
// under OLD, and the report names what went unplanned.
func (w *workspace) placeholders(v any) {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range sortedKeys(x) {
			w.placeholders(x[k])
		}
	case []any:
		for _, e := range x {
			w.placeholders(e)
		}
	case string:
		m := localFile.FindStringSubmatch(x)
		if m == nil || !filepath.IsLocal(m[1]) || strings.HasPrefix(m[1], ".terraform") {
			return
		}
		for _, read := range []string{".tf", ".tf.json", ".tfvars", ".tfvars.json"} {
			if strings.HasSuffix(m[1], read) {
				return
			}
		}
		dir := w.Dir
		if w.host != nil && w.host.provider.Dir != "" {
			dir = w.host.provider.Dir
		}
		file := filepath.Join(dir, m[1])
		if _, err := os.Stat(file); err == nil {
			return
		}
		if os.MkdirAll(filepath.Dir(file), 0o755) == nil {
			_ = os.WriteFile(file, []byte("tfcompat placeholder\n"), 0o644)
		}
	}
}

// instances counts the live resource and data blocks: what the provider is asked about.
func (w *workspace) instances() (n int) {
	for name := range w.Live() {
		if !strings.HasPrefix(name, "output.") && !strings.HasPrefix(name, "provider.") {
			n++
		}
	}
	return n
}

// Live lists the witnesses not yet set aside.
func (w *workspace) Live() map[string]bool {
	live := map[string]bool{}
	entries, _ := os.ReadDir(w.Dir)
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ".tf"); ok && n != "_terraform" {
			live[n] = true
		}
	}
	return live
}

func (w *workspace) peel(name string, d Diag) {
	if prior := w.Rejected[name]; len(prior) > 0 && prior[0].Severity == Masked && d.Severity != Masked {
		w.Rejected[name] = nil // a verdict of its own replaces an earlier masking
	}
	dup := false
	for _, had := range w.Rejected[name] {
		dup = dup || had.String() == d.String()
	}
	switch n := len(w.Rejected[name]); {
	case dup:
	case n < keptDiags:
		w.Rejected[name] = append(w.Rejected[name], d)
	case n == keptDiags: // say that there were more, rather than drop them unseen
		w.Rejected[name] = append(w.Rejected[name], Diag{Severity: "error", Summary: fmt.Sprintf("(more distinct errors on this witness than the %d kept)", keptDiags), Stage: d.Stage})
	}
	// The file stays for a human to read, renamed so terraform skips it, with the verdict appended.
	src := filepath.Join(w.Dir, name+".tf")
	if f, err := os.OpenFile(src, os.O_APPEND|os.O_WRONLY, 0); err == nil {
		fmt.Fprintf(f, "\n# set aside at %s: %s\n", d.Stage, strings.ReplaceAll(d.String(), "\n", "\n#   "))
		_ = f.Close()
	}
	_ = os.Rename(src, src+".rejected") // a witness left in place is objected to again, and set aside again
	why := "masked by the rejection of " + name
	if d.Severity == Masked {
		why = d.Summary // a masking passes its own reason down
	}
	for _, dep := range w.Deps[name] {
		if _, gone := w.Rejected[dep]; !gone {
			w.peel(dep, Diag{Severity: Masked, Summary: why, Stage: d.Stage})
		}
	}
}

// attribute maps a diagnostic to the live witness it is about, or "".
func (w *workspace) attribute(d Diag, live map[string]bool) string {
	if d.Range != nil {
		if n, ok := strings.CutSuffix(filepath.Base(d.Range.Filename), ".tf"); ok && (live[n] || w.Rejected[n] != nil) {
			return n
		}
	}
	if d.Address != "" {
		parts := strings.Split(strings.Split(d.Address, "[")[0], ".")
		n := 2
		if parts[0] == "data" {
			n = 3
		}
		if len(parts) >= n {
			if name := strings.Join(parts[:n], "."); live[name] || w.Rejected[name] != nil {
				return name
			}
		}
	}
	return ""
}

func (w *workspace) run(args ...string) (stdout, stderr []byte, crashed bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()
	w.Runs++
	cmd := exec.CommandContext(ctx, w.terraform, args...)
	cmd.Dir = w.Dir
	// GOGC: terraform, too, spends a good share of a large plan collecting garbage; about 200 MB resident instead of 150.
	cmd.Env = judgeEnv("TF_REATTACH_PROVIDERS="+w.host.Reattach, "CHECKPOINT_DISABLE=1", "TF_IN_AUTOMATION=1", "GOGC=400")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, nil, false, fmt.Errorf("terraform %s in %s: no answer after %s", args[0], w.Dir, runTimeout)
	}
	crashed, hostErr := w.host.exited()
	if hostErr != nil {
		return nil, nil, crashed, hostErr
	}
	return out.Bytes(), errb.Bytes(), crashed, err
}

// setAside attributes every error among diags to the witness it is about and
// sets that witness aside (with its dependents, masked), reporting how many
// live witnesses went. An error that belongs to no witness refuses the whole
// workspace; a provider that died takes the rest of the workspace with it:
// either is one verdict, recorded against the workspace, the survivors
// masked, and final.
func (w *workspace) setAside(stage string, diags []Diag, crashed bool) (peeled int, final bool, err error) {
	var errs []Diag
	for _, d := range diags {
		if d.Severity == "error" { // warnings are never observations
			d.Stage = stage
			errs = append(errs, d)
		}
	}
	// Terraform walks its graph concurrently, so the order diagnostics arrive
	// in is not a fact about the providers; a fixed order makes the record one.
	sort.SliceStable(errs, func(i, j int) bool { return errs[i].key() < errs[j].key() })
	if crashed {
		w.Rejected[Crashed] = errs
		w.maskAll("masked by the provider exiting", stage)
		return 0, true, nil
	}
	live := w.Live()
	var whole []Diag
	for _, d := range errs {
		name := w.attribute(d, live)
		switch {
		case name == "":
			whole = append(whole, d)
		case live[name]:
			peeled++
			fallthrough
		default:
			w.peel(name, d)
			live[name] = false
		}
	}
	if len(whole) > 0 {
		w.Rejected[Wholesale] = whole
		w.maskAll("masked by an error terraform attributes to no witness", stage)
		return peeled, true, nil
	}
	if peeled == 0 && len(errs) > 0 {
		return 0, true, fmt.Errorf("%s in %s: errors persist with their witnesses already set aside:\n  %s", stage, w.Dir, errs[0])
	}
	return peeled, false, nil
}

// peelUntilClean is the one loop terraform plan forces on the tool: a plan
// exists only when every instance plans, so run, set aside every witness an
// error is attributed to, and run again until nothing is set aside.
func (w *workspace) peelUntilClean(stage string, once func() (diags []Diag, crashed bool, err error)) error {
	for round := 0; round < peelRounds; round++ {
		diags, crashed, err := once()
		if err != nil {
			return err
		}
		peeled, final, err := w.setAside(stage, diags, crashed)
		if err != nil || final || peeled == 0 {
			return err
		}
		if w.State != nil {
			w.State.Keep(w.Live())
		}
	}
	// More layers than that: nothing finer can be said about what remains.
	w.Rejected[Wholesale] = []Diag{{Severity: "error", Summary: fmt.Sprintf("errors still surfacing after %d rounds of setting witnesses aside", peelRounds), Stage: stage}}
	w.maskAll(fmt.Sprintf("masked by errors still surfacing after %d rounds", peelRounds), stage)
	return nil
}

func (w *workspace) maskAll(why, stage string) {
	for _, name := range sortedKeys(w.Live()) {
		if w.Rejected[name] == nil { // an earlier name's dependents are already taken
			w.peel(name, Diag{Severity: Masked, Summary: why, Stage: stage})
		}
	}
}

// Validate runs terraform validate once; rejections land in w.Rejected.
// Once is the whole story: terraform validates every block and reports every
// block's errors in the one pass — what an error hides is only that block's
// own later errors, and blocks that reference it, which are its dependents.
func (w *workspace) Validate() error {
	w.Validated += w.instances()
	out, stderr, crashed, runErr := w.run("validate", "-json")
	var v struct {
		Diagnostics []Diag `json:"diagnostics"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return fmt.Errorf("terraform validate in %s: %w\n%s%s", w.Dir, runErr, out, stderr)
	}
	_, _, err := w.setAside("validate", v.Diagnostics, crashed)
	return err
}

// Plan runs terraform plan -refresh=false over w.State until it succeeds,
// and returns the planned change of every surviving instance. Plan does
// its own validation, so configuration errors are peeled here too.
func (w *workspace) Plan() (map[string]Change, error) {
	changes := map[string]Change{}
	err := w.peelUntilClean("plan", func() ([]Diag, bool, error) {
		if w.State != nil {
			if err := w.State.WriteFile(filepath.Join(w.Dir, "terraform.tfstate")); err != nil {
				return nil, false, err
			}
		}
		_ = os.Remove(filepath.Join(w.Dir, "tfplan")) // the next plan writes it again
		w.PlanRounds++
		w.Planned += w.instances()
		args := []string{"plan", "-refresh=false", "-input=false", "-lock=false", "-json", "-out=tfplan"}
		if w.Destroy {
			args = append(args, "-destroy")
		}
		out, stderr, crashed, runErr := w.run(args...)
		var diags []Diag
		sc := bufio.NewScanner(bytes.NewReader(out))
		sc.Buffer(nil, 64<<20)
		for sc.Scan() {
			var line struct {
				Type       string `json:"type"`
				Diagnostic Diag   `json:"diagnostic"`
			}
			if json.Unmarshal(sc.Bytes(), &line) == nil && line.Type == "diagnostic" {
				diags = append(diags, line.Diagnostic)
			}
		}
		if runErr != nil || crashed {
			if hasError(diags) || crashed {
				return diags, crashed, nil
			}
			return nil, false, fmt.Errorf("terraform plan in %s: %w\n%s", w.Dir, runErr, stderr)
		}
		shown, stderr, _, err := w.run("show", "-json", "tfplan")
		if err != nil {
			return nil, false, fmt.Errorf("terraform show in %s: %w\n%s", w.Dir, err, stderr)
		}
		var plan struct {
			ResourceChanges []Change `json:"resource_changes"`
		}
		if err := json.Unmarshal(shown, &plan); err != nil {
			return nil, false, err
		}
		for _, c := range plan.ResourceChanges {
			changes[c.Address] = c
		}
		return diags, false, nil
	})
	return changes, err
}

func hasError(diags []Diag) bool {
	for _, d := range diags {
		if d.Severity == "error" {
			return true
		}
	}
	return false
}

// Schemas fetches the provider's protocol schema through terraform.
func (w *workspace) Schemas(addr string) (*providerSchema, error) {
	out, stderr, _, err := w.run("providers", "schema", "-json")
	if err != nil {
		return nil, fmt.Errorf("terraform providers schema: %w\n%s", err, stderr)
	}
	var doc struct {
		Schemas map[string]*providerSchema `json:"provider_schemas"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, err
	}
	if doc.Schemas[addr] == nil {
		return nil, errors.New("terraform providers schema: no schema for " + addr)
	}
	return doc.Schemas[addr], nil
}

// MinTerraform is the oldest terraform that can judge. Before 1.15,
// terraform validate gives a reference to a resource or data source no type,
// so the reference outputs cannot notice an attribute changing type, and data
// sources are checked nowhere else.
const MinTerraform = "1.15.0"

// CheckTerraform reports the version of the terraform binary at path, on
// which every verdict depends, or why that binary cannot judge.
func CheckTerraform(path string) (string, error) {
	cmd := exec.Command(path, "version", "-json")
	cmd.Env = judgeEnv("CHECKPOINT_DISABLE=1")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(bytes.TrimSpace(exit.Stderr)) > 0 {
			return "", fmt.Errorf("%s version: %w: %s", path, err, bytes.TrimSpace(exit.Stderr))
		}
		return "", fmt.Errorf("%s version: %w", path, err)
	}
	var v struct {
		Version string `json:"terraform_version"`
	}
	if err := json.Unmarshal(out, &v); err != nil || v.Version == "" {
		return "", fmt.Errorf("%s version -json printed no version", path)
	}
	if !atLeast(v.Version, MinTerraform) {
		return v.Version, fmt.Errorf("terraform %s cannot judge: tfcompat needs terraform %s or later, whose validate gives references their types", v.Version, MinTerraform)
	}
	return v.Version, nil
}

// judgeEnv is the environment terraform runs in: this process's, less the
// caller's TF_* settings (workspace, CLI args, data dir), which must not steer
// the judge, plus extra.
func judgeEnv(extra ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "TF_") {
			env = append(env, kv)
		}
	}
	return append(env, extra...)
}

// atLeast reports whether version, "MAJOR.MINOR.PATCH" with an optional
// "-prerelease", is least or later. A prerelease of least is not least.
func atLeast(version, least string) bool {
	parse := func(s string) (n [3]int, pre bool, ok bool) {
		s, suffix, _ := strings.Cut(s, "-")
		parts := strings.Split(s, ".")
		if len(parts) != 3 {
			return n, false, false
		}
		for i, part := range parts {
			v, err := strconv.Atoi(part)
			if err != nil {
				return n, false, false
			}
			n[i] = v
		}
		return n, suffix != "", true
	}
	v, pre, ok := parse(version)
	m, _, mok := parse(least)
	if !ok || !mok {
		return false
	}
	for i := range v {
		if v[i] != m[i] {
			return v[i] > m[i]
		}
	}
	return !pre
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
