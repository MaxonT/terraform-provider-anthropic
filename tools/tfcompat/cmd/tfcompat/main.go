// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Command tfcompat reports every way a Terraform provider built from NEW
// treats configurations and state that OLD accepted worse than OLD did —
// judged by running terraform itself against both, offline.
//
//	tfcompat [-json] [-terraform PATH] [-work DIR] [-seeds FILE] OLD NEW
//	tfcompat serve CHECKOUT
//
// OLD and NEW are provider source checkouts (built here with go build) or
// already-built binaries named terraform-provider-NAME. Exit status: 0 no
// findings, 1 findings, 2 the tool itself could not run.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"tfcompat"
)

func main() { os.Exit(run(os.Args[1:])) }

func readSeeds(path string) ([]map[string]any, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var seeds []map[string]any
	if err := json.Unmarshal(data, &seeds); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return seeds, nil
}

func run(args []string) int {
	if len(args) > 0 && args[0] == "serve" {
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: tfcompat serve CHECKOUT")
			return 2
		}
		return serve(args[1])
	}
	fs := flag.NewFlagSet("tfcompat", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the report as JSON")
	terraform := fs.String("terraform", "terraform", "the terraform binary that judges")
	work := fs.String("work", "", "directory for built binaries and witness workspaces, kept afterwards (default: a new temporary directory)")
	seeds := fs.String("seeds", "", "JSON file holding an array of provider blocks for the search to start from as well")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: tfcompat [-json] [-terraform PATH] [-work DIR] [-seeds FILE] OLD NEW\n       tfcompat serve CHECKOUT\nOLD, NEW, CHECKOUT: a provider source directory, or a built terraform-provider-NAME binary")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2 // flag has printed the usage
	}
	if fs.NArg() != 2 {
		fs.Usage()
		return 2
	}
	providerSeeds, err := readSeeds(*seeds)
	if err != nil {
		return failed(err)
	}
	tf, err := exec.LookPath(*terraform)
	if err != nil {
		return failed(err)
	}
	if _, err := tfcompat.CheckTerraform(tf); err != nil {
		return failed(err) // before the builds, which take longer than this
	}
	if *work, err = claim(*work); err != nil {
		return failed(err)
	}
	defer tfcompat.CloseAll()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() { <-stop; tfcompat.CloseAll(); os.Exit(130) }()
	oldP, name, err := build(fs.Arg(0), filepath.Join(*work, "old"))
	if err != nil {
		return failed(err)
	}
	newP, _, err := build(fs.Arg(1), filepath.Join(*work, "new"))
	if err != nil {
		return failed(err)
	}
	opts := tfcompat.Options{Old: oldP, New: newP, Addr: "registry.terraform.io/tfcompat/" + name, Terraform: tf, Work: *work, ProviderSeeds: providerSeeds}
	obs, err := tfcompat.Run(opts)
	if err != nil {
		return failed(err)
	}
	report := tfcompat.NewReport(opts, fs.Arg(0), fs.Arg(1), obs)
	if *asJSON {
		report.JSON(os.Stdout)
	} else {
		report.Text(os.Stdout)
	}
	if len(report.Findings) > 0 {
		return 1
	}
	return 0
}

// claim makes dir the run's own: created fresh (a temporary one when empty),
// or reused if it is empty or a previous run marked it. Everything below it
// gets deleted and rewritten, and the marker is all that says whose it is, so
// pass -work only a directory you alone can write to.
func claim(dir string) (string, error) {
	const marker = ".tfcompat-work"
	if dir == "" {
		d, err := os.MkdirTemp("", "tfcompat-")
		if err != nil {
			return "", err
		}
		dir = d
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		if _, err := os.Stat(filepath.Join(dir, marker)); err != nil {
			return "", fmt.Errorf("-work %s exists and was not made by tfcompat; refusing to write into it", dir)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, os.WriteFile(filepath.Join(dir, marker), []byte("tfcompat owns this directory and deletes freely beneath it\n"), 0o644)
}

func failed(err error) int {
	fmt.Fprintln(os.Stderr, "tfcompat:", err)
	return 2
}

var (
	providerName = regexp.MustCompile(`terraform-provider-([a-z0-9_-]+)`)
	registryName = regexp.MustCompile(`"registry\.terraform\.io/[a-z0-9_-]+/([a-z0-9_-]+)"`)
)

// build compiles a provider checkout (go build, cached by Go) into dir and
// reports the provider's short name; an already-built binary is taken as is.
// The name is the one terraform maps resource types to by prefix, so it is
// read from the registry address main.go serves under, and only failing that
// from a module named terraform-provider-NAME.
func build(arg, dir string) (tfcompat.Provider, string, error) {
	abs, err := filepath.Abs(arg)
	if err != nil {
		return tfcompat.Provider{}, "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return tfcompat.Provider{}, "", err
	}
	if !info.IsDir() {
		if m := providerName.FindStringSubmatch(filepath.Base(abs)); m != nil {
			return tfcompat.Provider{Path: abs}, m[1], nil
		}
		return tfcompat.Provider{}, "", fmt.Errorf("%s: expected a provider checkout (or a binary named terraform-provider-NAME)", arg)
	}
	mod, err := os.ReadFile(filepath.Join(abs, "go.mod"))
	if err != nil {
		return tfcompat.Provider{}, "", fmt.Errorf("%s: not a provider checkout: %w", arg, err)
	}
	var name string
	if src, err := os.ReadFile(filepath.Join(abs, "main.go")); err == nil {
		if m := registryName.FindSubmatch(src); m != nil {
			name = string(m[1])
		}
	}
	if name == "" {
		m := providerName.FindStringSubmatch(strings.SplitN(string(mod), "\n", 2)[0])
		if m == nil {
			return tfcompat.Provider{}, "", fmt.Errorf("%s: cannot tell the provider's name: main.go serves no registry.terraform.io address, and go.mod's module is not named terraform-provider-NAME", arg)
		}
		name = m[1]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return tfcompat.Provider{}, "", err
	}
	out := filepath.Join(dir, "terraform-provider-"+name)
	cmd := exec.Command("go", "build", "-trimpath", "-o", out, ".")
	cmd.Dir = abs
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return tfcompat.Provider{}, "", fmt.Errorf("go build in %s: %w", arg, err)
	}
	return tfcompat.Provider{Path: out}, name, nil
}

// serve hosts one checkout exactly as a run does and prints how to point
// terraform at it, so any witness workspace can be re-run by hand.
func serve(arg string) int {
	dir, err := os.MkdirTemp("", "tfcompat-serve-")
	if err != nil {
		return failed(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	p, name, err := build(arg, dir)
	if err != nil {
		return failed(err)
	}
	h, err := tfcompat.StartHost(p, "registry.terraform.io/tfcompat/"+name, filepath.Join(dir, "serve.sock"))
	if err != nil {
		return failed(err)
	}
	defer h.Close()
	fmt.Printf("export TF_REATTACH_PROVIDERS='%s'\n", h.Reattach)
	fmt.Fprintln(os.Stderr, "serving until interrupted; in another shell run the export line above, then terraform validate / terraform plan -refresh=false in a witness workspace")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	return 0
}
