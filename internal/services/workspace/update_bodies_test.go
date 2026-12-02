// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace"
)

const stored = `{
	"id": "wrkspc_01", "name": "old", "tags": {"team": "sdk", "owner": "a"},
	"display_color": "#DAA351", "archived_at": null, "compartment_id": "c",
	"created_at": "2026-11-06T00:00:00Z",
	"data_residency": {"workspace_geo": "us", "allowed_inference_geos": "unrestricted", "default_inference_geo": "global"}
}`

// edit returns stored with its first old replaced by new.
func edit(old, new string) string {
	if !strings.Contains(stored, old) {
		panic(old)
	}
	return strings.Replace(stored, old, new, 1)
}

func model(t *testing.T, body string) *workspace.WorkspaceModel {
	t.Helper()
	m := &workspace.WorkspaceModel{}
	if err := apijson.Unmarshal([]byte(body), m); err != nil {
		t.Fatal(err)
	}
	m.DeletionProtection = types.BoolValue(false)
	return m
}

// update applies one change through a server that answers failAt, counted from
// one, with a 400, and returns the bodies it received and the update's response.
func update(t *testing.T, p platform.Platform, state, plan *workspace.WorkspaceModel, failAt int) ([]string, *resource.UpdateResponse) {
	t.Helper()
	ctx := context.Background()
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		w.Header().Set("content-type", "application/json")
		if len(bodies) == failAt {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"refused"}}`))
			return
		}
		_, _ = w.Write([]byte(stored))
	}))
	t.Cleanup(server.Close)

	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("key"), option.WithMaxRetries(0))
	r := workspace.NewResource()
	r.(platform.Aware).UsePlatform(p)
	r.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: &client}, &resource.ConfigureResponse{})

	schema := workspace.ResourceSchema(ctx)
	null := tftypes.NewValue(schema.Type().TerraformType(ctx), nil)
	priorState := tfsdk.State{Schema: schema, Raw: null}
	if diags := priorState.Set(ctx, state); diags.HasError() {
		t.Fatal(diags)
	}
	plannedState := tfsdk.Plan{Schema: schema, Raw: null}
	if diags := plannedState.Set(ctx, plan); diags.HasError() {
		t.Fatal(diags)
	}
	// The framework starts a response from the prior state.
	resp := &resource.UpdateResponse{State: priorState}
	r.Update(ctx, resource.UpdateRequest{Plan: plannedState, State: priorState}, resp)
	return bodies, resp
}

func TestAWSUpdateKeepsTagsAlone(t *testing.T) {
	const newTags = `{"team": "sdk", "owner": "b"}`
	const oldTags = `{"team": "sdk", "owner": "a"}`
	for _, tc := range []struct {
		name string
		plan string
		want []string
	}{
		{
			name: "tags and name",
			plan: strings.Replace(edit(oldTags, newTags), `"name": "old"`, `"name": "new"`, 1),
			want: []string{`{"tags":{"owner":"b","team":"sdk"}}`, `{"name":"new"}`},
		},
		{
			name: "tags",
			plan: edit(oldTags, newTags),
			want: []string{`{"tags":{"owner":"b","team":"sdk"}}`},
		},
		{
			name: "a removed tag",
			plan: edit(oldTags, `{"team": "sdk"}`),
			want: []string{`{"tags":{"owner":null,"team":"sdk"}}`},
		},
		{
			name: "name",
			plan: edit(`"name": "old"`, `"name": "new"`),
			want: []string{`{"name":"new"}`},
		},
		{
			name: "two other fields",
			plan: strings.Replace(edit(`"name": "old"`, `"name": "new"`), "#DAA351", "#6C5BB9", 1),
			want: []string{`{"display_color":"#6C5BB9","name":"new"}`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bodies, resp := update(t, platform.AWS, model(t, stored), model(t, tc.plan), 0)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if strings.Join(bodies, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("bodies = %q, want %q", bodies, tc.want)
			}
		})
	}
}

// Removing every tag leaves a plan with no tags at all, which still has to reach
// the API as deletions.
func TestAWSUpdateRemovesEveryTag(t *testing.T) {
	plan := model(t, stored)
	plan.Tags = customfield.NullMap[types.String](context.Background())
	bodies, resp := update(t, platform.AWS, model(t, stored), plan, 0)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if want := `{"tags":{"owner":null,"team":null}}`; len(bodies) != 1 || bodies[0] != want {
		t.Errorf("bodies = %q, want %q", bodies, want)
	}
}

// Going from empty tags to no tags changes the plan but no field of the body, and
// the API refuses an empty body.
func TestAWSUpdateWithNothingToSendSendsNothing(t *testing.T) {
	ctx := context.Background()
	state := model(t, stored)
	state.Tags = customfield.NewMapMust(ctx, map[string]types.String{})
	plan := model(t, stored)
	plan.Tags = customfield.NullMap[types.String](ctx)
	bodies, resp := update(t, platform.AWS, state, plan, 0)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if len(bodies) != 0 {
		t.Errorf("bodies = %q", bodies)
	}
	var got workspace.WorkspaceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if !got.Tags.IsNull() {
		t.Errorf("state tags = %v", got.Tags)
	}
}

// State keeps the prior values, so the next refresh finds what an earlier request
// changed and the next plan holds only the rest.
func TestAWSUpdateStopsAtAFailedRequestAndKeepsPriorState(t *testing.T) {
	plan := strings.Replace(edit(`"owner": "a"`, `"owner": "b"`), `"name": "old"`, `"name": "new"`, 1)
	for _, failAt := range []int{1, 2} {
		bodies, resp := update(t, platform.AWS, model(t, stored), model(t, plan), failAt)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("the failure of request %d was not reported", failAt)
		}
		if len(bodies) != failAt {
			t.Errorf("failing request %d: bodies = %q", failAt, bodies)
		}
		var got workspace.WorkspaceModel
		if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatal(diags)
		}
		if got.Name.ValueString() != "old" {
			t.Errorf("state name = %q", got.Name.ValueString())
		}
	}
}

func TestFirstPartyUpdateStaysOneRequest(t *testing.T) {
	plan := strings.Replace(edit(`"owner": "a"`, `"owner": "b"`), `"name": "old"`, `"name": "new"`, 1)
	bodies, resp := update(t, platform.FirstParty, model(t, stored), model(t, plan), 0)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if len(bodies) != 1 {
		t.Fatalf("bodies = %q", bodies)
	}
	for _, field := range []string{`"name":"new"`, `"owner":"b"`, `"display_color":"#DAA351"`} {
		if !strings.Contains(bodies[0], field) {
			t.Errorf("%s missing from %s", field, bodies[0])
		}
	}
}
