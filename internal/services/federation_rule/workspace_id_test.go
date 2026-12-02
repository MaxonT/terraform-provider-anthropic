// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package federation_rule

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

func TestRefreshedWorkspaceID(t *testing.T) {
	null := types.StringNull()
	for _, tc := range []struct {
		name    string
		current types.String
		enabled []string
		want    types.String
	}{
		{"not configured", null, []string{"a"}, null},
		{"not configured, several enabled", null, []string{"a", "b"}, null},
		{"not configured, none listed", null, nil, null},
		{"the only one enabled", types.StringValue("a"), []string{"a"}, types.StringValue("a")},
		{"first of several", types.StringValue("a"), []string{"a", "b"}, types.StringValue("a")},
		{"last of several", types.StringValue("a"), []string{"b", "c", "a"}, types.StringValue("a")},
		{"none listed", types.StringValue("a"), nil, types.StringValue("a")},
		{"taken off, one left", types.StringValue("a"), []string{"b"}, null},
		{"taken off, several left", types.StringValue("a"), []string{"b", "c"}, null},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := refreshedWorkspaceID(tc.current, tc.enabled); !got.Equal(tc.want) {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

const rulePath = "/v1/organizations/federation_rules/fdrl_1"

// fakeRule stands in for one rule and the workspaces it is enabled for.
type fakeRule struct {
	enabled []string
	// writes are the requests that change the rule. An update is followed by the
	// workspace_id of its body, as JSON, when it has one.
	writes []string
	// updates are the bodies of the updates.
	updates []string
	// refuse is the write to answer with a 400.
	refuse string
	// refuseUpdates answers every update with a 400.
	refuseUpdates bool
}

func (f *fakeRule) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	workspaceID := gjson.GetBytes(body, "workspace_id")
	w.Header().Set("content-type", "application/json")

	var write string
	switch below := strings.TrimPrefix(r.URL.Path, rulePath); {
	case r.Method == http.MethodGet && below == "":
		_, _ = w.Write(f.body())
		return
	case r.Method == http.MethodPost && below == "":
		write = strings.TrimSpace("update " + workspaceID.Raw)
		f.updates = append(f.updates, string(body))
	case r.Method == http.MethodPost && below == "/workspaces":
		write = "enable " + workspaceID.String()
	case r.Method == http.MethodDelete && strings.HasPrefix(below, "/workspaces/"):
		write = "disable " + strings.TrimPrefix(below, "/workspaces/")
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	f.writes = append(f.writes, write)

	verb, id, _ := strings.Cut(write, " ")
	swaps := verb == "update" && workspaceID.Type == gjson.String
	if write == f.refuse || verb == "update" && f.refuseUpdates || swaps && len(f.enabled) > 1 {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"refused"}}`))
		return
	}
	switch {
	case swaps:
		f.enabled = []string{workspaceID.String()}
	case verb == "enable" && !slices.Contains(f.enabled, id):
		f.enabled = append(f.enabled, id)
	case verb == "disable":
		f.enabled = slices.DeleteFunc(f.enabled, func(e string) bool { return e == id })
	}
	// The provider reads the answer to an update only.
	_, _ = w.Write(f.body())
}

// body is the rule as the API returns it. Its own workspace_id follows the
// first workspace in the list, whichever one the configuration names.
func (f *fakeRule) body() []byte {
	rule := map[string]any{
		"type": "federation_rule", "id": "fdrl_1", "name": "deploys", "issuer_id": "fdis_1", "issuer_name": "issuer",
		"match":       map[string]any{"subject_prefix": "repo:acme/deploys"},
		"target":      map[string]any{"type": "service_account", "service_account_id": "svac_1"},
		"oauth_scope": "workspace:developer", "token_lifetime_seconds": 3600,
		"applies_to_all_workspaces": false, "workspace_id": nil, "workspace_ids": append([]string{}, f.enabled...),
		"created_at": "2026-11-06T00:00:00Z", "updated_at": "2026-11-06T00:00:00Z",
	}
	if len(f.enabled) > 0 {
		rule["workspace_id"] = f.enabled[0]
	}
	raw, _ := json.Marshal(rule)
	return raw
}

func (f *fakeRule) resource(t *testing.T) *FederationRuleResource {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("key"), option.WithMaxRetries(0))
	return &FederationRuleResource{client: &client}
}

// model is what state holds for the rule as it is now, under a configuration
// that sets workspace_id, or leaves it out when that is empty.
func (f *fakeRule) model(t *testing.T, workspaceID string) *FederationRuleModel {
	t.Helper()
	m := &FederationRuleModel{}
	if err := apijson.Unmarshal(f.body(), m); err != nil {
		t.Fatal(err)
	}
	m.DeletionProtection = types.BoolValue(false)
	if workspaceID != "" {
		m.WorkspaceID = types.StringValue(workspaceID)
	}
	return m
}

func stateOf(t *testing.T, m *FederationRuleModel) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, m); diags.HasError() {
		t.Fatal(diags)
	}
	return state
}

// check compares what state holds for the rule's workspaces. An empty
// workspaceID stands for null.
func check(t *testing.T, state tfsdk.State, workspaceID string, enabled []string) {
	t.Helper()
	var got FederationRuleModel
	if diags := state.Get(context.Background(), &got); diags.HasError() {
		t.Fatal(diags)
	}
	if got.WorkspaceID.ValueString() != workspaceID {
		t.Errorf("state workspace_id = %s, want %q", got.WorkspaceID, workspaceID)
	}
	if ids := customfield.Strings(got.WorkspaceIDs); !slices.Equal(ids, enabled) {
		t.Errorf("state workspace_ids = %q, want %q", ids, enabled)
	}
}

func TestReadComparesWorkspaceIDWithTheEnabledWorkspaces(t *testing.T) {
	for _, tc := range []struct {
		name    string
		state   string
		enabled []string
		want    string
	}{
		{"still enabled, listed second", "a", []string{"b", "a"}, "a"},
		{"taken off, one left", "a", []string{"b"}, ""},
		{"taken off, several left", "a", []string{"b", "c"}, ""},
		{"not configured", "", []string{"a"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeRule{enabled: []string{"a"}}
			prior := stateOf(t, api.model(t, tc.state))
			api.enabled = tc.enabled

			resp := &resource.ReadResponse{State: prior}
			api.resource(t).Read(context.Background(), resource.ReadRequest{State: prior}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			check(t, resp.State, tc.want, tc.enabled)
		})
	}
}

func TestUpdateChangesOnlyTheConfiguredWorkspace(t *testing.T) {
	for _, tc := range []struct {
		name           string
		enabled        []string
		state, planned string
		writes         []string
		want           []string
	}{
		{"unchanged", []string{"a"}, "a", "a", []string{`update "a"`}, []string{"a"}},
		{"unchanged, one of several", []string{"a", "b"}, "a", "a", []string{"update"}, []string{"a", "b"}},
		{"none listed", nil, "a", "a", []string{`update "a"`}, []string{"a"}},
		{"changed", []string{"a"}, "a", "c", []string{`update "c"`}, []string{"c"}},
		{"changed, one of several", []string{"a", "b"}, "a", "c", []string{"enable c", "disable a", "update"}, []string{"b", "c"}},
		{"changed to another of several", []string{"a", "b"}, "a", "b", []string{"enable b", "disable a", "update"}, []string{"b"}},
		{"put back beside one", []string{"b"}, "", "a", []string{"enable a", "update"}, []string{"b", "a"}},
		{"put back beside one, not refreshed", []string{"b"}, "a", "a", []string{"enable a", "update"}, []string{"b", "a"}},
		{"put back beside several", []string{"b", "c"}, "", "a", []string{"enable a", "update"}, []string{"b", "c", "a"}},
		{"named after an import", []string{"a"}, "", "a", []string{`update "a"`}, []string{"a"}},
		{"named after an import of several", []string{"a", "b"}, "", "b", []string{"enable b", "update"}, []string{"a", "b"}},
		{"first named, enabled for another", []string{"a"}, "", "c", []string{"enable c", "update"}, []string{"a", "c"}},
		{"no longer configured", []string{"a"}, "a", "", []string{"update null"}, []string{"a"}},
		{"no longer configured, one of several", []string{"a", "b"}, "a", "", []string{"update null"}, []string{"a", "b"}},
		{"never configured", []string{"a", "b"}, "", "", []string{"update"}, []string{"a", "b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			api := &fakeRule{enabled: tc.enabled}
			prior := stateOf(t, api.model(t, tc.state))
			planned := api.model(t, tc.planned)
			planned.Name = types.StringValue("renamed")
			planned.WorkspaceIDs = customfield.UnknownList[types.String](ctx)

			resp := &resource.UpdateResponse{State: prior}
			api.resource(t).Update(ctx, resource.UpdateRequest{Plan: tfsdk.Plan(stateOf(t, planned)), State: prior}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if !slices.Equal(api.writes, tc.writes) {
				t.Errorf("writes = %q, want %q", api.writes, tc.writes)
			}
			check(t, resp.State, tc.planned, tc.want)
		})
	}
}

// A saved plan is applied with the list as it was when the plan was made.
func TestUpdateEnablesAPlannedWorkspaceDisabledSinceThePlan(t *testing.T) {
	ctx := context.Background()
	api := &fakeRule{enabled: []string{"a", "b"}}
	prior := stateOf(t, api.model(t, "a"))
	planned := api.model(t, "b")
	planned.WorkspaceIDs = customfield.UnknownList[types.String](ctx)
	api.enabled = []string{"a"}

	resp := &resource.UpdateResponse{State: prior}
	api.resource(t).Update(ctx, resource.UpdateRequest{Plan: tfsdk.Plan(stateOf(t, planned)), State: prior}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if want := []string{"enable b", "disable a", "update"}; !slices.Equal(api.writes, want) {
		t.Errorf("writes = %q, want %q", api.writes, want)
	}
	check(t, resp.State, "b", []string{"b"})
}

// State keeps the prior values, apart from a move that finished, so the next
// refresh finds what the earlier requests changed and the next plan holds only
// the rest.
func TestUpdateStopsAtARefusedRequestAndKeepsPriorState(t *testing.T) {
	for _, tc := range []struct {
		refuse string
		writes []string
		state  string
		listed []string
	}{
		{"enable c", []string{"enable c"}, "a", []string{"a", "b"}},
		{"disable a", []string{"enable c", "disable a"}, "a", []string{"a", "b"}},
		{"update", []string{"enable c", "disable a", "update"}, "c", []string{"b", "c"}},
	} {
		t.Run(tc.refuse, func(t *testing.T) {
			ctx := context.Background()
			api := &fakeRule{enabled: []string{"a", "b"}, refuse: tc.refuse}
			prior := stateOf(t, api.model(t, "a"))
			planned := api.model(t, "c")
			planned.WorkspaceIDs = customfield.UnknownList[types.String](ctx)

			resp := &resource.UpdateResponse{State: prior}
			api.resource(t).Update(ctx, resource.UpdateRequest{Plan: tfsdk.Plan(stateOf(t, planned)), State: prior}, resp)
			if !resp.Diagnostics.HasError() {
				t.Error("the refusal was not reported")
			}
			if !slices.Equal(api.writes, tc.writes) {
				t.Errorf("writes = %q, want %q", api.writes, tc.writes)
			}
			if warned := resp.Diagnostics.WarningsCount() == 1; warned != (tc.refuse == "disable a") {
				t.Errorf("warnings = %v", resp.Diagnostics.Warnings())
			}
			check(t, resp.State, tc.state, tc.listed)
		})
	}
}

// The configuration moves the rule to c, the API refuses the update, and the
// configuration goes back to a. The rule ends in the workspaces it started in.
func TestGoingBackAfterARefusedUpdateDisablesTheNewWorkspace(t *testing.T) {
	for _, tc := range []struct {
		name    string
		enabled []string
		state   string
		want    []string
	}{
		{"one of several", []string{"a", "b"}, "a", []string{"b", "a"}},
		{"after an import", []string{"a"}, "", []string{"a"}},
		{"the only one", []string{"a"}, "a", []string{"a"}},
		{"already enabled before the move", []string{"a", "c"}, "a", []string{"c", "a"}},
		{"already enabled, after an import", []string{"a", "c"}, "", []string{"a", "c"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			api := &fakeRule{enabled: tc.enabled}
			r := api.resource(t)
			apply := func(prior tfsdk.State, workspaceID string) *resource.UpdateResponse {
				planned := api.model(t, workspaceID)
				planned.Name = types.StringValue("renamed")
				planned.WorkspaceIDs = customfield.UnknownList[types.String](ctx)
				resp := &resource.UpdateResponse{State: prior}
				r.Update(ctx, resource.UpdateRequest{Plan: tfsdk.Plan(stateOf(t, planned)), State: prior}, resp)
				return resp
			}

			api.refuseUpdates = true
			failed := apply(stateOf(t, api.model(t, tc.state)), "c")
			if !failed.Diagnostics.HasError() {
				t.Fatal("the refusal was not reported")
			}
			api.refuseUpdates = false

			refreshed := &resource.ReadResponse{State: failed.State}
			r.Read(ctx, resource.ReadRequest{State: failed.State}, refreshed)
			resp := apply(refreshed.State, "a")
			if refreshed.Diagnostics.HasError() || resp.Diagnostics.HasError() {
				t.Fatal(refreshed.Diagnostics, resp.Diagnostics)
			}
			check(t, resp.State, "a", tc.want)
		})
	}
}
