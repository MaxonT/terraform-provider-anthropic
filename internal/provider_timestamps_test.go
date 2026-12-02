// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// timesAPI holds agents and memory stores, on the Claude API's paths and on
// Amazon Bedrock's. It keeps instants, and writes them with as many digits of a
// second's fraction as the kind of answer has in digits.
type timesAPI struct {
	*httptest.Server
	mu     sync.Mutex
	rows   map[string][]*timesRow
	digits map[string]int
	// clock is the instant of the next write.
	clock time.Time
}

type timesRow struct {
	fields           map[string]any
	created, updated time.Time
}

const (
	answerToCreate = "create"
	answerToUpdate = "update"
	answerToGet    = "get"
	answerToList   = "list"
)

// everyAnswer gives each kind of answer the same number of digits.
func everyAnswer(digits int) map[string]int {
	return map[string]int{answerToCreate: digits, answerToUpdate: digits, answerToGet: digits, answerToList: digits}
}

func newTimesAPI(t *testing.T, digits map[string]int) *timesAPI {
	t.Helper()
	isolateEnv(t)
	awsCredentials(t)
	api := &timesAPI{rows: map[string][]*timesRow{}, digits: digits, clock: time.Date(2026, time.August, 25, 18, 18, 14, 805101000, time.UTC)}
	api.Server = httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(api.Close)
	routeGatewayTo(t, api.URL)
	return api
}

// has adds an object created at the given instant.
func (api *timesAPI) has(collection, id string, created time.Time) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.rows[collection] = append(api.rows[collection], &timesRow{fields: timesFields(collection, id, nil), created: created, updated: created})
}

func timesFields(collection, id string, sent map[string]any) map[string]any {
	fields := map[string]any{"id": id, "name": id, "description": "", "metadata": map[string]any{}}
	switch collection {
	case "agents":
		fields["type"], fields["version"], fields["model"] = "agent", 1, map[string]any{"id": "m"}
	case "memory_stores":
		fields["type"] = "memory_store"
	}
	for k, v := range sent {
		fields[k] = v
	}
	return fields
}

// wire is a row as one kind of answer writes it.
func (api *timesAPI) wire(row *timesRow, answer string) map[string]any {
	layout := "2006-01-02T15:04:05"
	if n := api.digits[answer]; n > 0 {
		layout += "." + strings.Repeat("0", n)
	}
	out := map[string]any{"created_at": row.created.Format(layout + "Z"), "updated_at": row.updated.Format(layout + "Z"), "archived_at": nil}
	for k, v := range row.fields {
		out[k] = v
	}
	return out
}

func (api *timesAPI) serve(w http.ResponseWriter, r *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	w.Header().Set("content-type", "application/json")
	w.Header().Set("anthropic-organization-id", testOrg)
	w.Header().Set("anthropic-workspace-id", workspaceA)
	answer := func(status int, body any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
	collection, id, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/anthropic"), "/v1/"), "/")
	var sent map[string]any
	_ = json.NewDecoder(r.Body).Decode(&sent)

	switch {
	case collection == "models":
		answer(http.StatusOK, map[string]any{"data": []any{}, "has_more": false})
	case id == "" && r.Method == http.MethodGet:
		// Both bounds admit the instant they name.
		data := []any{}
		from, errFrom := time.Parse(time.RFC3339, r.URL.Query().Get("created_at[gte]"))
		to, errTo := time.Parse(time.RFC3339, r.URL.Query().Get("created_at[lte]"))
		for _, row := range api.rows[collection] {
			if (errFrom != nil || !row.created.Before(from)) && (errTo != nil || !row.created.After(to)) {
				data = append(data, api.wire(row, answerToList))
			}
		}
		answer(http.StatusOK, map[string]any{"data": data, "next_page": nil})
	case id == "" && r.Method == http.MethodPost:
		row := &timesRow{fields: timesFields(collection, fmt.Sprintf("new_%d", len(api.rows[collection])+1), sent), created: api.clock, updated: api.clock}
		api.rows[collection] = append(api.rows[collection], row)
		answer(http.StatusOK, api.wire(row, answerToCreate))
	default:
		at := slices.IndexFunc(api.rows[collection], func(row *timesRow) bool { return row.fields["id"] == id })
		if at < 0 {
			answer(http.StatusNotFound, map[string]any{"type": "error", "error": map[string]any{"type": "not_found_error", "message": "not found"}})
			return
		}
		row := api.rows[collection][at]
		if r.Method == http.MethodGet {
			answer(http.StatusOK, api.wire(row, answerToGet))
			return
		}
		for k, v := range sent {
			row.fields[k] = v
		}
		row.updated = api.clock
		answer(http.StatusOK, api.wire(row, answerToUpdate))
	}
}

// onPlatform is the real provider, configured for the Claude API or for Amazon Bedrock.
func (api *timesAPI) onPlatform(t *testing.T, bedrock bool) tfprotov6.ProviderServer {
	t.Helper()
	if !bedrock {
		return (&workspaceAPI{Server: api.Server}).block(t, "key-a", "")
	}
	ctx := context.Background()
	srv := providerserver.NewProtocol6(internal.NewProviderWithGatewayTransport("test", stubRoutes))()
	vals := map[string]tftypes.Value{}
	for name, v := range bedrockBlock(nil) {
		vals[name] = tftypes.NewValue(tftypes.String, v)
	}
	configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, vals)})
	if err != nil || len(protoErrors(configured.Diagnostics)) != 0 {
		t.Fatalf("configure: %v %v", err, protoErrors(configured.Diagnostics))
	}
	return srv
}

// readTimes reads a data source and returns its attributes.
func readTimes(t *testing.T, srv tfprotov6.ProviderServer, typeName string, config map[string]string) map[string]tftypes.Value {
	t.Helper()
	ctx := context.Background()
	schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	typ := schemas.DataSourceSchemas[typeName].ValueType()
	vals := map[string]tftypes.Value{}
	for name, v := range config {
		vals[name] = tftypes.NewValue(tftypes.String, v)
	}
	resp, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: typeName, Config: with(t, typ, nil, vals)})
	if err != nil || len(protoErrors(resp.Diagnostics)) != 0 {
		t.Fatalf("read %s: %v %v", typeName, err, protoErrors(resp.Diagnostics))
	}
	return attributes(t, typ, resp.State)
}

func attributes(t *testing.T, typ tftypes.Type, state *tfprotov6.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	val, err := state.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	attrs := map[string]tftypes.Value{}
	if err := val.As(&attrs); err != nil {
		t.Fatal(err)
	}
	return attrs
}

func text(t *testing.T, v tftypes.Value) string {
	t.Helper()
	var s *string
	if err := v.As(&s); err != nil {
		t.Fatal(err)
	}
	if s == nil {
		return "null"
	}
	return *s
}

// created_at_gte and created_at_lte admit the instant they name, so the window
// from an object's created_at to that same created_at holds the object. Its
// neighbors, a microsecond to either side, stay outside.
func TestAnObjectsOwnCreatedAtFindsIt(t *testing.T) {
	for _, tc := range []struct {
		one, many, idArgument, collection string
		bedrock                           bool
	}{
		{"anthropic_beta_agent", "anthropic_beta_agents", "agent_id", "agents", false},
		{"anthropic_beta_memory_store", "anthropic_beta_memory_stores", "memory_store_id", "memory_stores", false},
		{"anthropic_beta_bedrock_agent", "anthropic_beta_bedrock_agents", "agent_id", "agents", true},
		{"anthropic_beta_bedrock_memory_store", "anthropic_beta_bedrock_memory_stores", "memory_store_id", "memory_stores", true},
	} {
		t.Run(tc.many, func(t *testing.T) {
			api := newTimesAPI(t, everyAnswer(6))
			created := time.Date(2026, time.August, 25, 18, 18, 14, 805101000, time.UTC)
			api.has(tc.collection, "older", created.Add(-time.Microsecond))
			api.has(tc.collection, "mine", created)
			api.has(tc.collection, "newer", created.Add(time.Microsecond))
			srv := api.onPlatform(t, tc.bedrock)

			createdAt := text(t, readTimes(t, srv, tc.one, map[string]string{tc.idArgument: "mine"})["created_at"])
			if want := "2026-08-25T18:18:14.805101Z"; createdAt != want {
				t.Errorf("created_at = %s, and the API said %s", createdAt, want)
			}

			for name, window := range map[string]struct {
				filters map[string]string
				want    []string
			}{
				"from it to it": {map[string]string{"created_at_gte": createdAt, "created_at_lte": createdAt}, []string{"mine"}},
				"up to it":      {map[string]string{"created_at_lte": createdAt}, []string{"older", "mine"}},
				"from it on":    {map[string]string{"created_at_gte": createdAt}, []string{"mine", "newer"}},
			} {
				var items []tftypes.Value
				if err := readTimes(t, srv, tc.many, window.filters)["items"].As(&items); err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, item := range items {
					row := map[string]tftypes.Value{}
					if err := item.As(&row); err != nil {
						t.Fatal(err)
					}
					got = append(got, text(t, row["id"]))
					if id, at := text(t, row["id"]), text(t, row["created_at"]); id == "mine" && at != createdAt {
						t.Errorf("%s: the list says created_at = %s, and the object's own data source %s", name, at, createdAt)
					}
				}
				if !slices.Equal(got, window.want) {
					t.Errorf("%s: found %v, want %v", name, got, window.want)
				}
			}
		})
	}
}

// managed stands in for Terraform and its state of one resource.
type managed struct {
	t        *testing.T
	srv      tfprotov6.ProviderServer
	typeName string
	typ      tftypes.Type
	computed map[string]bool
	state    *tfprotov6.DynamicValue
	private  []byte
}

func manage(t *testing.T, srv tfprotov6.ProviderServer, typeName string) *managed {
	t.Helper()
	schemas, err := srv.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	schema := schemas.ResourceSchemas[typeName]
	m := &managed{t: t, srv: srv, typeName: typeName, typ: schema.ValueType(), computed: map[string]bool{}}
	for _, attribute := range schema.Block.Attributes {
		m.computed[attribute.Name] = attribute.Computed
	}
	m.state = null(t, m.typ)
	return m
}

func (m *managed) value(dv *tfprotov6.DynamicValue) tftypes.Value {
	m.t.Helper()
	val, err := dv.Unmarshal(m.typ)
	if err != nil {
		m.t.Fatal(err)
	}
	return val
}

func (m *managed) at(name string) string {
	m.t.Helper()
	return text(m.t, attributes(m.t, m.typ, m.state)[name])
}

// failOn ends the test if a request failed. It takes the answer's diagnostics
// as a function because a request that returns an error has no answer.
func (m *managed) failOn(step string, err error, diags func() []*tfprotov6.Diagnostic) {
	m.t.Helper()
	if err != nil {
		m.t.Fatalf("%s: %v", step, err)
	}
	if errs := protoErrors(diags()); len(errs) != 0 {
		m.t.Fatalf("%s: %v", step, errs)
	}
}

// refresh reports whether it changed state, which `terraform plan` shows as a
// change made outside Terraform.
func (m *managed) refresh() (changed bool) {
	m.t.Helper()
	resp, err := m.srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: m.typeName, CurrentState: m.state, Private: m.private})
	m.failOn("refresh", err, func() []*tfprotov6.Diagnostic { return resp.Diagnostics })
	changed = !m.value(resp.NewState).Equal(m.value(m.state))
	m.state, m.private = resp.NewState, resp.Private
	return changed
}

// apply does what `terraform apply` does with a configuration: it refreshes,
// plans and applies the plan. It returns the planned action. Like Terraform, it
// fails if the apply returns another value than the plan promised.
func (m *managed) apply(name string) string {
	m.t.Helper()
	ctx := context.Background()
	action := "create"
	proposed := map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, name)}
	config := with(m.t, m.typ, nil, proposed)
	if !m.value(m.state).IsNull() {
		action = "update"
		m.refresh()
		// A computed attribute that the configuration leaves out keeps its value.
		for attribute, prior := range attributes(m.t, m.typ, m.state) {
			if _, configured := proposed[attribute]; !configured && m.computed[attribute] {
				proposed[attribute] = prior
			}
		}
	} else {
		for attribute, typ := range m.typ.(tftypes.Object).AttributeTypes {
			if _, configured := proposed[attribute]; !configured && m.computed[attribute] {
				proposed[attribute] = tftypes.NewValue(typ, tftypes.UnknownValue)
			}
		}
	}

	plan, err := m.srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName: m.typeName, PriorState: m.state, ProposedNewState: with(m.t, m.typ, nil, proposed), Config: config, PriorPrivate: m.private,
	})
	m.failOn("plan", err, func() []*tfprotov6.Diagnostic { return plan.Diagnostics })
	if len(plan.RequiresReplace) != 0 {
		m.t.Fatalf("the plan replaces the resource because of %v", plan.RequiresReplace)
	}
	planned := m.value(plan.PlannedState)
	if planned.Equal(m.value(m.state)) {
		return "no-op"
	}

	applied, err := m.srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName: m.typeName, PriorState: m.state, PlannedState: plan.PlannedState, Config: config, PlannedPrivate: plan.PlannedPrivate,
	})
	m.failOn("apply", err, func() []*tfprotov6.Diagnostic { return applied.Diagnostics })
	diffs, err := planned.Diff(m.value(applied.NewState))
	if err != nil {
		m.t.Fatal(err)
	}
	for _, diff := range diffs {
		if diff.Value1 != nil && diff.Value1.IsFullyKnown() {
			m.t.Errorf("inconsistent result after apply: %s was planned as %s and is %s", diff.Path, diff.Value1, diff.Value2)
		}
	}
	m.state, m.private = applied.NewState, applied.Private
	return action
}

// The answers to a create, an update and a read may write one instant with more
// or fewer digits. None of that is a change: applies succeed, later plans are
// empty, and created_at stays as it was first recorded.
func TestAnswersThatDifferInDigitsAreNotAChange(t *testing.T) {
	spelled := map[int]string{0: "2026-08-25T18:18:14Z", 3: "2026-08-25T18:18:14.805Z", 6: "2026-08-25T18:18:14.805101Z"}
	later := map[int]string{0: "2026-08-25T18:20:00Z", 3: "2026-08-25T18:20:00.250Z", 6: "2026-08-25T18:20:00.250750Z"}

	for typeName, bedrock := range map[string]bool{"anthropic_beta_memory_store": false, "anthropic_beta_bedrock_memory_store": true} {
		for _, digits := range [][3]int{{6, 6, 6}, {6, 3, 0}, {0, 3, 6}, {3, 0, 6}, {0, 6, 3}} {
			t.Run(fmt.Sprintf("%s: create %d, update %d, read %d", typeName, digits[0], digits[1], digits[2]), func(t *testing.T) {
				api := newTimesAPI(t, map[string]int{answerToCreate: digits[0], answerToUpdate: digits[1], answerToGet: digits[2]})
				m := manage(t, api.onPlatform(t, bedrock), typeName)
				step := func(name, action, createdAt, updatedAt string) {
					t.Helper()
					if got := m.apply(name); got != action {
						t.Errorf("name = %q plans %q, want %q", name, got, action)
					}
					if got := m.at("created_at"); got != createdAt {
						t.Errorf("name = %q: created_at = %s, want %s", name, got, createdAt)
					}
					if got := m.at("updated_at"); got != updatedAt {
						t.Errorf("name = %q: updated_at = %s, want %s", name, got, updatedAt)
					}
				}

				step("one", "create", spelled[digits[0]], spelled[digits[0]])
				if m.refresh() {
					t.Errorf("a refresh after the create changes state: created_at = %s", m.at("created_at"))
				}
				step("one", "no-op", spelled[digits[0]], spelled[digits[0]])

				api.mu.Lock()
				api.clock = time.Date(2026, time.August, 25, 18, 20, 0, 250750000, time.UTC)
				api.mu.Unlock()
				step("two", "update", spelled[digits[0]], later[digits[1]])
				if m.refresh() {
					t.Errorf("a refresh after the update changes state: updated_at = %s", m.at("updated_at"))
				}
				step("two", "no-op", spelled[digits[0]], later[digits[1]])
			})
		}
	}
}

// An import records what a read answers, which is what a create followed by a
// refresh records, and the plan after it is empty.
func TestAnImportRecordsTheSameTimesAsACreate(t *testing.T) {
	for typeName, bedrock := range map[string]bool{"anthropic_beta_memory_store": false, "anthropic_beta_bedrock_memory_store": true} {
		t.Run(typeName, func(t *testing.T) {
			api := newTimesAPI(t, everyAnswer(6))
			srv := api.onPlatform(t, bedrock)
			created := manage(t, srv, typeName)
			created.apply("one")
			created.refresh()

			resp, err := srv.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: typeName, ID: created.at("id")})
			created.failOn("import", err, func() []*tfprotov6.Diagnostic { return resp.Diagnostics })
			imported := manage(t, srv, typeName)
			imported.state, imported.private = resp.ImportedResources[0].State, resp.ImportedResources[0].Private

			if diffs, _ := imported.value(imported.state).Diff(created.value(created.state)); len(diffs) != 0 {
				t.Errorf("the imported state differs from the created one: %v", diffs)
			}
			if got, want := imported.at("created_at"), "2026-08-25T18:18:14.805101Z"; got != want {
				t.Errorf("created_at = %s, want %s", got, want)
			}
			if got := imported.apply("one"); got != "no-op" {
				t.Errorf("the plan after the import is %q, want it empty", got)
			}
		})
	}
}

// State may hold a time without its fraction. A refresh leaves it as it is, so
// nothing that refers to it changes.
func TestATimeRecordedToTheSecondStaysAsRecorded(t *testing.T) {
	for typeName, bedrock := range map[string]bool{"anthropic_beta_memory_store": false, "anthropic_beta_bedrock_memory_store": true} {
		t.Run(typeName, func(t *testing.T) {
			api := newTimesAPI(t, everyAnswer(6))
			m := manage(t, api.onPlatform(t, bedrock), typeName)
			m.apply("one")
			const toTheSecond = "2026-08-25T18:18:14Z"
			m.state = with(t, m.typ, m.state, map[string]tftypes.Value{
				"created_at": tftypes.NewValue(tftypes.String, toTheSecond),
				"updated_at": tftypes.NewValue(tftypes.String, toTheSecond),
			})

			if m.refresh() {
				t.Errorf("the refresh changes state: created_at = %s, updated_at = %s", m.at("created_at"), m.at("updated_at"))
			}
			if got := m.apply("one"); got != "no-op" {
				t.Errorf("the plan is %q, want it empty", got)
			}
		})
	}
}
