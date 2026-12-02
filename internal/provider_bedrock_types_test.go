// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

const (
	bedrockAgent  = "anthropic_beta_bedrock_agent"
	bedrockStore  = "anthropic_beta_bedrock_memory_store"
	bedrockMemory = "anthropic_beta_bedrock_memory"
)

// onBedrock is the provider, configured for Amazon Bedrock.
func onBedrock(t *testing.T) tfprotov6.ProviderServer {
	t.Helper()
	ctx := context.Background()
	srv := providerserver.NewProtocol6(internal.NewProviderWithGatewayTransport("test", stubRoutes))()
	block := map[string]tftypes.Value{}
	for name, v := range bedrockBlock(nil) {
		block[name] = tftypes.NewValue(tftypes.String, v)
	}
	configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, block)})
	if err != nil || len(protoErrors(configured.Diagnostics)) != 0 {
		t.Fatalf("configure: %v %v", err, protoErrors(configured.Diagnostics))
	}
	return srv
}

// Each type's own Read and Delete must leave a 404 for the provider to judge, and
// its name must lead to the list of its own kind.
func TestEachBedrockTypeKeepsStateOnA404ThatProvesNothing(t *testing.T) {
	text := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
	unprotected := tftypes.NewValue(tftypes.Bool, false)
	for typeName, tc := range map[string]struct {
		state    map[string]tftypes.Value
		gone     reply
		requests map[string]string
		list     string
	}{
		bedrockAgent: {
			state:    map[string]tftypes.Value{"id": text("agent_1"), "deletion_protection": unprotected},
			gone:     noAgent,
			requests: map[string]string{"read": "GET /anthropic/v1/agents/agent_1", "delete": "POST /anthropic/v1/agents/agent_1/archive"},
			list:     listAgents,
		},
		bedrockStore: {
			state:    map[string]tftypes.Value{"id": text("memstore_1"), "deletion_protection": unprotected},
			gone:     noStore,
			requests: map[string]string{"read": "GET /anthropic/v1/memory_stores/memstore_1", "delete": "DELETE /anthropic/v1/memory_stores/memstore_1"},
			list:     listStores,
		},
		bedrockMemory: {
			state:    map[string]tftypes.Value{"id": text("mem_1"), "memory_store_id": text("memstore_1")},
			gone:     noMemory,
			requests: map[string]string{"read": "GET /anthropic/v1/memory_stores/memstore_1/memories/mem_1", "delete": "DELETE /anthropic/v1/memory_stores/memstore_1/memories/mem_1"},
			list:     listStores,
		},
	} {
		for operation, request := range tc.requests {
			for name, doubted := range map[string]bool{"gone": false, "a region without managed agents": true} {
				t.Run(typeName+": "+operation+": "+name, func(t *testing.T) {
					api := newBedrockAPI(t)
					srv := onBedrock(t)
					typ := resourceType(t, srv, typeName)
					stamp, _ := json.Marshal(map[string]string{"platform": "bedrock", "location": "us-east-1/default"})
					private, _ := json.Marshal(map[string][]byte{"platform": stamp})
					object := &tracked{t: t, srv: srv, typeName: typeName, typ: typ, private: private, state: with(t, typ, nil, tc.state)}
					if doubted {
						api.answers(noRoute, noRoute)
					} else {
						api.answers(tc.gone, listed)
					}

					held, unchanged, diags := object.run(operation)

					if errs := protoErrors(diags); held != doubted || unchanged != doubted || slices.Contains(errs, cannotTell) != doubted || len(errs) > 1 {
						t.Errorf("state holds the object: %t, unchanged: %t, errors = %q, want doubted: %t", held, unchanged, errs, doubted)
					}
					if got := api.asked(); !slices.Equal(got, []string{request, tc.list}) {
						t.Errorf("requests = %q", got)
					}
				})
			}
		}
	}
}

// oneAgent answers every request with the same agent and records what it was
// sent. A test that starts one cannot reach AWS, as with bedrockAPI.
type oneAgent struct {
	mu     sync.Mutex
	answer string
	sent   []string
}

func newOneAgent(t *testing.T) *oneAgent {
	t.Helper()
	isolateEnv(t)
	awsCredentials(t)
	api := &oneAgent{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		api.mu.Lock()
		defer api.mu.Unlock()
		api.sent = append(api.sent, r.Method+" "+r.URL.Path, string(body))
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(api.answer))
	}))
	t.Cleanup(srv.Close)
	routeGatewayTo(t, srv.URL)
	return api
}

// answers sets the agent, and forgets earlier requests.
func (api *oneAgent) answers(agent string) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.answer, api.sent = agent, nil
}

// wantSent fails unless the API took that one request, with that JSON body.
func (api *oneAgent) wantSent(t *testing.T, request, body string) {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.sent) != 2 || api.sent[0] != request {
		t.Fatalf("sent %q, want only %s", api.sent, request)
	}
	var got, want any
	if err := json.Unmarshal([]byte(api.sent[1]), &got); err != nil {
		t.Fatalf("%s: body %q: %v", request, api.sent[1], err)
	}
	if err := json.Unmarshal([]byte(body), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s sent\n %s\nwant\n %s", request, api.sent[1], body)
	}
}

// fromJSON is a configuration written as JSON. What it leaves out is null.
func fromJSON(t *testing.T, typ tftypes.Type, src string) tftypes.Value {
	t.Helper()
	v, err := (&tfprotov6.RawState{JSON: []byte(src)}).Unmarshal(typ)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return v
}

func encode(t *testing.T, typ tftypes.Type, v tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(typ, v)
	if err != nil {
		t.Fatal(err)
	}
	return &dv
}

func decode(t *testing.T, typ tftypes.Type, dv *tfprotov6.DynamicValue) tftypes.Value {
	t.Helper()
	v, err := dv.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// wantSame fails unless what doing gives is the state that the apply left.
func wantSame(t *testing.T, doing string, applied, got tftypes.Value) {
	t.Helper()
	if !got.Equal(applied) {
		diff, err := applied.Diff(got)
		t.Errorf("%s differs from the state that the apply left: %v %v", doing, diff, err)
	}
}

// wantAsPlanned fails unless the apply left every value that its plan knew.
// Terraform fails an apply that changes one.
func wantAsPlanned(t *testing.T, planned, applied tftypes.Value) {
	t.Helper()
	settled, err := tftypes.Transform(planned, func(at *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() {
			return v, nil
		}
		left, _, err := tftypes.WalkAttributePath(applied, at)
		if err != nil {
			return v, err
		}
		return left.(tftypes.Value), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	wantSame(t, "the plan", applied, settled)
}

// wantConfigured fails unless state holds what config sets, and no more items in
// a list. Terraform fails an apply that changes either.
func wantConfigured(t *testing.T, config, state tftypes.Value) {
	t.Helper()
	err := tftypes.Walk(config, func(at *tftypes.AttributePath, set tftypes.Value) (bool, error) {
		if set.IsNull() {
			return false, nil // left to the API
		}
		found, _, err := tftypes.WalkAttributePath(state, at)
		if err != nil {
			t.Errorf("state holds nothing at %s", at)
			return false, nil
		}
		held := found.(tftypes.Value)
		switch {
		case set.Type().Is(tftypes.Object{}):
			return true, nil
		case set.Type().Is(tftypes.List{}):
			var want, got []tftypes.Value
			if set.As(&want) != nil || held.As(&got) != nil || len(got) != len(want) {
				t.Errorf("%s holds %d items, and the configuration sets %d", at, len(got), len(want))
			}
			return true, nil
		case !held.Equal(set):
			t.Errorf("%s = %v, and the configuration sets %v", at, held, set)
		}
		return false, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

const (
	// Every kind of MCP server, skill and tool that only Amazon Bedrock has.
	bedrockKinds = `{
		"name": "My First Agent",
		"model": {"id": "us.anthropic.claude-sonnet-5-5"},
		"execution_identity": {"aws_role": {"role_arn": "arn:aws:iam::111122223333:role/ExampleAgentRole"}},
		"mcp_servers": [{"aws_agentcore_gateway": {
			"name": "example-mcp",
			"gateway_arn": "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5"
		}}],
		"skills": [
			{"sandbox_path": {"path": "/workspace/skills"}},
			{"s3_mount": {"s3_uri": "s3://acme-agents/skills/{session_id}/", "region": "us-east-1", "mount_path": "/mnt/team-skills"}}
		],
		"tools": [
			{"mcp_toolset": {"mcp_server_name": "example-mcp"}},
			{"memory_toolset_20261030": {
				"default_config": {"permission_policy": "always_allow"},
				"configs": [{"name": "memory_delete", "enabled": false}]
			}}
		]
	}`
	bedrockKindsSent = `{
		"name": "My First Agent",
		"model": {"id": "us.anthropic.claude-sonnet-5-5"},
		"execution_identity": {"type": "aws_role", "role_arn": "arn:aws:iam::111122223333:role/ExampleAgentRole"},
		"mcp_servers": [{
			"type": "aws_agentcore_gateway",
			"name": "example-mcp",
			"gateway_arn": "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5"
		}],
		"skills": [
			{"type": "sandbox_path", "path": "/workspace/skills"},
			{"type": "s3_mount", "s3_uri": "s3://acme-agents/skills/{session_id}/", "region": "us-east-1", "mount_path": "/mnt/team-skills"}
		],
		"tools": [
			{"type": "mcp_toolset", "mcp_server_name": "example-mcp"},
			{"type": "memory_toolset_20261030",
				"default_config": {"permission_policy": {"type": "always_allow"}},
				"configs": [{"name": "memory_delete", "enabled": false}]}
		]
	}`
	// The API fills in what a tool leaves out.
	bedrockKindsAnswered = `{
		"type": "agent", "id": "agent_011CZkYpogX7uDKUyvBTophP", "version": 1,
		"name": "My First Agent", "description": null, "system": null, "metadata": {}, "multiagent": null,
		"model": {"id": "us.anthropic.claude-sonnet-5-5", "speed": "standard"},
		"execution_identity": {"type": "aws_role", "role_arn": "arn:aws:iam::111122223333:role/ExampleAgentRole"},
		"mcp_servers": [{
			"type": "aws_agentcore_gateway",
			"name": "example-mcp",
			"gateway_arn": "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5"
		}],
		"skills": [
			{"type": "sandbox_path", "path": "/workspace/skills"},
			{"type": "s3_mount", "s3_uri": "s3://acme-agents/skills/{session_id}/", "region": "us-east-1", "mount_path": "/mnt/team-skills"}
		],
		"tools": [
			{"type": "mcp_toolset", "mcp_server_name": "example-mcp", "configs": [],
				"default_config": {"enabled": true, "permission_policy": {"type": "always_ask"}}},
			{"type": "memory_toolset_20261030",
				"configs": [{"name": "memory_delete", "type": "memory_delete", "enabled": false, "permission_policy": {"type": "always_allow"}}],
				"default_config": {"enabled": true, "permission_policy": {"type": "always_allow"}}}
		],
		"created_at": "2026-03-15T10:00:00Z", "updated_at": "2026-03-15T10:00:00Z", "archived_at": null, "resource_arn": null,
		"created_by": {"type": "role_actor", "role_id": "AROAEXAMPLEID", "arn": "arn:aws:iam::111122223333:role/ExampleRole"}
	}`

	// The same agent with none of them. The API keeps what an update leaves out
	// and empties a list that is sent as null.
	bedrockBare = `{
		"name": "My First Agent",
		"model": {"id": "us.anthropic.claude-sonnet-5-5"},
		"execution_identity": {"aws_role": {"role_arn": "arn:aws:iam::111122223333:role/ExampleAgentRole"}}
	}`
	bedrockBareSent = `{
		"version": 1,
		"name": "My First Agent",
		"model": {"id": "us.anthropic.claude-sonnet-5-5"},
		"mcp_servers": null, "skills": null, "tools": null
	}`
	bedrockBareAnswered = `{
		"type": "agent", "id": "agent_011CZkYpogX7uDKUyvBTophP", "version": 2,
		"name": "My First Agent", "description": null, "system": null, "metadata": {}, "multiagent": null,
		"model": {"id": "us.anthropic.claude-sonnet-5-5", "speed": "standard"},
		"execution_identity": {"type": "aws_role", "role_arn": "arn:aws:iam::111122223333:role/ExampleAgentRole"},
		"mcp_servers": [], "skills": [], "tools": [],
		"created_at": "2026-03-15T10:00:00Z", "updated_at": "2026-03-15T11:00:00Z", "archived_at": null, "resource_arn": null,
		"created_by": {"type": "role_actor", "role_id": "AROAEXAMPLEID", "arn": "arn:aws:iam::111122223333:role/ExampleRole"}
	}`
)

// An agent with those kinds is created as configured. A refresh and an import
// then read the same state, and the next plan changes nothing. An update that
// drops them clears them.
func TestTheKindsOnlyBedrockHasSettle(t *testing.T) {
	ctx := context.Background()
	api := newOneAgent(t)
	srv := onBedrock(t)
	typ := resourceType(t, srv, bedrockAgent)
	config := fromJSON(t, typ, bedrockKinds)
	const one = "/anthropic/v1/agents/agent_011CZkYpogX7uDKUyvBTophP"

	validated, err := srv.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{TypeName: bedrockAgent, Config: encode(t, typ, config)})
	if err != nil || len(validated.Diagnostics) != 0 {
		t.Fatalf("validate: %v %+v", err, validated.Diagnostics)
	}
	planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName: bedrockAgent, PriorState: null(t, typ), ProposedNewState: encode(t, typ, config), Config: encode(t, typ, config),
	})
	if err != nil || len(planned.Diagnostics) != 0 {
		t.Fatalf("plan: %v %+v", err, planned.Diagnostics)
	}

	api.answers(bedrockKindsAnswered)
	created, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName: bedrockAgent, PriorState: null(t, typ), PlannedState: planned.PlannedState, Config: encode(t, typ, config), PlannedPrivate: planned.PlannedPrivate,
	})
	if err != nil || len(created.Diagnostics) != 0 {
		t.Fatalf("create: %v %+v", err, created.Diagnostics)
	}
	api.wantSent(t, "POST /anthropic/v1/agents", bedrockKindsSent)
	state := decode(t, typ, created.NewState)
	if !state.IsFullyKnown() {
		t.Errorf("the create left a value unknown: %v", state)
	}
	wantConfigured(t, config, state)
	wantAsPlanned(t, decode(t, typ, planned.PlannedState), state)

	api.answers(bedrockKindsAnswered)
	read, err := srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: bedrockAgent, CurrentState: created.NewState, Private: created.Private})
	if err != nil || len(read.Diagnostics) != 0 {
		t.Fatalf("read: %v %+v", err, read.Diagnostics)
	}
	wantSame(t, "a refresh", state, decode(t, typ, read.NewState))

	imported, err := srv.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: bedrockAgent, ID: "agent_011CZkYpogX7uDKUyvBTophP"})
	if err != nil || len(imported.Diagnostics) != 0 || len(imported.ImportedResources) != 1 {
		t.Fatalf("import: %v %+v", err, imported)
	}
	wantSame(t, "an import", state, decode(t, typ, imported.ImportedResources[0].State))

	// Terraform proposes the configuration, with state's values for what only the
	// API sets. It does that inside a list's items too, which is left to the
	// provider here.
	var held map[string]tftypes.Value
	if err := state.As(&held); err != nil {
		t.Fatal(err)
	}
	fromAPI := map[string]tftypes.Value{}
	for _, name := range []string{"id", "version", "model", "deletion_protection", "created_at", "updated_at", "archived_at", "resource_arn", "created_by"} {
		fromAPI[name] = held[name]
	}
	planned, err = srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName: bedrockAgent, PriorState: created.NewState, ProposedNewState: with(t, typ, encode(t, typ, config), fromAPI), Config: encode(t, typ, config), PriorPrivate: created.Private,
	})
	if err != nil || len(planned.Diagnostics) != 0 {
		t.Fatalf("plan again: %v %+v", err, planned.Diagnostics)
	}
	wantSame(t, "the next plan", state, decode(t, typ, planned.PlannedState))

	// Terraform proposes the configuration's lists, and state's values for the rest.
	bare := fromJSON(t, typ, bedrockBare)
	empty := map[string]tftypes.Value{}
	for _, list := range []string{"mcp_servers", "skills", "tools"} {
		empty[list] = tftypes.NewValue(typ.(tftypes.Object).AttributeTypes[list], nil)
	}
	planned, err = srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName: bedrockAgent, PriorState: created.NewState, ProposedNewState: with(t, typ, created.NewState, empty), Config: encode(t, typ, bare), PriorPrivate: created.Private,
	})
	if err != nil || len(planned.Diagnostics) != 0 || len(planned.RequiresReplace) != 0 {
		t.Fatalf("plan an update: %v %+v", err, planned)
	}
	api.answers(bedrockBareAnswered)
	updated, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName: bedrockAgent, PriorState: created.NewState, PlannedState: planned.PlannedState, Config: encode(t, typ, bare), PlannedPrivate: planned.PlannedPrivate,
	})
	if err != nil || len(updated.Diagnostics) != 0 {
		t.Fatalf("update: %v %+v", err, updated.Diagnostics)
	}
	api.wantSent(t, "POST "+one, bedrockBareSent)
	wantAsPlanned(t, decode(t, typ, planned.PlannedState), decode(t, typ, updated.NewState))

	api.answers(bedrockBareAnswered)
	read, err = srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: bedrockAgent, CurrentState: updated.NewState, Private: updated.Private})
	if err != nil || len(read.Diagnostics) != 0 {
		t.Fatalf("read: %v %+v", err, read.Diagnostics)
	}
	state = decode(t, typ, read.NewState)
	wantSame(t, "a refresh", decode(t, typ, updated.NewState), state)
	for list, unset := range empty {
		if got, _, err := tftypes.WalkAttributePath(state, tftypes.NewAttributePath().WithAttributeName(list)); err != nil || !unset.Equal(got.(tftypes.Value)) {
			t.Errorf("%s = %v, and the configuration leaves it out", list, got)
		}
	}
}

// The plan of an agent on Amazon Bedrock warns about a gateway that no tool uses,
// and about a tool whose gateway is not declared.
func TestABedrockAgentsPlanChecksItsGateways(t *testing.T) {
	newOneAgent(t)
	srv := onBedrock(t)
	typ := resourceType(t, srv, bedrockAgent)
	config := encode(t, typ, fromJSON(t, typ, `{
		"name": "My First Agent",
		"model": {"id": "us.anthropic.claude-sonnet-5-5"},
		"execution_identity": {"aws_role": {"role_arn": "arn:aws:iam::111122223333:role/ExampleAgentRole"}},
		"mcp_servers": [{"aws_agentcore_gateway": {
			"name": "example-mcp",
			"gateway_arn": "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5"
		}}],
		"tools": [{"mcp_toolset": {"mcp_server_name": "example_mcp"}}]
	}`))

	planned, err := srv.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: bedrockAgent, PriorState: null(t, typ), ProposedNewState: config, Config: config,
	})

	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 || len(planned.Diagnostics) != 2 {
		t.Fatalf("plan: %v %+v", err, planned.Diagnostics)
	}
	for summary, detail := range map[string]string{
		"MCP toolset names an undeclared MCP server": `mcp_servers declares no server named exactly "example_mcp", so the apply or the agent's sessions are likely to fail. Declare the server, or correct the name.`,
		"MCP server is not used by any MCP toolset":  `No mcp_toolset in tools uses a server named exactly "example-mcp", so the apply or the agent's sessions are likely to fail. Add a tool with mcp_toolset = { mcp_server_name = "example-mcp" }, or remove the server.`,
	} {
		if got := warningDetails(planned.Diagnostics, summary); !slices.Equal(got, []string{detail}) {
			t.Errorf("%s: %q", summary, got)
		}
	}
}

// The data source must not pass off the latest version as the one asked for.
func TestTheBedrockAgentDataSourceRefusesAnotherVersion(t *testing.T) {
	for asked, wantError := range map[string]bool{"null": false, "2": false, "1": true} {
		t.Run(asked, func(t *testing.T) {
			ctx := context.Background()
			api := newOneAgent(t)
			api.answers(bedrockBareAnswered)
			srv := onBedrock(t)
			schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
			if err != nil {
				t.Fatal(err)
			}
			typ := schemas.DataSourceSchemas[bedrockAgent].ValueType()
			config := fromJSON(t, typ, `{"agent_id": "agent_011CZkYpogX7uDKUyvBTophP", "version": `+asked+`}`)

			read, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: bedrockAgent, Config: encode(t, typ, config)})
			if err != nil {
				t.Fatal(err)
			}
			if errs := protoErrors(read.Diagnostics); slices.Contains(errs, "Agent version not returned") != wantError || len(errs) > 1 {
				t.Fatalf("errors = %q, want the version error: %t", errs, wantError)
			}
			if !wantError {
				return
			}
			want := "Amazon Bedrock returned version 2 of this agent instead of version 1. Remove version to read the latest one."
			if got := read.Diagnostics[0]; got.Detail != want || !got.Attribute.Equal(tftypes.NewAttributePath().WithAttributeName("version")) {
				t.Errorf("error at %s:\n %s\nwant, at version:\n %s", got.Attribute, got.Detail, want)
			}
		})
	}
}
