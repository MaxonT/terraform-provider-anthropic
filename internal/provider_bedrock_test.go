// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
)

const (
	agentType  = "anthropic_beta_agent"
	cannotTell = "Cannot tell whether the resource exists"
	listAgents = "GET /anthropic/v1/agents?limit=1"
	listStores = "GET /anthropic/v1/memory_stores?limit=1"

	// These start as the names of the types for Amazon Bedrock do.
	agentStandIn  = "anthropic_beta_bedrock_agent_stand_in"
	storeStandIn  = "anthropic_beta_bedrock_memory_store_stand_in"
	memoryStandIn = "anthropic_beta_bedrock_memory_stand_in"
	otherStandIn  = "anthropic_beta_bedrock_stand_in"
)

// standIn is a generated resource under a name that Amazon Bedrock serves. Its
// Read and Delete take a 404 as every generated resource does.
type standIn struct {
	*beta_agent.BetaAgentResource
	typeName string
}

func (r standIn) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.typeName
}

// withStandIns is the real provider with those types added.
type withStandIns struct{ provider.Provider }

func (p withStandIns) Resources(ctx context.Context) []func() resource.Resource {
	all := p.Provider.Resources(ctx)
	for _, typeName := range []string{agentStandIn, storeStandIn, memoryStandIn, otherStandIn} {
		all = append(all, platform.GuardResource(func() resource.Resource {
			return standIn{beta_agent.NewResource().(*beta_agent.BetaAgentResource), typeName}
		}))
	}
	return all
}

// reply is one answer of bedrockAPI. A status of 0 drops the connection.
type reply struct {
	status int
	body   string
}

func notFound(message string) reply {
	return reply{http.StatusNotFound, fmt.Sprintf(`{"type":"error","error":{"type":"not_found_error","message":%q}}`, message)}
}

func failure(status int) reply {
	return reply{status, `{"type":"error","error":{"type":"some_error","message":"no"}}`}
}

// These are the answers of Amazon Bedrock.
var (
	found       = reply{http.StatusOK, `{"id":"agent_1","type":"agent","name":"one","model":{"id":"m"},"version":1,"archived_at":null}`}
	archived    = reply{http.StatusOK, `{"id":"agent_1","type":"agent","name":"one","model":{"id":"m"},"version":1,"archived_at":"2026-01-02T03:04:05Z"}`}
	listed      = reply{http.StatusOK, `{"data":[],"next_page":null}`}
	noAgent     = notFound("no such agent")
	noStore     = notFound("no such memory store")
	noMemory    = notFound("memory `mem_1` not found")
	noRoute     = notFound("no such route")
	noProject   = notFound("the project does not exist")
	unknownPath = reply{http.StatusNotFound, "<UnknownOperationException/>\n"}
)

// bedrockAPI gives one answer to a list of agents, one to a list of memory
// stores and one to every other request, and records what it was asked. A test
// that starts one cannot reach AWS: its credentials are fake, and every gateway
// request comes here.
type bedrockAPI struct {
	*httptest.Server
	mu                     sync.Mutex
	object, agents, stores reply
	requests               []string
}

func newBedrockAPI(t *testing.T) *bedrockAPI {
	t.Helper()
	isolateEnv(t)
	awsCredentials(t)
	api := &bedrockAPI{}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		answer := api.object
		switch r.URL.Path {
		case "/anthropic/v1/agents":
			answer = api.agents
		case "/anthropic/v1/memory_stores":
			answer = api.stores
			// Without this header Amazon Bedrock answers 404 here, whatever it serves.
			if !slices.Contains(r.Header.Values("anthropic-beta"), "managed-agents-2026-04-01") {
				answer = notFound("This API requires the `managed-agents-2026-04-01` value")
			}
		}
		api.requests = append(api.requests, r.Method+" "+r.URL.RequestURI())
		api.mu.Unlock()
		if answer.status == 0 {
			panic(http.ErrAbortHandler)
		}
		// The Go SDK would try a 5xx again.
		w.Header().Set("x-should-retry", "false")
		w.Header()["Content-Type"] = nil
		if strings.HasPrefix(answer.body, "{") {
			w.Header().Set("content-type", "application/json")
			if answer.status == http.StatusNotFound {
				w.Header().Set("x-amzn-errortype", "ResourceNotFoundException")
			}
		}
		w.WriteHeader(answer.status)
		_, _ = w.Write([]byte(strings.ReplaceAll(answer.body, "{token}", r.Header.Get("X-Amz-Security-Token"))))
	}))
	t.Cleanup(api.Close)
	routeGatewayTo(t, api.URL)
	return api
}

// answers sets what the API says from now on, with one answer for both lists,
// and forgets earlier requests.
func (api *bedrockAPI) answers(object, list reply) { api.answersEach(object, list, list) }

func (api *bedrockAPI) answersEach(object, agents, stores reply) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.object, api.agents, api.stores, api.requests = object, agents, stores, nil
}

func (api *bedrockAPI) asked() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	return slices.Clone(api.requests)
}

// tracked is one provider process and an object in its state.
type tracked struct {
	t        *testing.T
	srv      tfprotov6.ProviderServer
	typeName string
	typ      tftypes.Type
	state    *tfprotov6.DynamicValue
	private  []byte
}

// track configures the provider with block. owner is the record in state of
// where the object lives.
func track(t *testing.T, typeName string, block, owner map[string]string) *tracked {
	t.Helper()
	ctx := context.Background()
	srv := providerserver.NewProtocol6(withStandIns{internal.NewProviderWithGatewayTransport("test", stubRoutes)})()
	vals := map[string]tftypes.Value{}
	for name, v := range block {
		vals[name] = tftypes.NewValue(tftypes.String, v)
	}
	configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, vals)})
	if err != nil || len(protoErrors(configured.Diagnostics)) != 0 {
		t.Fatalf("configure: %v %v", err, protoErrors(configured.Diagnostics))
	}
	var private []byte
	if owner != nil {
		stamp, _ := json.Marshal(owner)
		private, _ = json.Marshal(map[string][]byte{"platform": stamp})
	}
	typ := resourceType(t, srv, typeName)
	return &tracked{t: t, srv: srv, typeName: typeName, typ: typ, private: private, state: with(t, typ, nil, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "agent_1"),
		"deletion_protection": tftypes.NewValue(tftypes.Bool, false),
	})}
}

func trackOnBedrock(t *testing.T, typeName string) *tracked {
	t.Helper()
	return track(t, typeName, bedrockBlock(nil), map[string]string{"platform": "bedrock", "location": "us-east-1/default"})
}

// run is a refresh or a destroy of the object. It reports whether state still
// holds the object, and whether it holds it unchanged.
func (o *tracked) run(operation string) (held, unchanged bool, diags []*tfprotov6.Diagnostic) {
	o.t.Helper()
	ctx := context.Background()
	var after *tfprotov6.DynamicValue
	switch operation {
	case "read":
		resp, err := o.srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: o.typeName, CurrentState: o.state, Private: o.private})
		if err != nil {
			o.t.Fatal(err)
		}
		after, diags = resp.NewState, resp.Diagnostics
	case "delete":
		null, err := tfprotov6.NewDynamicValue(o.typ, tftypes.NewValue(o.typ, nil))
		if err != nil {
			o.t.Fatal(err)
		}
		resp, err := o.srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: o.typeName, PriorState: o.state, PlannedState: &null, Config: &null, PlannedPrivate: o.private})
		if err != nil {
			o.t.Fatal(err)
		}
		after, diags = resp.NewState, resp.Diagnostics
	}
	was, err := o.state.Unmarshal(o.typ)
	if err != nil {
		o.t.Fatal(err)
	}
	is, err := after.Unmarshal(o.typ)
	if err != nil {
		o.t.Fatal(err)
	}
	return !is.IsNull(), is.Equal(was), diags
}

// Where Claude Managed Agents isn't available, or the project doesn't exist,
// every request answers 404. Taken as final, that empties state, and the next
// apply creates everything again.
func TestABedrock404IsBelievedOnlyWhileBedrockAnswers(t *testing.T) {
	for _, tc := range []struct {
		name         string
		object, list reply
		// doubted says that the run fails and leaves the object in state.
		doubted bool
	}{
		{name: "the object is gone", object: noAgent, list: listed},
		{name: "a role that may not list agents", object: noAgent, list: failure(http.StatusForbidden)},
		{name: "a region without managed agents", object: noRoute, list: noRoute, doubted: true},
		{name: "a project that does not exist", object: noProject, list: noProject, doubted: true},
		{name: "a path that AWS does not know", object: unknownPath, list: unknownPath, doubted: true},
		{name: "the region goes away after the object's answer", object: noAgent, list: noRoute, doubted: true},
		{name: "an empty 404", object: reply{status: http.StatusNotFound}, list: reply{status: http.StatusNotFound}, doubted: true},
		{name: "a page from something in between", object: reply{http.StatusNotFound, "<html>Not Found</html>"}, list: reply{http.StatusNotFound, "<html>Not Found</html>"}, doubted: true},
		{name: "the list is refused as invalid", object: noAgent, list: failure(http.StatusBadRequest), doubted: true},
		{name: "the list is not authenticated", object: noAgent, list: failure(http.StatusUnauthorized), doubted: true},
		{name: "the list is rate-limited", object: noAgent, list: failure(http.StatusTooManyRequests), doubted: true},
		{name: "the list fails", object: noAgent, list: failure(http.StatusInternalServerError), doubted: true},
	} {
		for operation, request := range map[string]string{"read": "GET /v1/agents/agent_1", "delete": "POST /v1/agents/agent_1/archive"} {
			t.Run(operation+": "+tc.name, func(t *testing.T) {
				api := newBedrockAPI(t)
				object := trackOnBedrock(t, agentStandIn)
				api.answers(tc.object, tc.list)

				held, unchanged, diags := object.run(operation)

				if held != tc.doubted || unchanged != tc.doubted {
					t.Errorf("state holds the object: %t, unchanged: %t, want %t", held, unchanged, tc.doubted)
				}
				var want []string
				if tc.doubted {
					want = []string{cannotTell}
				}
				if got := protoErrors(diags); !slices.Equal(got, want) {
					t.Errorf("errors = %q, want %q", got, want)
				}
				if dropped := len(warningDetails(diags, "Resource not found")) == 1; dropped != (operation == "read" && !tc.doubted) {
					t.Errorf("the run says that it drops the object: %t", dropped)
				}
				if got := api.asked(); !slices.Equal(got, []string{request, listAgents}) {
					t.Errorf("requests = %q", got)
				}
			})
		}
	}
}

func TestABedrock404IsDoubtedWhenNothingAnswersTheList(t *testing.T) {
	api := newBedrockAPI(t)
	object := trackOnBedrock(t, agentStandIn)
	api.answers(noAgent, reply{})

	held, unchanged, diags := object.run("read")

	if got := protoErrors(diags); !held || !unchanged || !slices.Equal(got, []string{cannotTell}) {
		t.Errorf("state holds the object: %t, unchanged: %t, errors = %q", held, unchanged, got)
	}
}

// A region can have agents and not memory stores, or the other way round.
func TestABedrock404IsCheckedAgainstAListOfItsOwnKind(t *testing.T) {
	for _, tc := range []struct {
		name, typeName         string
		object, agents, stores reply
		list                   string
		doubted                bool
	}{
		{name: "agents only: an agent is gone", typeName: agentStandIn, object: noAgent, agents: listed, stores: noRoute, list: listAgents},
		{name: "agents only: a store", typeName: storeStandIn, object: noRoute, agents: listed, stores: noRoute, list: listStores, doubted: true},
		{name: "agents only: a memory", typeName: memoryStandIn, object: noRoute, agents: listed, stores: noRoute, list: listStores, doubted: true},
		{name: "stores only: an agent", typeName: agentStandIn, object: noRoute, agents: noRoute, stores: listed, list: listAgents, doubted: true},
		{name: "stores only: a store is gone", typeName: storeStandIn, object: noStore, agents: noRoute, stores: listed, list: listStores},
		{name: "stores only: a memory is gone", typeName: memoryStandIn, object: noMemory, agents: noRoute, stores: listed, list: listStores},
		{name: "a memory's store is gone", typeName: memoryStandIn, object: noStore, agents: listed, stores: listed, list: listStores},
		{name: "a role that may not list stores", typeName: storeStandIn, object: noStore, agents: noRoute, stores: failure(http.StatusForbidden), list: listStores},
		{name: "a type of neither kind is gone", typeName: otherStandIn, object: noAgent, agents: listed, stores: noRoute, list: listAgents},
		{name: "a type of neither kind", typeName: otherStandIn, object: noRoute, agents: noRoute, stores: listed, list: listAgents, doubted: true},
	} {
		for _, operation := range []string{"read", "delete"} {
			t.Run(operation+": "+tc.name, func(t *testing.T) {
				api := newBedrockAPI(t)
				object := trackOnBedrock(t, tc.typeName)
				api.answersEach(tc.object, tc.agents, tc.stores)

				held, unchanged, diags := object.run(operation)

				if errs := protoErrors(diags); held != tc.doubted || unchanged != tc.doubted || slices.Contains(errs, cannotTell) != tc.doubted {
					t.Errorf("state holds the object: %t, unchanged: %t, errors = %q, want doubted: %t", held, unchanged, errs, tc.doubted)
				}
				if got := api.asked(); len(got) != 2 || got[1] != tc.list {
					t.Errorf("requests = %q, want the second to be %s", got, tc.list)
				}
			})
		}
	}
}

// Only a 404 is worth a second request.
func TestBedrockIsAskedNothingMoreWithoutA404(t *testing.T) {
	for _, tc := range []struct {
		name, operation string
		object          reply
		held            bool
		errors          []string
	}{
		{name: "found", operation: "read", object: found, held: true},
		{name: "archived outside Terraform", operation: "read", object: archived},
		{name: "archived", operation: "delete", object: archived},
		{name: "refused", operation: "read", object: failure(http.StatusForbidden), held: true, errors: []string{"Anthropic API error: 403 Forbidden"}},
		{name: "refused", operation: "delete", object: failure(http.StatusForbidden), held: true, errors: []string{"Anthropic API error: 403 Forbidden"}},
		{name: "failed", operation: "read", object: failure(http.StatusInternalServerError), held: true, errors: []string{"Anthropic API error: 500 Internal Server Error"}},
	} {
		t.Run(tc.operation+": "+tc.name, func(t *testing.T) {
			api := newBedrockAPI(t)
			object := trackOnBedrock(t, agentStandIn)
			api.answers(tc.object, noRoute)

			held, _, diags := object.run(tc.operation)

			if got := protoErrors(diags); held != tc.held || !slices.Equal(got, tc.errors) {
				t.Errorf("state holds the object: %t, errors = %q", held, got)
			}
			if got := api.asked(); len(got) != 1 || got[0] == listAgents {
				t.Errorf("requests = %q", got)
			}
		})
	}
}

// A check at the start of a run would pass here.
func TestARegionThatStopsAnsweringDuringARunKeepsState(t *testing.T) {
	api := newBedrockAPI(t)
	object := trackOnBedrock(t, agentStandIn)

	api.answers(found, listed)
	if held, _, diags := object.run("read"); !held || len(protoErrors(diags)) != 0 {
		t.Fatalf("state holds the object: %t, errors = %q", held, protoErrors(diags))
	}
	// One good answer from the list must not vouch for a later 404.
	api.answers(noAgent, listed)
	if held, _, diags := object.run("read"); held || len(protoErrors(diags)) != 0 {
		t.Fatalf("state holds the object: %t, errors = %q", held, protoErrors(diags))
	}

	api.answers(noRoute, noRoute)
	for _, operation := range []string{"read", "delete"} {
		held, unchanged, diags := object.run(operation)
		if got := protoErrors(diags); !held || !unchanged || !slices.Equal(got, []string{cannotTell}) {
			t.Errorf("%s: state holds the object: %t, unchanged: %t, errors = %q", operation, held, unchanged, got)
		}
	}
	if got := api.asked(); len(got) != 4 || got[1] != listAgents || got[3] != listAgents {
		t.Errorf("requests = %q", got)
	}
}

// Terraform prints the error, and the list carries the session token.
func TestTheErrorForADoubtedBedrock404(t *testing.T) {
	api := newBedrockAPI(t)
	t.Setenv("AWS_SESSION_TOKEN", "session-token")
	object := trackOnBedrock(t, agentStandIn)
	api.answers(noRoute, notFound("no such route for {token}"))

	_, _, diags := object.run("read")

	if len(diags) != 1 || diags[0].Summary != cannotTell {
		t.Fatalf("diagnostics = %+v", diags)
	}
	const advice = "Amazon Bedrock answered \"not found\" for this " + agentStandIn + ", and a list request failed too, so the resource may still exist. Nothing was changed. Check that your AWS account has Claude Managed Agents in aws_region and that the project in workspace_id exists, then try again. Run `terraform state rm` only if the resource is gone.\n\n"
	cause, ok := strings.CutPrefix(diags[0].Detail, advice)
	if !ok {
		t.Errorf("detail = %s", diags[0].Detail)
	}
	if cause = strings.Join(strings.Fields(cause), " "); strings.Contains(cause, "session-token") || !strings.Contains(cause, "no such route for [REDACTED]") {
		t.Errorf("the list's error = %s", cause)
	}
}

// otherPlatforms are a provider block for each, and the record in state of an
// object that lives there. First-party state has none.
var otherPlatforms = map[string]struct{ block, owner map[string]string }{
	"the Anthropic API": {block: map[string]string{"organization_id": "unchecked", "api_key": "k"}},
	"the AWS gateway": {
		block: map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace, "api_key": "k"},
		owner: map[string]string{"platform": "aws", "location": "us-east-1", "workspace_id": testWorkspace},
	},
	"the Google Cloud gateway": {
		block: map[string]string{"platform": "google_cloud", "google_cloud_project": "proj", "workspace_id": testWorkspace, "auth_token": "t"},
		owner: map[string]string{"platform": "google_cloud", "location": "proj/global", "workspace_id": testWorkspace},
	},
}

// The list is Amazon Bedrock's own, so no other platform is asked for it.
func TestA404OffBedrockIsBelievedAtOnce(t *testing.T) {
	for name, tc := range otherPlatforms {
		for _, operation := range []string{"read", "delete"} {
			t.Run(name+": "+operation, func(t *testing.T) {
				api := newBedrockAPI(t)
				// A gateway checks its workspace at the start of a run.
				api.answers(listed, listed)
				block := maps.Clone(tc.block)
				if tc.owner == nil {
					block["base_url"] = api.URL
				}
				object := track(t, agentType, block, tc.owner)
				api.answers(noRoute, noRoute)

				held, _, diags := object.run(operation)

				if got := protoErrors(diags); held || len(got) != 0 {
					t.Errorf("state holds the object: %t, errors = %q", held, got)
				}
				if got := api.asked(); len(got) != 1 || got[0] == listAgents {
					t.Errorf("requests = %q", got)
				}
			})
		}
	}
}

// On the Anthropic API a 404 counts as a refusal unless a header names the
// organization. A gateway may not send that header, so it is not held to this.
func TestAGateways404IsNotReadAsARefusal(t *testing.T) {
	for name, tc := range otherPlatforms {
		if tc.owner == nil {
			continue
		}
		t.Run(name, func(t *testing.T) {
			api := newBedrockAPI(t)
			api.answers(listed, listed)
			// No gateway serves this type today, and a destroy does not ask whether one does.
			object := track(t, "anthropic_service_account", tc.block, tc.owner)
			api.answers(noRoute, noRoute)

			held, _, diags := object.run("delete")

			if got := protoErrors(diags); held || len(got) != 0 {
				t.Errorf("state holds the object: %t, errors = %q", held, got)
			}
		})
	}
}
