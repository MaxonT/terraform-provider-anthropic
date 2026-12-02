// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_tunnel_certificate_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_tunnel_certificate"
)

// A replacement archives a certificate that traffic may depend on, so only
// another certificate may cause one. An import records no PEM, so its first plan
// always has a PEM to add.
func TestOnlyAnotherCertificateReplacesTheResource(t *testing.T) {
	registered, other := newCA(t), newCA(t)
	key := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("not a key")}))
	for _, tc := range []struct {
		name string
		pem  tftypes.Value
		// The planned action for a certificate that was imported, and for one
		// that Terraform created.
		imported, created string
	}{
		{"the registered certificate", known(registered.pem), "update", "no-op"},
		{"without its last newline", known(strings.TrimSpace(registered.pem)), "update", "update"},
		{"with other line endings", known(strings.ReplaceAll(registered.pem, "\n", "\r\n")), "update", "update"},
		{"with blank lines around it", known("\n\n" + registered.pem + "\n \t\n"), "update", "update"},
		{"on one line", known(unwrapped(registered.pem)), "update", "update"},
		{"another certificate", known(other.pem), "replace", "replace"},
		// An update stores the text without sending it, so the API can't refuse
		// what else it holds.
		{"with text before it", known("Private-Lines: 1\nAAAA\n" + registered.pem), "replace", "replace"},
		{"with text after it", known(registered.pem + `{"kty":"EC","d":"AAAA"}`), "replace", "replace"},
		{"with text in a header", known(strings.Replace(registered.pem, "\n", "\nComment: AAAA\n\n", 1)), "replace", "replace"},
		{"after a damaged certificate", known("-----BEGIN CERTIFICATE-----\n!\n" + registered.pem), "replace", "replace"},
		{"longer than the API accepts", known(registered.pem + strings.Repeat("\n", 8192)), "replace", "replace"},
		{"followed by another certificate", known(registered.pem + other.pem), "replace", "replace"},
		{"after another certificate", known(other.pem + registered.pem), "replace", "replace"},
		{"followed by a private key", known(registered.pem + key), "replace", "replace"},
		{"after the start of a private key", known(key[:len(key)/2] + "\n" + registered.pem), "replace", "replace"},
		{"under another label", known(strings.ReplaceAll(registered.pem, "CERTIFICATE", "TRUSTED CERTIFICATE")), "replace", "replace"},
		{"not PEM", known("ca"), "replace", "replace"},
		{"unknown until apply", tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "replace", "replace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{}
			h := newHarness(t, api)
			h.importID("tnl_1/" + api.register(registered.pem))
			if got, _ := h.plan(tc.pem); got != tc.imported {
				t.Errorf("after an import the plan is %q, want %q", got, tc.imported)
			}

			h = newHarness(t, &fakeAPI{})
			h.apply(known(registered.pem))
			if got, _ := h.plan(tc.pem); got != tc.created {
				t.Errorf("after a create the plan is %q, want %q", got, tc.created)
			}
		})
	}
}

// The update that follows an import records the PEM and asks the API to change
// nothing, and the plan after it is empty.
func TestTheFirstApplyAfterAnImport(t *testing.T) {
	registered, other := newCA(t), newCA(t)
	for _, tc := range []struct {
		name   string
		pem    string
		action string
		writes []string
		id     string
		active []string
	}{
		{
			"the imported certificate", strings.TrimSpace(registered.pem),
			"update", nil, "tcrt_1", []string{registered.fingerprint},
		},
		{
			"another certificate", other.pem,
			"replace", []string{"POST " + collection + "/tcrt_1/archive", "POST " + collection}, "tcrt_2", []string{other.fingerprint},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{}
			h := newHarness(t, api)
			h.importID("tnl_1/" + api.register(registered.pem))
			if got := h.attribute("ca_certificate_pem"); !got.IsNull() {
				t.Fatalf("the import recorded the PEM %s, want none", got)
			}
			api.took()

			if got := h.apply(known(tc.pem)); got != tc.action {
				t.Errorf("the first apply planned %q, want %q", got, tc.action)
			}
			if got := api.took(); !slices.Equal(got, tc.writes) {
				t.Errorf("the first apply sent %q, want %q", got, tc.writes)
			}
			if got := api.active(); !slices.Equal(got, tc.active) {
				t.Errorf("the tunnel trusts %q, want %q", got, tc.active)
			}
			for name, want := range map[string]string{"id": tc.id, "ca_certificate_pem": tc.pem, "fingerprint": tc.active[0]} {
				if got := h.attribute(name); !got.Equal(known(want)) {
					t.Errorf("the state holds %s = %s, want %q", name, got, want)
				}
			}
			if got := h.apply(known(tc.pem)); got != "no-op" {
				t.Errorf("the plan after the apply is %q, want it empty", got)
			}
		})
	}
}

func known(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

// unwrapped writes a PEM block's base64 on a single line.
func unwrapped(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	last := len(lines) - 1
	return lines[0] + "\n" + strings.Join(lines[1:last], "") + "\n" + lines[last] + "\n"
}

const collection = "/v1/tunnels/tnl_1/certificates"

// fakeAPI stands in for the certificates of one tunnel. Like the API, it never
// returns a PEM.
type fakeAPI struct {
	mu           sync.Mutex
	certificates []*certificate
	writes       []string
}

type certificate struct {
	id, fingerprint string
	archived        bool
}

// register adds a certificate the way a POST does and returns its id.
func (api *fakeAPI) register(text string) string {
	api.mu.Lock()
	defer api.mu.Unlock()
	return api.add(text).id
}

func (api *fakeAPI) add(text string) *certificate {
	block, _ := pem.Decode([]byte(text))
	sum := sha256.Sum256(block.Bytes)
	c := &certificate{id: fmt.Sprintf("tcrt_%d", len(api.certificates)+1), fingerprint: hex.EncodeToString(sum[:])}
	api.certificates = append(api.certificates, c)
	return c
}

func (api *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	if r.Method != http.MethodGet {
		api.writes = append(api.writes, r.Method+" "+r.URL.Path)
	}
	w.Header().Set("content-type", "application/json")

	var found *certificate
	if r.Method == http.MethodPost && r.URL.Path == collection {
		found = api.add(gjson.GetBytes(body, "ca_certificate_pem").String())
	}
	for _, c := range api.certificates {
		switch r.Method + " " + r.URL.Path {
		case "GET " + collection + "/" + c.id:
			found = c
		case "POST " + collection + "/" + c.id + "/archive":
			found, c.archived = c, true
		}
	}
	if found == nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"not_found_error","message":"not found"}}`))
		return
	}
	archivedAt := "null"
	if found.archived {
		archivedAt = `"2026-11-02T00:00:00Z"`
	}
	_, _ = fmt.Fprintf(w, `{
		"type": "tunnel_certificate", "id": %q, "tunnel_id": "tnl_1", "fingerprint": %q,
		"created_at": "2026-11-01T00:00:00Z", "expires_at": "2027-11-01T00:00:00Z", "archived_at": %s
	}`, found.id, found.fingerprint, archivedAt)
}

// took returns the requests that change a certificate, made since the last call.
func (api *fakeAPI) took() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	writes := api.writes
	api.writes = nil
	return writes
}

// active returns the fingerprints of the certificates that are not archived.
func (api *fakeAPI) active() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	var fingerprints []string
	for _, c := range api.certificates {
		if !c.archived {
			fingerprints = append(fingerprints, c.fingerprint)
		}
	}
	return fingerprints
}

// harness stands in for Terraform and its state. It drives the resource
// through the plugin framework's protocol server, so that the schema's plan
// modifiers run, and needs no Terraform binary. It follows the harness in
// internal/deletionprotection, whose test package can't be imported.
type harness struct {
	t      *testing.T
	server tfprotov6.ProviderServer
	typ    tftypes.Object
	// computed names the attributes that keep their prior value when the
	// configuration leaves them out.
	computed map[string]bool
	state    tftypes.Value
}

const typeName = "anthropic_beta_tunnel_certificate"

func newHarness(t *testing.T, api http.Handler) *harness {
	t.Helper()
	ctx := context.Background()
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("key"), option.WithMaxRetries(0))

	schema := beta_tunnel_certificate.ResourceSchema(ctx)
	h := &harness{
		t:        t,
		server:   providerserver.NewProtocol6(certificateOnly{&client})(),
		typ:      schema.Type().TerraformType(ctx).(tftypes.Object),
		computed: map[string]bool{},
	}
	h.state = h.null()
	for name, attribute := range schema.Attributes {
		h.computed[name] = attribute.IsComputed()
	}
	empty := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov6.NewDynamicValue(empty, tftypes.NewValue(empty, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := h.server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("configure provider: %v", err)
	}
	h.failOn("configure provider", resp.Diagnostics)
	return h
}

// certificateOnly is a provider that serves the tunnel certificate alone.
type certificateOnly struct{ client *anthropic.Client }

func (certificateOnly) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "anthropic"
}

func (certificateOnly) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (p certificateOnly) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.client
}

func (certificateOnly) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{beta_tunnel_certificate.NewResource}
}

func (certificateOnly) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// importID does what `terraform import` does: the state becomes what the import
// returns.
func (h *harness) importID(id string) {
	h.t.Helper()
	resp, err := h.server.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{
		TypeName: typeName,
		ID:       id,
	})
	if err != nil {
		h.t.Fatalf("import: %v", err)
	}
	h.failOn("import", resp.Diagnostics)
	h.state = h.decode(resp.ImportedResources[0].State)
}

// apply does what `terraform apply` does with a configuration that sets
// ca_certificate_pem to text: it plans and applies the plan. It returns the
// planned action. A replacement destroys first, which is Terraform's default order.
func (h *harness) apply(text tftypes.Value) string {
	h.t.Helper()
	action, planned := h.plan(text)
	switch action {
	case "no-op":
		return action
	case "replace":
		destroyed, _ := h.planned(h.null())
		h.change(destroyed, h.null())
		_, planned = h.plan(text)
	}
	h.change(planned, h.config(text))
	return action
}

// plan does what `terraform plan` does with a configuration that sets
// ca_certificate_pem to text: it refreshes the state and plans. It returns the
// planned action and state.
func (h *harness) plan(text tftypes.Value) (string, tftypes.Value) {
	h.t.Helper()
	if !h.state.IsNull() {
		resp, err := h.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
			TypeName:     typeName,
			CurrentState: h.dynamic(h.state),
		})
		if err != nil {
			h.t.Fatalf("refresh: %v", err)
		}
		h.failOn("refresh", resp.Diagnostics)
		h.state = h.decode(resp.NewState)
	}
	planned, replace := h.planned(h.config(text))
	switch {
	case h.state.IsNull():
		return "create", planned
	case replace:
		return "replace", planned
	case planned.Equal(h.state):
		return "no-op", planned
	}
	return "update", planned
}

// planned returns the planned state for a whole configuration, and whether
// reaching it takes a replacement.
func (h *harness) planned(config tftypes.Value) (tftypes.Value, bool) {
	h.t.Helper()
	resp, err := h.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         typeName,
		PriorState:       h.dynamic(h.state),
		ProposedNewState: h.dynamic(h.proposedNew(config)),
		Config:           h.dynamic(config),
	})
	if err != nil {
		h.t.Fatalf("plan: %v", err)
	}
	h.failOn("plan", resp.Diagnostics)
	return h.decode(resp.PlannedState), len(resp.RequiresReplace) > 0
}

// change applies a plan and keeps the new state.
func (h *harness) change(planned, config tftypes.Value) {
	h.t.Helper()
	resp, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     typeName,
		PriorState:   h.dynamic(h.state),
		PlannedState: h.dynamic(planned),
		Config:       h.dynamic(config),
	})
	if err != nil {
		h.t.Fatalf("apply: %v", err)
	}
	h.failOn("apply", resp.Diagnostics)
	h.state = h.decode(resp.NewState)
}

// config is a configuration that sets tunnel_id and ca_certificate_pem alone.
func (h *harness) config(text tftypes.Value) tftypes.Value {
	attributes := make(map[string]tftypes.Value, len(h.typ.AttributeTypes))
	for name, typ := range h.typ.AttributeTypes {
		attributes[name] = tftypes.NewValue(typ, nil)
	}
	attributes["tunnel_id"] = known("tnl_1")
	attributes["ca_certificate_pem"] = text
	return tftypes.NewValue(h.typ, attributes)
}

// proposedNew merges the state and the configuration the way Terraform does
// before it asks a provider to plan: a configured value wins, and a computed
// attribute that the configuration leaves out keeps its prior value.
func (h *harness) proposedNew(config tftypes.Value) tftypes.Value {
	h.t.Helper()
	if h.state.IsNull() || config.IsNull() {
		return config
	}
	var before, configured map[string]tftypes.Value
	if err := h.state.As(&before); err != nil {
		h.t.Fatal(err)
	}
	if err := config.As(&configured); err != nil {
		h.t.Fatal(err)
	}
	proposed := make(map[string]tftypes.Value, len(configured))
	for name, value := range configured {
		if value.IsNull() && h.computed[name] {
			value = before[name]
		}
		proposed[name] = value
	}
	return tftypes.NewValue(h.typ, proposed)
}

// attribute returns the value that the state holds for a top-level attribute.
func (h *harness) attribute(name string) tftypes.Value {
	h.t.Helper()
	var attributes map[string]tftypes.Value
	if err := h.state.As(&attributes); err != nil {
		h.t.Fatal(err)
	}
	return attributes[name]
}

// null is the absent resource: the state before a create, and the
// configuration and the planned state of a destroy.
func (h *harness) null() tftypes.Value {
	return tftypes.NewValue(h.typ, nil)
}

func (h *harness) dynamic(v tftypes.Value) *tfprotov6.DynamicValue {
	h.t.Helper()
	dv, err := tfprotov6.NewDynamicValue(h.typ, v)
	if err != nil {
		h.t.Fatalf("encode value: %v", err)
	}
	return &dv
}

func (h *harness) decode(dv *tfprotov6.DynamicValue) tftypes.Value {
	h.t.Helper()
	v, err := dv.Unmarshal(h.typ)
	if err != nil {
		h.t.Fatalf("decode value: %v", err)
	}
	return v
}

func (h *harness) failOn(doing string, diags []*tfprotov6.Diagnostic) {
	h.t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			h.t.Fatalf("%s: %s: %s", doing, d.Summary, d.Detail)
		}
	}
}
