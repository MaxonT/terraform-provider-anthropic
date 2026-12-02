// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// The guards compare a resource's workspace with the one Configure learned from
// the organization check, and name the credential it found when the API refuses
// a request, so a block that makes no such check knows neither.
func TestConfigureTellsTheGuardsTheCredentialsWorkspace(t *testing.T) {
	dir := isolateEnv(t)
	api := newFakeAPI(t) // answers as credentials acting in testWorkspace
	writeProfile(t, dir, "work", "tok-work", api.URL)
	respond := func(status int, headers map[string]string, body string) func(http.ResponseWriter) {
		return func(w http.ResponseWriter) {
			w.Header().Set("content-type", "application/json")
			for k, v := range headers {
				w.Header().Set(k, v)
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}
	}
	organization := map[string]string{"anthropic-organization-id": testOrg}
	noWorkspace := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respond(http.StatusOK, organization, `{"data":[]}`)(w)
	}))
	t.Cleanup(noWorkspace.Close)
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/organizations/me" {
			respond(http.StatusOK, organization, `{"id":"`+testOrg+`","type":"organization"}`)(w)
			return
		}
		respond(http.StatusUnauthorized, nil, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`)(w)
	}))
	t.Cleanup(admin.Close)
	unscoped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/organizations/me" {
			respond(http.StatusOK, organization, `{"id":"`+testOrg+`","type":"organization"}`)(w)
			return
		}
		respond(http.StatusBadRequest, nil, `{"type":"error","error":{"type":"invalid_request_error","message":"This API key is not scoped to a workspace."}}`)(w)
	}))
	t.Cleanup(unscoped.Close)

	refusingAs := func(status int, workspace string) string {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/organizations/me" {
				respond(http.StatusOK, organization, `{"id":"`+testOrg+`","type":"organization"}`)(w)
				return
			}
			respond(status, map[string]string{"anthropic-organization-id": testOrg, "anthropic-workspace-id": workspace}, `{"type":"error","error":{"type":"permission_error","message":"no"}}`)(w)
		}))
		t.Cleanup(server.Close)
		return server.URL
	}
	refusing := func(status int) string { return refusingAs(status, testWorkspace) }

	for name, tc := range map[string]struct {
		attrs              map[string]string
		want               string
		credential         string
		organizationScoped bool
	}{
		"a workspace key":                    {map[string]string{"organization_id": testOrg, "api_key": "k", "base_url": api.URL}, testWorkspace, "an API key that acts in workspace " + testWorkspace, false},
		"a workspace key and workspace_id":   {map[string]string{"organization_id": testOrg, "api_key": "k", "base_url": api.URL, "workspace_id": testWorkspace}, testWorkspace, "an API key that acts in workspace " + testWorkspace, false},
		"a token":                            {map[string]string{"organization_id": testOrg, "auth_token": "t", "base_url": api.URL}, testWorkspace, "a login or token that acts in workspace " + testWorkspace, false},
		"a profile":                          {map[string]string{"organization_id": testOrg, "profile": "work"}, testWorkspace, "a login or token that acts in workspace " + testWorkspace, false},
		"an organization-level credential":   {map[string]string{"organization_id": testOrg, "api_key": "k", "base_url": admin.URL}, "", "an Admin API key", true},
		"an organization-level token":        {map[string]string{"organization_id": testOrg, "auth_token": "t", "base_url": admin.URL}, "", "an `org:admin` login or federation token", true},
		"an org:admin token for a workspace": {map[string]string{"organization_id": testOrg, "auth_token": "t", "base_url": refusing(http.StatusForbidden)}, testWorkspace, "an `org:admin` login or federation token", true},
		"an org:admin token, no workspace":   {map[string]string{"organization_id": testOrg, "auth_token": "t", "base_url": refusingAs(http.StatusForbidden, "")}, "", "an `org:admin` login or federation token", true},
		"an org:admin token, not an id":      {map[string]string{"organization_id": testOrg, "auth_token": "t", "base_url": refusingAs(http.StatusForbidden, "default")}, "", "an `org:admin` login or federation token", true},
		"a token the probe answers with 404": {map[string]string{"organization_id": testOrg, "auth_token": "t", "base_url": refusing(http.StatusNotFound)}, "", "an `org:admin` login or federation token", true},
		"a key the probe answers with 403":   {map[string]string{"organization_id": testOrg, "api_key": "k", "base_url": refusing(http.StatusForbidden)}, "", "an Admin API key", true},
		"a key not scoped to a workspace":    {map[string]string{"organization_id": testOrg, "api_key": "k", "base_url": unscoped.URL}, "", "a personal or service account key that isn't scoped to a workspace", true},
		"the organization check turned off":  {map[string]string{"organization_id": "unchecked", "api_key": "k", "base_url": api.URL}, "", "", false},
		"a response that names no workspace": {map[string]string{"organization_id": testOrg, "api_key": "k", "base_url": noWorkspace.URL}, "", "an API key", false},
		"a token that names no workspace":    {map[string]string{"organization_id": testOrg, "auth_token": "t", "base_url": noWorkspace.URL}, "", "a login or token", false},
	} {
		t.Run(name, func(t *testing.T) {
			resp := configure(t, tc.attrs)
			if errs := errorSummaries(resp); len(errs) != 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
			got := resp.ResourceData.(*platform.ProviderData)
			if got.WorkspaceID != tc.want {
				t.Errorf("WorkspaceID = %q, want %q", got.WorkspaceID, tc.want)
			}
			if got.Credential != tc.credential || got.OrganizationScoped != tc.organizationScoped {
				t.Errorf("Credential = %q, OrganizationScoped = %t, want %q, %t", got.Credential, got.OrganizationScoped, tc.credential, tc.organizationScoped)
			}
		})
	}
}

// Watching for refusals must not cost this error: it lists where to put a credential.
func TestARunWithNoCredentialsStillSaysWhereItLooked(t *testing.T) {
	isolateEnv(t)
	api := newFakeAPI(t)
	resp := configure(t, map[string]string{"organization_id": testOrg, "base_url": api.URL})
	if errs := errorSummaries(resp); len(errs) != 1 || !strings.HasPrefix(errs[0], "Organization check failed") || !strings.Contains(errs[0], "ANTHROPIC_API_KEY") {
		t.Errorf("want the list of places the provider looked, got %v", errs)
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.requests) != 0 {
		t.Errorf("sent %d requests with no credential", len(api.requests))
	}
}

const (
	workspaceA = "wrkspc_01a"
	workspaceB = "wrkspc_01b"
	vaultType  = "anthropic_beta_vault"
)

// workspaceAPI holds one vault, in workspaceA. "key-a" and "key-b" each act in
// their own workspace, and a vault answers 404 from any workspace but its own.
// "key-admin" and "sk-ant-admin01-test" are Admin API keys: they are refused
// everywhere but the Admin API, which in turn refuses the other two.
type workspaceAPI struct {
	*httptest.Server
	mu    sync.Mutex
	paths []string
}

func newWorkspaceAPI(t *testing.T) *workspaceAPI {
	t.Helper()
	f := &workspaceAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.paths = append(f.paths, r.Method+" "+r.URL.Path)
		f.mu.Unlock()
		workspace := map[string]string{"Bearer key-a": workspaceA, "Bearer key-b": workspaceB}[r.Header.Get("Authorization")]
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		w.Header().Set("anthropic-workspace-id", workspace)
		adminKey := slices.Contains([]string{"Bearer key-admin", "Bearer sk-ant-admin01-test"}, r.Header.Get("Authorization"))
		switch adminAPI := strings.HasPrefix(r.URL.Path, "/v1/organizations/"); {
		case adminKey && !adminAPI:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"Authentication failed"}}`))
		case !adminKey && adminAPI:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"permission_error","message":"Authentication method not allowed for this endpoint"}}`))
		case r.URL.Path == "/v1/organizations/me":
			_, _ = w.Write([]byte(`{"id":"` + testOrg + `","type":"organization"}`))
		case r.URL.Path == "/v1/models":
			_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
		case r.URL.Path == "/v1/vaults/vlt_1" && workspace == workspaceA:
			_, _ = w.Write([]byte(`{"id":"vlt_1","type":"vault","display_name":"one","metadata":{},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","archived_at":null}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"not_found_error","message":"not found"}}`))
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// take returns the requests made since the last call.
func (f *workspaceAPI) take() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	paths := f.paths
	f.paths = nil
	return paths
}

// block is the real provider, configured with one provider block.
func (f *workspaceAPI) block(t *testing.T, key, workspaceID string) tfprotov6.ProviderServer {
	t.Helper()
	return f.blockWith(t, "api_key", key, workspaceID)
}

// blockWith is block with the credential in the named attribute.
func (f *workspaceAPI) blockWith(t *testing.T, attribute, credential, workspaceID string) tfprotov6.ProviderServer {
	t.Helper()
	ctx := context.Background()
	srv := providerserver.NewProtocol6(internal.NewProvider("test")())()
	objType := internal.ProviderSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	vals["organization_id"] = tftypes.NewValue(tftypes.String, testOrg)
	vals["base_url"] = tftypes.NewValue(tftypes.String, f.URL)
	vals[attribute] = tftypes.NewValue(tftypes.String, credential)
	if workspaceID != "" {
		vals["workspace_id"] = tftypes.NewValue(tftypes.String, workspaceID)
	}
	config, err := tfprotov6.NewDynamicValue(objType, tftypes.NewValue(objType, vals))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatal(err)
	}
	if errs := protoErrors(resp.Diagnostics); len(errs) != 0 {
		t.Fatalf("configure: %v", errs)
	}
	return srv
}

func protoErrors(diags []*tfprotov6.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			out = append(out, d.Summary)
		}
	}
	return out
}

func readVault(t *testing.T, srv tfprotov6.ProviderServer, state *tfprotov6.DynamicValue, private []byte) *tfprotov6.ReadResourceResponse {
	t.Helper()
	resp, err := srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: vaultType, CurrentState: state, Private: private})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestAVaultIsNotDroppedFromStateByAnotherWorkspacesCredentials(t *testing.T) {
	isolateEnv(t)
	api := newWorkspaceAPI(t)
	ctx := context.Background()

	home := api.block(t, "key-a", "")
	imported, err := home.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: vaultType, ID: "vlt_1"})
	if err != nil || len(protoErrors(imported.Diagnostics)) != 0 {
		t.Fatalf("import: %v %v", err, protoErrors(imported.Diagnostics))
	}
	state, private := imported.ImportedResources[0].State, imported.ImportedResources[0].Private
	api.take()

	// The record costs no request: the organization check already named the workspace.
	home = api.block(t, "key-a", "")
	if errs := protoErrors(readVault(t, home, state, private).Diagnostics); len(errs) != 0 {
		t.Fatalf("read from the vault's own workspace: %v", errs)
	}
	if got, want := api.take(), []string{"GET /v1/models", "GET /v1/vaults/vlt_1"}; !slices.Equal(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}

	for name, workspaceID := range map[string]string{
		"workspace_id unset":                        "",
		"workspace_id changed with the credentials": workspaceB,
	} {
		t.Run(name, func(t *testing.T) {
			elsewhere := api.block(t, "key-b", workspaceID)
			api.take()
			read := readVault(t, elsewhere, state, private)
			if errs := protoErrors(read.Diagnostics); !slices.Equal(errs, []string{"Resource belongs to another workspace"}) {
				t.Fatalf("errors = %v", errs)
			}
			if detail := read.Diagnostics[0].Detail; !strings.Contains(detail, workspaceA) || !strings.Contains(detail, workspaceB) || !strings.Contains(detail, "terraform state rm") {
				t.Errorf("the error must name both workspaces and the way out: %s", detail)
			}
			if got := api.take(); len(got) != 0 {
				t.Errorf("the refusal must come before any request, made %v", got)
			}
		})
	}
}

// resourceType is the type Terraform encodes a resource's state with.
func resourceType(t *testing.T, srv tfprotov6.ProviderServer, typeName string) tftypes.Type {
	t.Helper()
	resp, err := srv.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	return resp.ResourceSchemas[typeName].ValueType()
}

// with returns state with some attributes replaced. A nil state starts from an
// object whose attributes are all null.
func with(t *testing.T, typ tftypes.Type, state *tfprotov6.DynamicValue, attrs map[string]tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	vals := map[string]tftypes.Value{}
	if state == nil {
		for name, attrType := range typ.(tftypes.Object).AttributeTypes {
			vals[name] = tftypes.NewValue(attrType, nil)
		}
	} else {
		val, err := state.Unmarshal(typ)
		if err != nil {
			t.Fatal(err)
		}
		if err := val.As(&vals); err != nil {
			t.Fatal(err)
		}
	}
	for name, v := range attrs {
		vals[name] = v
	}
	dv, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, vals))
	if err != nil {
		t.Fatal(err)
	}
	return &dv
}

// State from an earlier version has no record. A refresh leaves it that way,
// because Terraform counts a refresh that changes private state as a change, and
// the next update adds the record.
func TestAVaultFromAnEarlierVersionGainsItsRecordWhenUpdated(t *testing.T) {
	isolateEnv(t)
	api := newWorkspaceAPI(t)
	ctx := context.Background()
	home := api.block(t, "key-a", "")
	imported, err := home.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: vaultType, ID: "vlt_1"})
	if err != nil || len(protoErrors(imported.Diagnostics)) != 0 {
		t.Fatalf("import: %v %v", err, protoErrors(imported.Diagnostics))
	}
	state := imported.ImportedResources[0].State

	read := readVault(t, home, state, nil)
	if errs := protoErrors(read.Diagnostics); len(errs) != 0 {
		t.Fatalf("read: %v", errs)
	}
	if string(read.NewState.MsgPack) != string(state.MsgPack) || strings.Contains(string(read.Private), "platform") {
		t.Errorf("the refresh changed the vault's state or its private state (%q)", read.Private)
	}

	typ := resourceType(t, home, vaultType)
	updated, err := home.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:   vaultType,
		PriorState: state,
		PlannedState: with(t, typ, state, map[string]tftypes.Value{
			"display_name": tftypes.NewValue(tftypes.String, "renamed"),
			"updated_at":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}),
		Config:         with(t, typ, nil, map[string]tftypes.Value{"display_name": tftypes.NewValue(tftypes.String, "renamed")}),
		PlannedPrivate: read.Private,
	})
	if err != nil || len(protoErrors(updated.Diagnostics)) != 0 {
		t.Fatalf("update: %v %v", err, protoErrors(updated.Diagnostics))
	}
	if errs := protoErrors(readVault(t, api.block(t, "key-b", ""), updated.NewState, updated.Private).Diagnostics); !slices.Equal(errs, []string{"Resource belongs to another workspace"}) {
		t.Errorf("after the update, errors = %v", errs)
	}
}

// Changing a resource's deletion_protection sends nothing, so it succeeds with
// any credentials. Recording their workspace could lock the resource's own out.
func TestAChangeThatSendsNothingRecordsNoWorkspace(t *testing.T) {
	isolateEnv(t)
	api := newWorkspaceAPI(t)
	elsewhere := api.block(t, "key-b", "")
	api.take()
	for _, typeName := range []string{
		"anthropic_beta_agent", "anthropic_beta_environment", "anthropic_beta_memory_store",
		"anthropic_beta_skill", "anthropic_beta_tunnel", "anthropic_beta_vault", "anthropic_skill",
	} {
		typ := resourceType(t, elsewhere, typeName)
		object := func(protected bool) *tfprotov6.DynamicValue {
			return with(t, typ, nil, map[string]tftypes.Value{
				"id":                  tftypes.NewValue(tftypes.String, "id_1"),
				"deletion_protection": tftypes.NewValue(tftypes.Bool, protected),
			})
		}
		updated, err := elsewhere.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
			TypeName: typeName, PriorState: object(true), PlannedState: object(false), Config: object(false),
		})
		if err != nil || len(protoErrors(updated.Diagnostics)) != 0 {
			t.Fatalf("%s: %v %v", typeName, err, protoErrors(updated.Diagnostics))
		}
		if got := api.take(); len(got) != 0 {
			t.Fatalf("%s: this test is about an update that sends nothing, but it made %v", typeName, got)
		}
		if strings.Contains(string(updated.Private), "platform") {
			t.Errorf("%s: recorded a workspace: %q", typeName, updated.Private)
		}
	}
}

// refusal returns the one error in diags, which must be the API's own with status.
func refusal(t *testing.T, diags []*tfprotov6.Diagnostic, status, message string) string {
	t.Helper()
	if errs := protoErrors(diags); !slices.Equal(errs, []string{"Anthropic API error: " + status}) {
		t.Fatalf("errors = %v", errs)
	}
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			if !strings.Contains(d.Detail, message) {
				t.Errorf("the error lost the API's own message: %s", d.Detail)
			}
			return d.Detail
		}
	}
	return ""
}

// null is a resource that does not exist, as the state before a create.
func null(t *testing.T, typ tftypes.Type) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, nil))
	if err != nil {
		t.Fatal(err)
	}
	return &dv
}

func TestAnAdminAPIKeyRefusedForAVaultIsToldToUseAWorkspaceCredential(t *testing.T) {
	adminKeyRefusedForAVault(t, "key-admin", "GET /v1/models", "GET /v1/organizations/me")
}

// The provider knows such a key by its text, not by a request the API refused,
// and the error must name it all the same.
func TestAnAdminAPIKeyKnownByItsPrefixIsToldToUseAWorkspaceCredential(t *testing.T) {
	adminKeyRefusedForAVault(t, "sk-ant-admin01-test", "GET /v1/organizations/me")
}

// adminKeyRefusedForAVault creates and reads a vault with key, which the
// provider must have identified with the requests in asked. The plan passes,
// because nothing asks the API about a vault that does not exist yet, so the
// apply is where the refusal shows.
func adminKeyRefusedForAVault(t *testing.T, key string, asked ...string) {
	isolateEnv(t)
	api := newWorkspaceAPI(t)
	ctx := context.Background()
	srv := api.block(t, key, "")
	if got := api.take(); !slices.Equal(got, asked) {
		t.Fatalf("the provider identified the key with %v, want %v", got, asked)
	}
	typ := resourceType(t, srv, vaultType)
	want := "\n\nThis run authenticates with an Admin API key. It is an organization-level credential, and anthropic_beta_vault is workspace-level. Most workspace-level resources need an API key or `ant auth login` profile for their workspace. The resource's documentation lists any exceptions."

	config := with(t, typ, nil, map[string]tftypes.Value{"display_name": tftypes.NewValue(tftypes.String, "one")})
	planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: vaultType, PriorState: null(t, typ), ProposedNewState: config, Config: config})
	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
		t.Fatalf("plan: %v %v", err, protoErrors(planned.Diagnostics))
	}
	created, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: vaultType, PriorState: null(t, typ), PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
	if err != nil {
		t.Fatal(err)
	}
	if detail := refusal(t, created.Diagnostics, "401 Unauthorized", "Authentication failed"); !strings.HasSuffix(detail, want) {
		t.Errorf("create: %s", detail)
	}

	state := with(t, typ, nil, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, "vlt_1")})
	if detail := refusal(t, readVault(t, srv, state, nil).Diagnostics, "401 Unauthorized", "Authentication failed"); !strings.HasSuffix(detail, want) {
		t.Errorf("read: %s", detail)
	}
}

func TestAWorkspaceKeyRefusedByTheAdminAPIIsToldToUseAnOrganizationCredential(t *testing.T) {
	isolateEnv(t)
	api := newWorkspaceAPI(t)
	ctx := context.Background()
	srv := api.block(t, "key-a", "")
	want := func(typeName string) string {
		return "\n\nThis run authenticates with an API key that acts in workspace " + workspaceA + ". " + typeName + " is organization-level, and most such resources need an organization-level credential, such as an `ant auth login --scope org:admin` profile."
	}

	typ := resourceType(t, srv, "anthropic_workspace")
	config := with(t, typ, nil, map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "one")})
	created, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: "anthropic_workspace", PriorState: null(t, typ), PlannedState: config, Config: config})
	if err != nil {
		t.Fatal(err)
	}
	if detail := refusal(t, created.Diagnostics, "403 Forbidden", "Authentication method not allowed for this endpoint"); !strings.HasSuffix(detail, want("anthropic_workspace")) {
		t.Errorf("create: %s", detail)
	}

	schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	listed, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: "anthropic_workspaces", Config: with(t, schemas.DataSourceSchemas["anthropic_workspaces"].ValueType(), nil, nil)})
	if err != nil {
		t.Fatal(err)
	}
	if detail := refusal(t, listed.Diagnostics, "403 Forbidden", "Authentication method not allowed for this endpoint"); !strings.HasSuffix(detail, want("anthropic_workspaces")) {
		t.Errorf("data source: %s", detail)
	}
}
