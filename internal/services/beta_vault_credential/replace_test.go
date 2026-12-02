// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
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
	"github.com/tidwall/gjson"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault_credential"
)

// The API keeps the token_endpoint_auth type a credential was created with, and
// an update changes only the secret. So another type must replace the
// credential: sent as an update it would be planned again after every apply.
func TestAChangedTokenEndpointAuthTypeReplacesTheCredential(t *testing.T) {
	const first = collection + "/vcrd_1"
	for _, tc := range []struct {
		name     string
		from, to string
		action   string
		writes   []string
		holds    string
	}{
		{
			"client_secret_basic to client_secret_post",
			endpointAuth("client_secret_basic", "one", 1), endpointAuth("client_secret_post", "one", 1),
			"replace", []string{"DELETE " + first, "POST " + collection}, "client_secret_post one",
		},
		{
			"client_secret_post to client_secret_basic",
			endpointAuth("client_secret_post", "one", 1), endpointAuth("client_secret_basic", "one", 1),
			"replace", []string{"DELETE " + first, "POST " + collection}, "client_secret_basic one",
		},
		{
			"a new client_secret_basic secret",
			endpointAuth("client_secret_basic", "one", 1), endpointAuth("client_secret_basic", "two", 2),
			"update", []string{"POST " + first}, "client_secret_basic two",
		},
		{
			"a new client_secret_post secret",
			endpointAuth("client_secret_post", "one", 1), endpointAuth("client_secret_post", "two", 2),
			"update", []string{"POST " + first}, "client_secret_post two",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{}
			h := newHarness(t, api)
			if got := h.apply(tc.from); got != "create" {
				t.Fatalf("the first apply planned %q, want a create", got)
			}
			api.took()

			if got := h.apply(tc.to); got != tc.action {
				t.Errorf("the change planned %q, want %q", got, tc.action)
			}
			if got := api.took(); !slices.Equal(got, tc.writes) {
				t.Errorf("the apply sent %q, want %q", got, tc.writes)
			}
			if got := api.holds(); got != tc.holds {
				t.Errorf("the API holds %q, want %q", got, tc.holds)
			}
			if got := h.apply(tc.to); got != "no-op" {
				t.Errorf("the plan after the apply is %q, want it empty", got)
			}
		})
	}
}

// endpointAuth is the configuration of a credential, as JSON, whose
// token_endpoint_auth is of the given type. It sets every nested attribute that
// the API would otherwise fill in.
func endpointAuth(authType, secret string, version int) string {
	return fmt.Sprintf(`{
		"vault_id": "vlt_1",
		"auth": {"mcp_oauth": {
			"access_token_wo": "access", "access_token_wo_version": 1,
			"mcp_server_url": "https://mcp.example.com/sse", "expires_at": "2099-01-01T00:00:00Z",
			"refresh": {
				"client_id": "client", "refresh_token_wo": "refresh", "refresh_token_wo_version": 1,
				"token_endpoint": "https://auth.example.com/token", "scope": "read",
				"token_endpoint_auth": {%q: {"client_secret_wo": %q, "client_secret_wo_version": %d}}
			}
		}}
	}`, authType, secret, version)
}

const collection = "/v1/vaults/vlt_1/credentials"

// fakeAPI stands in for the credentials of a vault that holds at most one.
type fakeAPI struct {
	mu      sync.Mutex
	created int
	// id is empty while the vault holds no credential.
	id, authType, secret string
	writes               []string
}

func (api *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	sent := gjson.GetBytes(body, "auth.refresh.token_endpoint_auth")
	if r.Method != http.MethodGet {
		api.writes = append(api.writes, r.Method+" "+r.URL.Path)
	}
	w.Header().Set("content-type", "application/json")

	switch {
	case r.Method == http.MethodPost && r.URL.Path == collection:
		api.created++
		api.id = fmt.Sprintf("vcrd_%d", api.created)
		api.authType, api.secret = sent.Get("type").String(), sent.Get("client_secret").String()
	case api.id == "" || r.URL.Path != collection+"/"+api.id:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"not_found_error","message":"not found"}}`))
		return
	case r.Method == http.MethodPost:
		// An update takes the secret and leaves the type as it was.
		if secret := sent.Get("client_secret"); secret.Exists() {
			api.secret = secret.String()
		}
	case r.Method == http.MethodDelete:
		_, _ = fmt.Fprintf(w, `{"type": "vault_credential_deleted", "id": %q}`, api.id)
		api.id, api.authType, api.secret = "", "", ""
		return
	}
	_, _ = fmt.Fprintf(w, `{
		"type": "vault_credential", "id": %q, "vault_id": "vlt_1", "display_name": null, "metadata": {},
		"auth": {
			"type": "mcp_oauth", "mcp_server_url": "https://mcp.example.com/sse", "expires_at": "2099-01-01T00:00:00Z",
			"refresh": {
				"client_id": "client", "token_endpoint": "https://auth.example.com/token",
				"token_endpoint_auth": {"type": %q}, "resource": null, "scope": "read"
			}
		},
		"created_at": "2026-11-01T00:00:00Z", "updated_at": "2026-11-01T00:00:00Z", "archived_at": null
	}`, api.id, api.authType)
}

// took returns the requests that change a credential, made since the last call.
func (api *fakeAPI) took() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	writes := api.writes
	api.writes = nil
	return writes
}

// holds returns the credential's token_endpoint_auth type and its secret.
func (api *fakeAPI) holds() string {
	api.mu.Lock()
	defer api.mu.Unlock()
	return api.authType + " " + api.secret
}

// harness stands in for Terraform and its state. It drives the resource
// through the plugin framework's protocol server, so that the schema's plan
// modifiers run, and needs no Terraform binary. It follows the harness in
// internal/deletionprotection, whose test package can't be imported.
type harness struct {
	t      *testing.T
	server tfprotov6.ProviderServer
	schema schema.Schema
	typ    tftypes.Type
	state  tftypes.Value
}

const typeName = "anthropic_beta_vault_credential"

func newHarness(t *testing.T, api http.Handler) *harness {
	t.Helper()
	ctx := context.Background()
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("key"), option.WithMaxRetries(0))

	resourceSchema := beta_vault_credential.ResourceSchema(ctx)
	h := &harness{
		t:      t,
		server: providerserver.NewProtocol6(credentialOnly{&client})(),
		schema: resourceSchema,
		typ:    resourceSchema.Type().TerraformType(ctx),
	}
	h.state = h.null()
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

// credentialOnly is a provider that serves the vault credential alone.
type credentialOnly struct{ client *anthropic.Client }

func (credentialOnly) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "anthropic"
}

func (credentialOnly) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (p credentialOnly) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.client
}

func (credentialOnly) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{beta_vault_credential.NewResource}
}

func (credentialOnly) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// apply does what `terraform apply` does with a configuration, written as JSON:
// it refreshes the state, plans and applies the plan. It returns the planned
// action. A replacement destroys first, which is Terraform's default order.
func (h *harness) apply(src string) string {
	h.t.Helper()
	config := h.config(src)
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

	action := "update"
	planned, replace := h.plan(config)
	switch {
	case h.state.IsNull():
		action = "create"
	case planned.Equal(h.state):
		return "no-op"
	case replace:
		action = "replace"
		destroyed, _ := h.plan(h.null())
		h.change(destroyed, h.null())
		planned, _ = h.plan(config)
	}
	h.change(planned, config)
	return action
}

// config reads a configuration written as JSON.
func (h *harness) config(src string) tftypes.Value {
	h.t.Helper()
	config, err := tfprotov6.RawState{JSON: []byte(src)}.Unmarshal(h.typ)
	if err != nil {
		h.t.Fatalf("configuration %s: %v", src, err)
	}
	return config
}

// plan returns the planned state and whether reaching it takes a replacement.
func (h *harness) plan(config tftypes.Value) (tftypes.Value, bool) {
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

// proposedNew merges the state and the configuration the way Terraform does
// before it asks a provider to plan: a configured value wins, and a computed
// attribute that the configuration leaves out keeps its prior value, at any
// depth.
func (h *harness) proposedNew(config tftypes.Value) tftypes.Value {
	h.t.Helper()
	if h.state.IsNull() || config.IsNull() {
		return config
	}
	proposed, err := tftypes.Transform(config, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if !v.IsNull() {
			return v, nil
		}
		attribute, err := h.schema.AttributeAtTerraformPath(context.Background(), p)
		if err != nil || !attribute.IsComputed() {
			return v, nil
		}
		if prior, _, err := tftypes.WalkAttributePath(h.state, p); err == nil {
			return prior.(tftypes.Value), nil
		}
		return v, nil
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return proposed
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
