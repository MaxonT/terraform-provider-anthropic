// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package deletionprotection_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// harness drives one resource through the plugin framework's protocol server,
// as Terraform does: the framework decodes the values, runs the schema's plan
// modifiers and then the resource's own methods. Only Terraform itself is
// stood in for, by mergeForPlan.
type harness struct {
	t          *testing.T
	server     tfprotov6.ProviderServer
	typeName   string
	attributes map[string]schema.Attribute
	typ        tftypes.Type
}

// oneResource is a provider that serves a single resource and hands it data
// as its provider data.
type oneResource struct {
	resource func() resource.Resource
	data     any
}

func (p *oneResource) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "anthropic"
}

func (p *oneResource) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (p *oneResource) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.data
}

func (p *oneResource) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{p.resource}
}

func (p *oneResource) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

func newHarness(t *testing.T, newResource func() resource.Resource, data any) *harness {
	t.Helper()
	ctx := context.Background()

	var metadata resource.MetadataResponse
	newResource().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "anthropic"}, &metadata)
	var sch resource.SchemaResponse
	newResource().Schema(ctx, resource.SchemaRequest{}, &sch)
	if sch.Diagnostics.HasError() {
		t.Fatalf("schema: %v", sch.Diagnostics)
	}

	h := &harness{
		t:          t,
		server:     providerserver.NewProtocol6(&oneResource{resource: newResource, data: data})(),
		typeName:   metadata.TypeName,
		attributes: sch.Schema.Attributes,
		typ:        sch.Schema.Type().TerraformType(ctx),
	}
	empty := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	configured, err := h.server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: dynamic(t, empty, tftypes.NewValue(empty, map[string]tftypes.Value{})),
	})
	if err != nil {
		t.Fatalf("configure provider: %v", err)
	}
	failOn(t, "configure provider", configured.Diagnostics)
	return h
}

func dynamic(t *testing.T, typ tftypes.Type, v tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(typ, v)
	if err != nil {
		t.Fatalf("encode value: %v", err)
	}
	return &dv
}

func (h *harness) decode(dv *tfprotov6.DynamicValue) tftypes.Value {
	h.t.Helper()
	if dv == nil {
		return h.null()
	}
	v, err := dv.Unmarshal(h.typ)
	if err != nil {
		h.t.Fatalf("decode value: %v", err)
	}
	return v
}

// null is the absent resource: the prior state of a create, the configuration
// and the planned state of a destroy.
func (h *harness) null() tftypes.Value {
	return tftypes.NewValue(h.typ, nil)
}

// with is state with the top-level attribute name set to value.
func (h *harness) with(state tftypes.Value, name string, value tftypes.Value) tftypes.Value {
	h.t.Helper()
	var held map[string]tftypes.Value
	if err := state.As(&held); err != nil {
		h.t.Fatal(err)
	}
	// As hands out the value's own map, so the change goes into a copy.
	attributes := make(map[string]tftypes.Value, len(held))
	for k, v := range held {
		attributes[k] = v
	}
	attributes[name] = value
	return tftypes.NewValue(h.typ, attributes)
}

// planned is what PlanResourceChange answered.
type planned struct {
	state   tftypes.Value
	private []byte
	// replace lists the attributes that require the resource to be replaced.
	replace []string
	diags   []*tfprotov6.Diagnostic
}

func (h *harness) plan(prior, config tftypes.Value) planned {
	h.t.Helper()
	resp, err := h.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         h.typeName,
		PriorState:       dynamic(h.t, h.typ, prior),
		ProposedNewState: dynamic(h.t, h.typ, mergeForPlan(h.t, h.attributes, prior, config)),
		Config:           dynamic(h.t, h.typ, config),
	})
	if err != nil {
		h.t.Fatalf("plan: %v", err)
	}
	p := planned{state: h.decode(resp.PlannedState), private: resp.PlannedPrivate, diags: resp.Diagnostics}
	for _, path := range resp.RequiresReplace {
		p.replace = append(p.replace, path.String())
	}
	return p
}

// validate is what the resource's validators say about a configuration.
func (h *harness) validate(config tftypes.Value) []*tfprotov6.Diagnostic {
	h.t.Helper()
	resp, err := h.server.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{
		TypeName: h.typeName,
		Config:   dynamic(h.t, h.typ, config),
	})
	if err != nil {
		h.t.Fatalf("validate: %v", err)
	}
	return resp.Diagnostics
}

func (h *harness) apply(prior tftypes.Value, p planned, config tftypes.Value) (tftypes.Value, []*tfprotov6.Diagnostic) {
	h.t.Helper()
	resp, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:       h.typeName,
		PriorState:     dynamic(h.t, h.typ, prior),
		PlannedState:   dynamic(h.t, h.typ, p.state),
		Config:         dynamic(h.t, h.typ, config),
		PlannedPrivate: p.private,
	})
	if err != nil {
		h.t.Fatalf("apply: %v", err)
	}
	return h.decode(resp.NewState), resp.Diagnostics
}

func (h *harness) read(state tftypes.Value) (tftypes.Value, []*tfprotov6.Diagnostic) {
	h.t.Helper()
	resp, err := h.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName:     h.typeName,
		CurrentState: dynamic(h.t, h.typ, state),
	})
	if err != nil {
		h.t.Fatalf("read: %v", err)
	}
	return h.decode(resp.NewState), resp.Diagnostics
}

func (h *harness) importState(id string) (tftypes.Value, []*tfprotov6.Diagnostic) {
	h.t.Helper()
	resp, err := h.server.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{
		TypeName: h.typeName,
		ID:       id,
	})
	if err != nil {
		h.t.Fatalf("import: %v", err)
	}
	if len(resp.ImportedResources) != 1 {
		return h.null(), resp.Diagnostics
	}
	return h.decode(resp.ImportedResources[0].State), resp.Diagnostics
}

// object is a configuration or a state written as JSON, decoded by the
// framework the way it decodes a state file. Attributes the JSON leaves out are
// null, which is also how state written before an attribute existed reads.
func (h *harness) object(src string) tftypes.Value {
	h.t.Helper()
	resp, err := h.server.UpgradeResourceState(context.Background(), &tfprotov6.UpgradeResourceStateRequest{
		TypeName: h.typeName,
		RawState: &tfprotov6.RawState{JSON: []byte(src)},
	})
	if err != nil {
		h.t.Fatalf("object %s: %v", src, err)
	}
	failOn(h.t, "object "+src, resp.Diagnostics)
	return h.decode(resp.UpgradedState)
}

// mergeForPlan builds the proposed new state of a plan request: config, with
// each computed attribute that config leaves null filled in from the same place
// in prior. It fills in top-level attributes and those inside single nested
// attributes, and leaves the contents of lists, sets, maps and blocks alone.
func mergeForPlan(t *testing.T, attributes map[string]schema.Attribute, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	merged, err := tftypes.Transform(config, func(at *tftypes.AttributePath, configured tftypes.Value) (tftypes.Value, error) {
		if !configured.IsNull() || !computedAt(attributes, at) {
			return configured, nil
		}
		found, _, err := tftypes.WalkAttributePath(prior, at)
		if errors.Is(err, tftypes.ErrInvalidStep) {
			// The path runs through a null or unknown object, so prior has
			// nothing here and the null stands.
			return configured, nil
		}
		if err != nil {
			return configured, err
		}
		return found.(tftypes.Value), nil
	})
	if err != nil {
		t.Fatalf("proposed new state: %v", err)
	}
	return merged
}

// computedAt reports whether at names a computed attribute that is top-level or
// reached through single nested attributes only.
func computedAt(attributes map[string]schema.Attribute, at *tftypes.AttributePath) bool {
	computed := false
	for _, step := range at.Steps() {
		name, isName := step.(tftypes.AttributeName)
		if !isName {
			return false
		}
		attribute, known := attributes[string(name)]
		if !known {
			return false
		}
		computed = attribute.IsComputed()
		// Anything else leaves this empty, so a further step finds nothing.
		nested, _ := attribute.(schema.SingleNestedAttribute)
		attributes = nested.Attributes
	}
	return computed
}

func failOn(t *testing.T, doing string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", doing, d.Summary, d.Detail)
		}
	}
}

// find returns the diagnostic of the given severity and summary, or nil.
func find(diags []*tfprotov6.Diagnostic, severity tfprotov6.DiagnosticSeverity, summary string) *tfprotov6.Diagnostic {
	for _, d := range diags {
		if d.Severity == severity && d.Summary == summary {
			return d
		}
	}
	return nil
}

// boolAttribute reads a top-level boolean of state: "true", "false", "null" or
// "unknown".
func boolAttribute(t *testing.T, state tftypes.Value, name string) string {
	t.Helper()
	attributes := map[string]tftypes.Value{}
	if err := state.As(&attributes); err != nil {
		t.Fatal(err)
	}
	v := attributes[name]
	switch {
	case !v.IsKnown():
		return "unknown"
	case v.IsNull():
		return "null"
	}
	var b bool
	if err := v.As(&b); err != nil {
		t.Fatal(err)
	}
	if b {
		return "true"
	}
	return "false"
}

// refusedBeta is a value of `betas` that fakeAPI refuses on an object that exists.
const refusedBeta = "refused-beta"

// fakeAPI stands in for the endpoints of one protected resource. It holds a
// single object, records every request, and fails the test if a request carries
// deletion_protection.
type fakeAPI struct {
	t    *testing.T
	base string // collection path, such as /v1/organizations/workspaces
	id   string
	// update and destroy are the requests that change and destroy the object,
	// as a method and a path below it: "POST /archive". An update that is a GET
	// changes nothing.
	update, destroy string
	// created is what the server adds to a new object: the id and its defaults.
	created []byte

	mu       sync.Mutex
	object   map[string]any
	requests []string
	// refuseUpdates makes the server answer every update with a conflict.
	refuseUpdates bool
}

func newFakeAPI(t *testing.T, base, update, destroy, created string) (*fakeAPI, *anthropic.Client) {
	t.Helper()
	api := &fakeAPI{t: t, base: base, update: update, destroy: destroy, created: []byte(created)}
	var object struct{ ID string }
	if err := json.Unmarshal(api.created, &object); err != nil || object.ID == "" {
		t.Fatalf("a new object needs an id: %s (%v)", created, err)
	}
	api.id = object.ID
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"), option.WithMaxRetries(0))
	return api, &client
}

func (api *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.requests = append(api.requests, r.Method+" "+r.URL.Path)

	raw, _ := io.ReadAll(r.Body)
	if bytes.Contains(raw, []byte("deletion_protection")) {
		api.t.Errorf("%s %s: deletion_protection was sent to the API", r.Method, r.URL.Path)
	}
	// An upload is multipart, and the object does not hold what it carries.
	body := map[string]any{}
	if len(raw) > 0 && !strings.HasPrefix(r.Header.Get("content-type"), "multipart/") {
		if err := json.Unmarshal(raw, &body); err != nil {
			api.t.Errorf("%s %s: body is not JSON: %v", r.Method, r.URL.Path, err)
		}
	}
	one := api.base + "/" + api.id
	request := r.Method + " " + r.URL.Path
	switch {
	case r.Method == http.MethodPost && r.URL.Path == api.base:
		// Decoded each time, so that no two objects share a nested one.
		api.object = map[string]any{}
		_ = json.Unmarshal(api.created, &api.object)
		write(api.object, body)
	case api.object == nil || !strings.HasPrefix(r.URL.Path, one):
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"not_found_error","message":"not found"}}`))
		return
	// Ahead of the read, which is what some updates are.
	case request == api.at(api.update) && api.refuseUpdates, strings.Contains(r.Header.Get("anthropic-beta"), refusedBeta):
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"conflict"}}`))
		return
	case r.Method == http.MethodGet && r.URL.Path == one:
	case request == api.at(api.update):
		write(api.object, body)
	case request == api.at(api.destroy):
		api.object["archived_at"] = "2026-02-01T00:00:00Z"
	default:
		api.t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
	}
	w.Header().Set("content-type", "application/json")
	_ = json.NewEncoder(w).Encode(api.object)
}

// write puts a request's body into object. What the body leaves out of a nested
// object stays, so a new object keeps the server's defaults there.
func write(object, body map[string]any) {
	for k, v := range body {
		held, isObject := object[k].(map[string]any)
		sent, sendsObject := v.(map[string]any)
		if isObject && sendsObject {
			write(held, sent)
			continue
		}
		object[k] = v
	}
}

// at is the full form of a request given as update and destroy are.
func (api *fakeAPI) at(request string) string {
	method, below, _ := strings.Cut(request, " ")
	return method + " " + api.base + "/" + api.id + below
}

// refuse sets whether the server answers updates with a conflict.
func (api *fakeAPI) refuse(updates bool) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.refuseUpdates = updates
}

// took returns the requests made since the last call.
func (api *fakeAPI) took() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	requests := api.requests
	api.requests = nil
	return requests
}
