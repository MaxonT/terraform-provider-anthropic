// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package tfcompat

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"tfcompat/internal/toy"
)

// A quoted literal is a value, not a hint: a leaf whose only documented value
// is "url" is tried at "url" first, not at a URL.
func TestHintsIgnoreQuotedLiterals(t *testing.T) {
	if got := leafValues("string", `type Available values: "url".`); got[0] != "url" {
		t.Errorf("documented value: first candidate %v, want \"url\" (all: %v)", got[0], got)
	}
	if got := leafValues("string", "url Endpoint URL for the server."); got[0] != "https://example.com/x" {
		t.Errorf("unquoted hint: first candidate %v, want a URL (all: %v)", got[0], got)
	}
}

// A leaf is unvaried when OLD accepted one ordinary value and refused none:
// a probe accepted besides does not vary it, and a refusal explains it.
func TestUnvaried(t *testing.T) {
	leaf := func(name string) *Node {
		return &Node{Name: name, Path: []string{name}, Optional: true, Type: "string"}
	}
	root := &Node{Nesting: "single", Required: true, Children: map[string]*Node{
		"varied": leaf("varied"), "probed": leaf("probed"), "refused": leaf("refused"), "uncovered": leaf("uncovered"),
	}}
	tc := &TypeCorpus{
		Root:   root,
		Covers: map[string]string{"varied": "min", "probed": "min", "refused": "min"},
		Values: map[string][]any{
			"varied":  {"tfcompat", "tfcompat-2"},
			"probed":  {"tfcompat", ""},
			"refused": {"tfcompat"},
		},
		Tried: map[string][]string{"refused": {"OLD said no"}},
	}
	if got, want := unvaried(tc), []string{"probed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unvaried = %v, want %v", got, want)
	}
}

// A documented file below the module is tried at the path the provider is
// given, and at a sibling.
func TestPathValues(t *testing.T) {
	for desc, want := range map[string][]any{
		"source A file, for example `\"${path.module}/files/template.xlsx\"`.": {"./files/template.xlsx", "./files/template-2.xlsx", "tfcompat", "tfcompat-2"},
		`source For example "${path.root}/README".`:                            {"./README", "./README-2", "tfcompat", "tfcompat-2"},
		`source For example "./a/b.txt".`:                                      {"./a/b.txt", "./a/b-2.txt", "tfcompat", "tfcompat-2"},
		`source For example "${path.cwd}/x.txt".`:                              {"${path.cwd}/x.txt", "tfcompat", "tfcompat-2"}, // the directory terraform runs in differs between OLD's and NEW's workspaces
	} {
		if got := leafValues("string", desc); !reflect.DeepEqual(got, want) {
			t.Errorf("leafValues(%q) = %v, want %v", desc, got, want)
		}
	}
}

// Placeholders are written where the provider runs, and never where terraform
// would read them itself.
func TestPlaceholders(t *testing.T) {
	w := &workspace{Dir: t.TempDir()}
	w.placeholders(map[string]any{"file": []any{map[string]any{
		"a": "./files/a.txt",
		"b": "./b.bin",
		"c": "./../c.txt",
		"d": "./main.tf",
		"e": "./.terraform/e",
		"f": "files/f.txt",
		"g": "${path.module}/g.txt",
		"h": "./dir",        // a file, since nothing says it names a directory,
		"i": "./dir/nested", // so this one cannot be written, and is left out
	}}})
	for name, want := range map[string]bool{
		"files/a.txt": true, "b.bin": true, "../c.txt": false, "main.tf": false, ".terraform/e": false, "files/f.txt": false, "g.txt": false,
		"dir": true, "dir/nested": false,
	} {
		_, err := os.Stat(filepath.Join(w.Dir, name))
		if got := err == nil; got != want {
			t.Errorf("%s written: %v, want %v", name, got, want)
		}
	}
}

// OLD's refusal can name a shape the leaf's own name and description did not:
// a JSON-typed string described as "Inline JWK objects" is refused as "not
// valid JSON", and that word proposes the dictionary's JSON values next.
func TestHarvestHearsAShape(t *testing.T) {
	keys := &Node{Name: "keys", Path: []string{"jwks", "inline", "keys"}, Optional: true, Type: "string", Description: "Inline JWK objects."}
	if got := leafValues(keys.Type, keys.Name+" "+keys.Description); got[0] != "tfcompat" {
		t.Fatalf("the leaf itself hints nothing: first candidate %v, want the fallback (all: %v)", got[0], got)
	}
	words := `Invalid JSON String Value: A string value was provided that is not valid JSON string format (RFC 7159).`
	got := harvest(keys, words, "tfcompat")
	if len(got) == 0 || got[0] != `{"a":1}` {
		t.Errorf("harvest(%q) = %v, want the JSON dictionary values first", words, got)
	}
	for _, v := range got {
		if s, ok := v.(string); ok && len(s) == 7159 {
			t.Errorf("the RFC's number was taken for a length: %d-character candidate", len(s))
		}
	}
	// Words that name no shape and quote nothing still propose nothing.
	if got := harvest(keys, `Invalid Attribute Value: bad`, "tfcompat"); len(got) != 0 {
		t.Errorf("harvest(no shape) = %v, want none", got)
	}
}

// OLD accepts nothing the first shapes propose until objects they leave
// empty are filled in: a required object whose one member only a validator
// requires, and a required list whose elements need exactly one of two arms,
// each holding choices of its own a few levels down, the last of them objects
// at maxDepth and deeper that need an object member. The search finds a
// configuration OLD accepts and sets every path.
func TestSearchReshapesRefusedObjects(t *testing.T) {
	f, types := newFakeOLD(t, reshapeProvider{})
	if _, err := search(types, f.mk, f.validate); err != nil {
		t.Fatal(err)
	}
	tc := types[0]
	if len(tc.Accepted) == 0 || len(tc.Unexercised) > 0 {
		t.Errorf("%d configurations accepted, unexercised %v; OLD said %v", len(tc.Accepted), tc.Unexercised, tc.Tried[""])
	}
	if tc.Required["agent.agent.id"] == "" || len(tc.PlanOnly) > 0 { // OLD does not validate an agent with no id, so no user has one
		t.Errorf("paths OLD refuses to have absent at validate: %v, only at plan: %v; want agent.agent.id in the first list and nothing in the second", tc.Required, tc.PlanOnly)
	}
}

// A configuration OLD validates but refuses to plan is not used to cover any
// path: configurations OLD plans cover them all. It is kept separately, to be
// given to NEW at validate.
func TestSearchCreditsOnlyWhatOLDPlans(t *testing.T) {
	f, types := newFakeOLD(t, toy.WithVolume())
	tc := types[slices.IndexFunc(types, func(tc *TypeCorpus) bool { return tc.Type == "toy_volume" })]
	tc.Seeds = []map[string]any{{"page": []any{map[string]any{"name": "a", "text": "b"}}}}
	plan := func(ws *workspace) error { // validate, then the type's plan-time rule on what passed
		if err := f.validate(ws); err != nil {
			return err
		}
		for _, file := range sortedKeys(ws.Live()) {
			src, err := os.ReadFile(filepath.Join(ws.Dir, file+".tf"))
			if err != nil {
				return err
			}
			if !strings.Contains(string(src), "page {") {
				ws.peel(file, Diag{Severity: "error", Summary: "No pages", Stage: "plan"})
			}
		}
		return nil
	}
	if _, err := search([]*TypeCorpus{tc}, f.mk, plan); err != nil {
		t.Fatal(err)
	}
	paged := func(w Witness) bool { return present(tc.Root, w.Config, []string{"page"}) != nil }
	if len(tc.Accepted) == 0 || len(tc.Unexercised) > 0 || len(tc.NeverAbsent) > 0 || len(tc.SeedsRefused) > 0 {
		t.Errorf("%d configurations accepted, unexercised %v, never absent %v, seeds refused %v", len(tc.Accepted), tc.Unexercised, tc.NeverAbsent, tc.SeedsRefused)
	}
	if i := slices.IndexFunc(tc.Accepted, func(w Witness) bool { return !paged(w) }); i >= 0 {
		t.Errorf("accepted though OLD refuses to plan it: %v", tc.Accepted[i].Config)
	}
	if len(tc.Unplanned) == 0 || slices.ContainsFunc(tc.Unplanned, paged) {
		t.Errorf("kept for validate: %v, want the configurations with no page", tc.Unplanned)
	}
	if tc.PlanOnly["page"] == "" || len(tc.Required) > 0 { // OLD validates a volume with no page, so a user can have one
		t.Errorf("paths OLD refuses to have absent only at plan: %v, at validate too: %v; want page in the first list only", tc.PlanOnly, tc.Required)
	}
}

type reshapeProvider struct{}

func (reshapeProvider) Metadata(_ context.Context, _ provider.MetadataRequest, r *provider.MetadataResponse) {
	r.TypeName = "toy"
}
func (reshapeProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}
func (reshapeProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}
func (reshapeProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }
func (reshapeProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{func() resource.Resource { return reshapeResource{} }}
}

type reshapeResource struct{}

func (reshapeResource) Metadata(_ context.Context, _ resource.MetadataRequest, r *resource.MetadataResponse) {
	r.TypeName = "toy_deployment"
}
func (reshapeResource) Create(context.Context, resource.CreateRequest, *resource.CreateResponse) {}
func (reshapeResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse)       {}
func (reshapeResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}
func (reshapeResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (reshapeResource) Schema(_ context.Context, _ resource.SchemaRequest, r *resource.SchemaResponse) {
	needs := func(names ...string) validator.Object {
		var ps []path.Expression
		for _, n := range names {
			ps = append(ps, path.MatchRelative().AtName(n))
		}
		return objectvalidator.AlsoRequires(ps...)
	}
	orElse := func(name string) validator.Object {
		return objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName(name))
	}
	optional := rschema.StringAttribute{Optional: true}
	r.Schema = rschema.Schema{Attributes: map[string]rschema.Attribute{
		"name": rschema.StringAttribute{Required: true},
		"agent": rschema.SingleNestedAttribute{Required: true, Attributes: map[string]rschema.Attribute{
			"agent": rschema.SingleNestedAttribute{Required: true, Validators: []validator.Object{needs("id")}, Attributes: map[string]rschema.Attribute{
				"id":      optional,
				"version": rschema.Int64Attribute{Optional: true, Computed: true},
			}},
		}},
		"events": rschema.ListNestedAttribute{Required: true, NestedObject: rschema.NestedAttributeObject{Attributes: map[string]rschema.Attribute{
			"message": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("content"), orElse("outcome")}, Attributes: map[string]rschema.Attribute{
				"content": rschema.ListNestedAttribute{Optional: true, NestedObject: rschema.NestedAttributeObject{Attributes: map[string]rschema.Attribute{
					"text": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("text"), orElse("image")}, Attributes: map[string]rschema.Attribute{
						"text": optional,
					}},
					"image": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("source")}, Attributes: map[string]rschema.Attribute{
						"source": rschema.SingleNestedAttribute{Optional: true, Attributes: map[string]rschema.Attribute{
							"url": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("url"), orElse("file")}, Attributes: map[string]rschema.Attribute{
								"url": optional,
							}},
							"file": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("file_id")}, Attributes: map[string]rschema.Attribute{
								"file_id": optional,
								"pages": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("span")}, Attributes: map[string]rschema.Attribute{
									"span": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("ends")}, Attributes: map[string]rschema.Attribute{
										"ends": rschema.SingleNestedAttribute{Optional: true, Attributes: map[string]rschema.Attribute{
											"first": optional,
										}},
									}},
								}},
							}},
						}},
					}},
				}}},
			}},
			"outcome": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("rubric")}, Attributes: map[string]rschema.Attribute{
				"rubric": rschema.SingleNestedAttribute{Optional: true, Attributes: map[string]rschema.Attribute{
					"file": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("file_id"), orElse("text")}, Attributes: map[string]rschema.Attribute{
						"file_id": optional,
					}},
					"text": rschema.SingleNestedAttribute{Optional: true, Validators: []validator.Object{needs("content")}, Attributes: map[string]rschema.Attribute{
						"content": optional,
					}},
				}},
			}},
		}}},
	}}
}
