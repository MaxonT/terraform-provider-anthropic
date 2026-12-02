// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"context"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
)

const (
	oldURL     = "https://old.example.com/otlp"
	secretName = "x-secret-header-name"
)

func objectType() tftypes.Object {
	ctx := context.Background()
	return ResourceSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
}

func stringValue(v any) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }

func versionValue(v any) tftypes.Value { return tftypes.NewValue(tftypes.Number, v) }

func namesValue(names ...string) tftypes.Value {
	items := make([]tftypes.Value, len(names))
	for i, n := range names {
		items[i] = stringValue(n)
	}
	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, items)
}

func workspacesValue(include ...string) tftypes.Value {
	if len(include) == 0 {
		return armValue("all", nil)
	}
	return armValue("include", include)
}

// armValue is a workspaces value with one arm set. Nil ids are a null
// workspace_ids, and `all` takes none.
func armValue(arm string, ids []string) tftypes.Value {
	armT := objectType().AttributeTypes["workspaces"].(tftypes.Object).AttributeTypes[arm].(tftypes.Object)
	members := map[string]tftypes.Value{}
	if listT, ok := armT.AttributeTypes["workspace_ids"]; ok {
		var list any
		if ids != nil {
			items := make([]tftypes.Value, len(ids))
			for i, id := range ids {
				items[i] = stringValue(id)
			}
			list = items
		}
		members["workspace_ids"] = tftypes.NewValue(listT, list)
	}
	return partial("workspaces", map[string]tftypes.Value{arm: tftypes.NewValue(armT, members)})
}

// destination is a resource value with one registered header and version 1,
// with the attributes in overrides replaced.
func destination(overrides map[string]tftypes.Value) tftypes.Value {
	objT := objectType()
	full := map[string]tftypes.Value{}
	for name, at := range objT.AttributeTypes {
		full[name] = tftypes.NewValue(at, nil)
	}
	full["id"] = stringValue("tdst_1")
	full["endpoint_url"] = stringValue(oldURL)
	full["workspaces"] = workspacesValue()
	full["header_names"] = namesValue(secretName)
	full["headers_wo_version"] = versionValue(1)
	for name, v := range overrides {
		full[name] = v
	}
	return tftypes.NewValue(objT, full)
}

// partial is a value of the top-level object attribute name with the members
// in set, and every other member null.
func partial(name string, set map[string]tftypes.Value) tftypes.Value {
	objT := objectType().AttributeTypes[name].(tftypes.Object)
	full := map[string]tftypes.Value{}
	for member, at := range objT.AttributeTypes {
		full[member] = tftypes.NewValue(at, nil)
	}
	maps.Copy(full, set)
	return tftypes.NewValue(objT, full)
}

func enabledValue() tftypes.Value {
	armT := objectType().AttributeTypes["state"].(tftypes.Object).AttributeTypes["enabled"]
	return partial("state", map[string]tftypes.Value{"enabled": tftypes.NewValue(armT, map[string]tftypes.Value{})})
}

func disabledValue(reason string) tftypes.Value {
	armT := objectType().AttributeTypes["state"].(tftypes.Object).AttributeTypes["disabled"]
	return partial("state", map[string]tftypes.Value{
		"disabled": tftypes.NewValue(armT, map[string]tftypes.Value{"reason": stringValue(reason)}),
	})
}

func healthValue(lastSuccessAt string) tftypes.Value {
	return partial("delivery_health", map[string]tftypes.Value{"last_success_at": stringValue(lastSuccessAt)})
}

func unknownOf(name string) tftypes.Value {
	return tftypes.NewValue(objectType().AttributeTypes[name], tftypes.UnknownValue)
}

func attributes(t *testing.T, v tftypes.Value) map[string]tftypes.Value {
	t.Helper()
	var attrs map[string]tftypes.Value
	if err := v.As(&attrs); err != nil {
		t.Fatal(err)
	}
	return attrs
}

func modifyPlan(state, plan tftypes.Value) resource.ModifyPlanResponse {
	ctx := context.Background()
	schema := ResourceSchema(ctx)
	resp := resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: plan, Schema: schema}}
	(&BetaTelemetryDestinationResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Raw: plan, Schema: schema},
		Plan:   tfsdk.Plan{Raw: plan, Schema: schema},
		State:  tfsdk.State{Raw: state, Schema: schema},
	}, &resp)
	return resp
}

// call is one request that a server received.
type call struct {
	method, uri, betas, body string
}

// serve returns a resource whose client calls a server that answers with
// answer, and the requests the server has received. A status of 0 cuts the
// response off instead.
func serve(t *testing.T, answer func(call) (status int, body string)) (*BetaTelemetryDestinationResource, *[]call) {
	t.Helper()
	calls := &[]call{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		c := call{r.Method, r.URL.RequestURI(), strings.Join(r.Header.Values("anthropic-beta"), ","), string(body)}
		*calls = append(*calls, c)
		status, response := answer(c)
		if status == 0 {
			// The client sends a request again when nothing has come back.
			w.Header().Set("content-length", "1")
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("key"), option.WithMaxRetries(0))
	return &BetaTelemetryDestinationResource{client: &client}, calls
}

// update applies plan over state through a server that answers every request
// with response.
func update(t *testing.T, state, plan tftypes.Value, response string) *resource.UpdateResponse {
	t.Helper()
	resp, _ := updateCalls(t, state, plan, plan, http.StatusOK, response)
	return resp
}

// updateCalls is update for a config that differs from the plan and a status
// other than 200. It also returns the requests.
func updateCalls(t *testing.T, state, plan, config tftypes.Value, status int, response string) (*resource.UpdateResponse, []call) {
	t.Helper()
	ctx := context.Background()
	r, calls := serve(t, func(call) (int, string) { return status, response })
	schema := ResourceSchema(ctx)
	// The framework starts a response from the prior state.
	resp := &resource.UpdateResponse{State: tfsdk.State{Raw: state, Schema: schema}}
	r.Update(ctx, resource.UpdateRequest{
		Config: tfsdk.Config{Raw: config, Schema: schema},
		Plan:   tfsdk.Plan{Raw: plan, Schema: schema},
		State:  tfsdk.State{Raw: state, Schema: schema},
	}, resp)
	return resp, *calls
}

func TestModifyPlanWarnsWhenAHostChangeRemovesHeaders(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		state map[string]tftypes.Value
		plan  map[string]tftypes.Value
	}{
		"another host": {
			plan: map[string]tftypes.Value{"endpoint_url": stringValue("https://new.example.com/otlp")},
		},
		"another port": {
			plan: map[string]tftypes.Value{"endpoint_url": stringValue("https://old.example.com:8443/otlp")},
		},
		"another scheme": {
			plan: map[string]tftypes.Value{"endpoint_url": stringValue("http://old.example.com/otlp")},
		},
		"no version in state or plan": {
			state: map[string]tftypes.Value{"headers_wo_version": versionValue(nil)},
			plan: map[string]tftypes.Value{
				"endpoint_url":       stringValue("https://new.example.com/otlp"),
				"headers_wo_version": versionValue(nil),
			},
		},
		"header_names unknown in the plan": {
			plan: map[string]tftypes.Value{
				"endpoint_url": stringValue("https://new.example.com/otlp"),
				"header_names": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, tftypes.UnknownValue),
			},
		},
		"a change of workspaces in the same update": {
			plan: map[string]tftypes.Value{
				"endpoint_url": stringValue("https://new.example.com/otlp"),
				"workspaces":   workspacesValue("wrkspc_1"),
			},
		},
		"workspaces known after apply": {
			plan: map[string]tftypes.Value{
				"endpoint_url": stringValue("https://new.example.com/otlp"),
				"workspaces":   unknownOf("workspaces"),
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			diags := modifyPlan(destination(tc.state), destination(tc.plan)).Diagnostics
			if diags.HasError() {
				t.Fatalf("a warning must never be an error: %v", diags)
			}
			warnings := diags.Warnings()
			if len(warnings) != 1 {
				t.Fatalf("want one warning, got %v", diags)
			}
			text := warnings[0].Summary() + warnings[0].Detail()
			if !strings.Contains(text, "change headers_wo_version in the same apply") {
				t.Errorf("the warning does not name the fix: %q", text)
			}
			for _, leaked := range []string{"example.com", secretName} {
				if strings.Contains(text, leaked) {
					t.Errorf("the warning quotes %q: %q", leaked, text)
				}
			}
		})
	}
}

func TestModifyPlanStaysQuietWhenHeadersAreKeptOrSent(t *testing.T) {
	t.Parallel()
	newHost := stringValue("https://new.example.com/otlp")
	objT := objectType()
	for name, tc := range map[string]struct {
		state tftypes.Value
		plan  tftypes.Value
	}{
		"create": {
			state: tftypes.NewValue(objT, nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": newHost}),
		},
		"destroy": {
			state: destination(nil),
			plan:  tftypes.NewValue(objT, nil),
		},
		"endpoint_url known after apply": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": stringValue(tftypes.UnknownValue)}),
		},
		"a change of path only": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": stringValue("https://old.example.com/v2")}),
		},
		"a change of case in the host": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": stringValue("https://OLD.example.com/otlp")}),
		},
		"the default port spelled out": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": stringValue("https://old.example.com:443/otlp")}),
		},
		"no headers": {
			state: destination(map[string]tftypes.Value{"header_names": namesValue()}),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": newHost, "header_names": namesValue()}),
		},
		"null header_names": {
			state: destination(map[string]tftypes.Value{"header_names": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)}),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": newHost}),
		},
		"a version bump": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": newHost, "headers_wo_version": versionValue(2)}),
		},
		"a first version": {
			state: destination(map[string]tftypes.Value{"headers_wo_version": versionValue(nil)}),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": newHost}),
		},
		"a version known after apply": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": newHost, "headers_wo_version": versionValue(tftypes.UnknownValue)}),
		},
		"a removed version": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": newHost, "headers_wo_version": versionValue(nil)}),
		},
		"an endpoint_url that is not a URL": {
			state: destination(nil),
			plan:  destination(map[string]tftypes.Value{"endpoint_url": stringValue("not a url")}),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diags := modifyPlan(tc.state, tc.plan).Diagnostics; len(diags) != 0 {
				t.Errorf("want no diagnostics, got %v", diags)
			}
		})
	}
}

// delivering is a destination that is enabled and has delivered, with the
// attributes in overrides replaced.
func delivering(overrides map[string]tftypes.Value) tftypes.Value {
	full := map[string]tftypes.Value{
		"display_name":    stringValue("old"),
		"updated_at":      stringValue("2026-11-01T00:00:00Z"),
		"state":           enabledValue(),
		"delivery_health": healthValue("2026-11-02T00:00:00Z"),
	}
	maps.Copy(full, overrides)
	return destination(full)
}

func TestModifyPlanKeepsWhatAnUpdateLeavesAlone(t *testing.T) {
	t.Parallel()
	kept, unknown := namesValue(secretName), unknownOf("header_names")
	for name, tc := range map[string]struct {
		state       map[string]tftypes.Value
		plan        map[string]tftypes.Value
		headerNames tftypes.Value
	}{
		"a rename": {
			plan:        map[string]tftypes.Value{"display_name": stringValue("new")},
			headerNames: kept,
		},
		"a change of path only": {
			plan:        map[string]tftypes.Value{"endpoint_url": stringValue("https://old.example.com/v2")},
			headerNames: kept,
		},
		"a change of case in the host": {
			plan:        map[string]tftypes.Value{"endpoint_url": stringValue("https://OLD.example.com/otlp")},
			headerNames: kept,
		},
		"the default port spelled out": {
			plan:        map[string]tftypes.Value{"endpoint_url": stringValue("https://old.example.com:443/otlp")},
			headerNames: kept,
		},
		"a change of traces": {
			plan: map[string]tftypes.Value{
				"traces": partial("traces", map[string]tftypes.Value{"enabled": tftypes.NewValue(tftypes.Bool, false)}),
			},
			headerNames: kept,
		},
		"another host": {
			plan:        map[string]tftypes.Value{"endpoint_url": stringValue("https://new.example.com/otlp")},
			headerNames: unknown,
		},
		"endpoint_url known after apply": {
			plan:        map[string]tftypes.Value{"endpoint_url": stringValue(tftypes.UnknownValue)},
			headerNames: unknown,
		},
		"a version bump": {
			plan:        map[string]tftypes.Value{"headers_wo_version": versionValue(2)},
			headerNames: unknown,
		},
		"a first version": {
			state:       map[string]tftypes.Value{"headers_wo_version": versionValue(nil)},
			headerNames: unknown,
		},
		"a removed version": {
			plan:        map[string]tftypes.Value{"headers_wo_version": versionValue(nil)},
			headerNames: unknown,
		},
		"a version known after apply": {
			plan:        map[string]tftypes.Value{"headers_wo_version": versionValue(tftypes.UnknownValue)},
			headerNames: unknown,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := modifyPlan(delivering(tc.state), delivering(tc.plan))

			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			planned := attributes(t, resp.Plan.Raw)
			if got := planned["header_names"]; !got.Equal(tc.headerNames) {
				t.Errorf("header_names: got %s, want %s", got, tc.headerNames)
			}
			if got := planned["state"]; !got.Equal(enabledValue()) {
				t.Errorf("state: got %s, want the prior value", got)
			}
			if got := planned["delivery_health"]; !got.Equal(healthValue("2026-11-02T00:00:00Z")) {
				t.Errorf("delivery_health: got %s, want the prior value", got)
			}
			if got := planned["updated_at"]; got.IsKnown() {
				t.Errorf("updated_at: got %s, want unknown", got)
			}
		})
	}
}

func TestModifyPlanLeavesAChangeOfBetasAlone(t *testing.T) {
	t.Parallel()
	plan := delivering(map[string]tftypes.Value{
		"betas": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{stringValue("a-beta")}),
	})

	resp := modifyPlan(delivering(nil), plan)

	if !resp.Plan.Raw.Equal(plan) {
		t.Errorf("got %s, want the plan as it was", resp.Plan.Raw)
	}
}

// answer is the API's response to an update, in which only the values that can
// differ from the plan vary.
func answer(headerNames, state, lastSuccessAt string) string {
	return `{
		"type": "telemetry_destination", "id": "tdst_1", "display_name": "new", "endpoint_url": "` + oldURL + `",
		"header_names": ` + headerNames + `, "state": ` + state + `, "workspaces": {"type": "all"},
		"traces": {"enabled": true, "endpoint_url": null, "content_mode": "metadata_only", "max_content_bytes": null},
		"delivery_health": {"last_success_at": "` + lastSuccessAt + `", "last_error": null, "last_error_at": null},
		"created_at": "2026-11-01T00:00:00Z", "updated_at": "2026-11-03T00:00:00Z"
	}`
}

func TestUpdateWritesTheValuesThePlanKnew(t *testing.T) {
	t.Parallel()
	const (
		names    = `["` + secretName + `"]`
		enabled  = `{"type": "enabled"}`
		disabled = `{"type": "disabled", "reason": {"type": "redirect"}}`
		planTime = "2026-11-02T00:00:00Z"
	)
	for name, tc := range map[string]struct {
		state    tftypes.Value
		response string
	}{
		"a delivery since the plan": {
			state:    enabledValue(),
			response: answer(names, enabled, "2026-11-02T12:00:00Z"),
		},
		"disabled since the plan": {
			state:    enabledValue(),
			response: answer(names, disabled, planTime),
		},
		"enabled since the plan": {
			state:    disabledValue("redirect"),
			response: answer(names, enabled, planTime),
		},
		"a header removed since the plan": {
			state:    enabledValue(),
			response: answer(`[]`, enabled, planTime),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			plan := delivering(map[string]tftypes.Value{
				"display_name": stringValue("new"),
				"updated_at":   unknownOf("updated_at"),
				"state":        tc.state,
			})

			resp := update(t, delivering(map[string]tftypes.Value{"state": tc.state}), plan, tc.response)

			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			planned, written := attributes(t, plan), attributes(t, resp.State.Raw)
			for _, attribute := range []string{"header_names", "state", "delivery_health"} {
				if !written[attribute].Equal(planned[attribute]) {
					t.Errorf("%s: got %s, want the planned %s", attribute, written[attribute], planned[attribute])
				}
			}
			if want := stringValue("2026-11-03T00:00:00Z"); !written["updated_at"].Equal(want) {
				t.Errorf("updated_at: got %s, want the response's %s", written["updated_at"], want)
			}
		})
	}
}

func TestUpdateReadsHeaderNamesThePlanDidNotKnow(t *testing.T) {
	t.Parallel()
	plan := delivering(map[string]tftypes.Value{
		"headers_wo_version": versionValue(2),
		"header_names":       unknownOf("header_names"),
		"updated_at":         unknownOf("updated_at"),
	})

	resp := update(t, delivering(nil), plan, answer(`["authorization"]`, `{"type": "enabled"}`, "2026-11-02T00:00:00Z"))

	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if got, want := attributes(t, resp.State.Raw)["header_names"], namesValue("authorization"); !got.Equal(want) {
		t.Errorf("header_names: got %s, want the response's %s", got, want)
	}
}

const (
	destinationURI = "/v1/organizations/telemetry_destinations/tdst_1"
	listURI        = destinationURI + "/workspaces?limit=1000"
	refused        = `{"type": "error", "error": {"type": "permission_error", "message": "refused"}}`
)

// stored is the API's response for a destination whose workspaces are of type
// kind.
func stored(kind string) string {
	all := answer(`["`+secretName+`"]`, `{"type": "enabled"}`, "2026-11-02T00:00:00Z")
	return strings.Replace(all, `{"type": "all"}`, `{"type": "`+kind+`"}`, 1)
}

func TestUpdateSendsAChangeOfWorkspaces(t *testing.T) {
	t.Parallel()
	all := armValue("all", nil)
	for name, tc := range map[string]struct {
		state, plan tftypes.Value
		want        string
	}{
		"a narrower list": {
			state: armValue("include", []string{"wrkspc_a", "wrkspc_b"}),
			plan:  armValue("include", []string{"wrkspc_a"}),
			want:  `{"type":"include","workspace_ids":["wrkspc_a"]}`,
		},
		"a wider list": {
			state: armValue("include", []string{"wrkspc_b"}),
			plan:  armValue("include", []string{"wrkspc_c", "wrkspc_b", "wrkspc_a"}),
			want:  `{"type":"include","workspace_ids":["wrkspc_a","wrkspc_b","wrkspc_c"]}`,
		},
		"a first list": {
			state: armValue("exclude", nil),
			plan:  armValue("exclude", []string{"wrkspc_a"}),
			want:  `{"type":"exclude","workspace_ids":["wrkspc_a"]}`,
		},
		"workspace_ids removed": {
			state: armValue("include", []string{"wrkspc_a"}),
			plan:  armValue("include", nil),
			want:  `{"type":"include","workspace_ids":[]}`,
		},
		"workspace_ids emptied": {
			state: armValue("exclude", []string{"wrkspc_a"}),
			plan:  armValue("exclude", []string{}),
			want:  `{"type":"exclude","workspace_ids":[]}`,
		},
		"all to include": {
			state: all,
			plan:  armValue("include", []string{"wrkspc_a"}),
			want:  `{"type":"include","workspace_ids":["wrkspc_a"]}`,
		},
		"all to exclude": {
			state: all,
			plan:  armValue("exclude", nil),
			want:  `{"type":"exclude","workspace_ids":[]}`,
		},
		"include to all": {
			state: armValue("include", []string{"wrkspc_a"}),
			plan:  all,
			want:  `{"type":"all"}`,
		},
		"include to exclude": {
			state: armValue("include", []string{"wrkspc_a"}),
			plan:  armValue("exclude", []string{"wrkspc_a"}),
			want:  `{"type":"exclude","workspace_ids":["wrkspc_a"]}`,
		},
		"exclude to all": {
			state: armValue("exclude", nil),
			plan:  all,
			want:  `{"type":"all"}`,
		},
		"exclude to include": {
			state: armValue("exclude", []string{"wrkspc_a"}),
			plan:  armValue("include", []string{"wrkspc_b"}),
			want:  `{"type":"include","workspace_ids":["wrkspc_b"]}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := delivering(map[string]tftypes.Value{"workspaces": tc.state})
			plan := delivering(map[string]tftypes.Value{"workspaces": tc.plan, "updated_at": unknownOf("updated_at")})

			resp, calls := updateCalls(t, state, plan, plan, http.StatusOK, stored(gjson.Get(tc.want, "type").String()))

			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if len(calls) != 1 || calls[0].method != http.MethodPost || calls[0].uri != destinationURI {
				t.Fatalf("want one POST to %s, got %v", destinationURI, calls)
			}
			if got := gjson.Get(calls[0].body, "workspaces").Raw; got != tc.want {
				t.Errorf("workspaces in the body: got %s, want %s", got, tc.want)
			}
			if got := attributes(t, resp.State.Raw)["workspaces"]; !got.Equal(tc.plan) {
				t.Errorf("workspaces in state: got %s, want the planned %s", got, tc.plan)
			}
		})
	}
}

func TestUpdateLeavesOutWorkspacesThePlanKeeps(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		kind   string
		state  tftypes.Value
		config tftypes.Value
	}{
		"all": {
			kind:   "all",
			state:  armValue("all", nil),
			config: armValue("all", nil),
		},
		"a list": {
			kind:   "include",
			state:  armValue("include", []string{"wrkspc_a", "wrkspc_b"}),
			config: armValue("include", []string{"wrkspc_b", "wrkspc_a"}),
		},
		"no workspace_ids": {
			kind:   "exclude",
			state:  armValue("exclude", nil),
			config: armValue("exclude", nil),
		},
		"an empty workspace_ids": {
			kind:   "exclude",
			state:  armValue("exclude", []string{}),
			config: armValue("exclude", []string{}),
		},
		// With ignore_changes, Terraform plans the value in state, which holds
		// whatever the last refresh found.
		"a list changed outside Terraform and ignored": {
			kind:   "include",
			state:  armValue("include", []string{"wrkspc_a", "wrkspc_outside"}),
			config: armValue("include", []string{"wrkspc_a"}),
		},
		"a type changed outside Terraform and ignored": {
			kind:   "exclude",
			state:  armValue("exclude", []string{"wrkspc_outside"}),
			config: armValue("all", nil),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := delivering(map[string]tftypes.Value{"workspaces": tc.state})
			plan := delivering(map[string]tftypes.Value{"workspaces": tc.state, "display_name": stringValue("new")})
			config := delivering(map[string]tftypes.Value{"workspaces": tc.config, "display_name": stringValue("new")})

			resp, calls := updateCalls(t, state, plan, config, http.StatusOK, stored(tc.kind))

			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if len(calls) != 1 {
				t.Fatalf("want one request, got %v", calls)
			}
			body := gjson.Parse(calls[0].body)
			if got := body.Get("display_name").String(); got != "new" {
				t.Errorf("display_name in the body: got %q, want the new name", got)
			}
			if got := body.Get("workspaces"); got.Exists() {
				t.Errorf("workspaces in the body: got %s, want none", got.Raw)
			}
			if got := attributes(t, resp.State.Raw)["workspaces"]; !got.Equal(tc.state) {
				t.Errorf("workspaces in state: got %s, want the prior %s", got, tc.state)
			}
		})
	}
}

func TestUpdateThatTheAPIRefusesLeavesStateAlone(t *testing.T) {
	t.Parallel()
	state := delivering(map[string]tftypes.Value{"workspaces": armValue("include", []string{"wrkspc_a"})})
	plan := delivering(map[string]tftypes.Value{
		"workspaces": armValue("include", []string{"wrkspc_a", "wrkspc_b"}),
		"updated_at": unknownOf("updated_at"),
	})

	resp, calls := updateCalls(t, state, plan, plan, http.StatusForbidden, refused)

	if !resp.Diagnostics.HasError() {
		t.Error("want an error")
	}
	if len(calls) != 1 {
		t.Errorf("want one request, got %v", calls)
	}
	if !resp.State.Raw.Equal(state) {
		t.Errorf("got %s, want the prior state", resp.State.Raw)
	}
}

// remote is what the API holds for the destination: the type of its workspaces
// and its list, in the pages the API returns it in. The list request numbered
// failAt, counted from one, gets status.
type remote struct {
	kind   string
	pages  [][]string
	failAt int
	status int
}

// read refreshes state from api, and also returns the requests.
func read(t *testing.T, state tftypes.Value, api remote) (*resource.ReadResponse, []call) {
	t.Helper()
	ctx := context.Background()
	listed := 0
	r, calls := serve(t, func(c call) (int, string) {
		if c.uri == destinationURI {
			return http.StatusOK, stored(api.kind)
		}
		if listed++; listed == api.failAt {
			return api.status, refused
		}
		// A cursor is the number of the page it leads to.
		page, next, want := listed-1, "null", listURI
		if page > 0 {
			want += "&page=" + strconv.Itoa(page)
		}
		if c.uri != want {
			t.Errorf("list request %d: got %s, want %s", listed, c.uri, want)
		}
		if page+1 < len(api.pages) {
			next = `"` + strconv.Itoa(page+1) + `"`
		}
		entries := []string{}
		if page < len(api.pages) {
			for _, id := range api.pages[page] {
				entries = append(entries, `{"type": "telemetry_destination_workspace", "telemetry_destination_id": "tdst_1", `+
					`"workspace_id": "`+id+`", "created_at": "2026-11-01T00:00:00Z"}`)
			}
		}
		return http.StatusOK, `{"data": [` + strings.Join(entries, ",") + `], "next_page": ` + next + `}`
	})
	// The framework starts a response from the prior state.
	resp := &resource.ReadResponse{State: tfsdk.State{Raw: state, Schema: ResourceSchema(ctx)}}
	r.Read(ctx, resource.ReadRequest{State: tfsdk.State{Raw: state, Schema: ResourceSchema(ctx)}}, resp)
	return resp, *calls
}

func TestReadFillsWorkspaceIDsFromTheList(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		state tftypes.Value
		api   remote
		want  tftypes.Value
	}{
		"the list in state": {
			state: armValue("include", []string{"wrkspc_a", "wrkspc_b"}),
			api:   remote{kind: "include", pages: [][]string{{"wrkspc_b", "wrkspc_a"}}},
			want:  armValue("include", []string{"wrkspc_a", "wrkspc_b"}),
		},
		"two pages": {
			state: armValue("exclude", []string{"wrkspc_a"}),
			api:   remote{kind: "exclude", pages: [][]string{{"wrkspc_c", "wrkspc_b"}, {"wrkspc_a"}}},
			want:  armValue("exclude", []string{"wrkspc_a", "wrkspc_b", "wrkspc_c"}),
		},
		"an empty list and no workspace_ids": {
			state: armValue("include", nil),
			api:   remote{kind: "include"},
			want:  armValue("include", nil),
		},
		"an empty list and an empty workspace_ids": {
			state: armValue("include", []string{}),
			api:   remote{kind: "include"},
			want:  armValue("include", []string{}),
		},
		"a list changed outside Terraform": {
			state: armValue("include", []string{"wrkspc_a", "wrkspc_b"}),
			api:   remote{kind: "include", pages: [][]string{{"wrkspc_outside", "wrkspc_a"}}},
			want:  armValue("include", []string{"wrkspc_a", "wrkspc_outside"}),
		},
		"a list emptied outside Terraform": {
			state: armValue("include", []string{"wrkspc_a"}),
			api:   remote{kind: "include"},
			want:  armValue("include", []string{}),
		},
		"a list started outside Terraform": {
			state: armValue("exclude", nil),
			api:   remote{kind: "exclude", pages: [][]string{{"wrkspc_outside"}}},
			want:  armValue("exclude", []string{"wrkspc_outside"}),
		},
		"a type changed outside Terraform": {
			state: armValue("include", []string{"wrkspc_a"}),
			api:   remote{kind: "exclude", pages: [][]string{{"wrkspc_outside"}}},
			want:  armValue("exclude", []string{"wrkspc_outside"}),
		},
		"a type changed outside Terraform to one with an empty list": {
			state: armValue("include", []string{"wrkspc_a"}),
			api:   remote{kind: "exclude"},
			want:  armValue("exclude", nil),
		},
		"all changed outside Terraform": {
			state: armValue("all", nil),
			api:   remote{kind: "include", pages: [][]string{{"wrkspc_outside"}}},
			want:  armValue("include", []string{"wrkspc_outside"}),
		},
		// What an import leaves for the read that follows it.
		"an import": {
			state: armValue("include", nil),
			api:   remote{kind: "include", pages: [][]string{{"wrkspc_a"}}},
			want:  armValue("include", []string{"wrkspc_a"}),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp, calls := read(t, delivering(map[string]tftypes.Value{"workspaces": tc.state}), tc.api)

			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if want := 1 + max(len(tc.api.pages), 1); len(calls) != want {
				t.Errorf("want %d requests, got %v", want, calls)
			}
			if i := slices.IndexFunc(calls, func(c call) bool { return c.method != http.MethodGet }); i >= 0 {
				t.Errorf("a refresh must only read, got %v", calls[i])
			}
			if got := attributes(t, resp.State.Raw)["workspaces"]; !got.Equal(tc.want) {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestReadAsksForNoListOfAll(t *testing.T) {
	t.Parallel()
	for name, state := range map[string]tftypes.Value{
		"all in state":                 armValue("all", nil),
		"changed to outside Terraform": armValue("include", []string{"wrkspc_a"}),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp, calls := read(t, delivering(map[string]tftypes.Value{"workspaces": state}), remote{kind: "all"})

			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if len(calls) != 1 || calls[0].uri != destinationURI {
				t.Errorf("want one request, to %s, got %v", destinationURI, calls)
			}
			if got, want := attributes(t, resp.State.Raw)["workspaces"], armValue("all", nil); !got.Equal(want) {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestReadSendsBetasWithEveryRequest(t *testing.T) {
	t.Parallel()
	state := delivering(map[string]tftypes.Value{
		"workspaces": armValue("include", []string{"wrkspc_a", "wrkspc_b"}),
		"betas":      namesValue("a-beta"),
	})

	resp, calls := read(t, state, remote{kind: "include", pages: [][]string{{"wrkspc_a"}, {"wrkspc_b"}}})

	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if len(calls) != 3 {
		t.Fatalf("want three requests, got %v", calls)
	}
	for _, c := range calls {
		if betas := strings.Split(c.betas, ","); !slices.Contains(betas, "a-beta") {
			t.Errorf("%s: anthropic-beta is %q, want a-beta in it", c.uri, c.betas)
		}
	}
}

func TestReadKeepsWorkspaceIDsWhenTheListIsRefused(t *testing.T) {
	t.Parallel()
	pages := [][]string{{"wrkspc_outside"}, {"wrkspc_a"}}
	for name, tc := range map[string]struct {
		state tftypes.Value
		api   remote
		want  tftypes.Value
	}{
		"the list in state": {
			state: armValue("include", []string{"wrkspc_a"}),
			api:   remote{kind: "include", pages: pages, failAt: 1, status: http.StatusForbidden},
			want:  armValue("include", []string{"wrkspc_a"}),
		},
		"an empty workspace_ids": {
			state: armValue("exclude", []string{}),
			api:   remote{kind: "exclude", pages: pages, failAt: 1, status: http.StatusForbidden},
			want:  armValue("exclude", []string{}),
		},
		"the second page": {
			state: armValue("include", []string{"wrkspc_a"}),
			api:   remote{kind: "include", pages: pages, failAt: 2, status: http.StatusForbidden},
			want:  armValue("include", []string{"wrkspc_a"}),
		},
		// What an import leaves for the read that follows it.
		"an import": {
			state: armValue("include", nil),
			api:   remote{kind: "include", pages: pages, failAt: 1, status: http.StatusForbidden},
			want:  armValue("include", nil),
		},
		// The list in state belongs to the old type.
		"a type changed outside Terraform": {
			state: armValue("include", []string{"wrkspc_a"}),
			api:   remote{kind: "exclude", pages: pages, failAt: 1, status: http.StatusForbidden},
			want:  armValue("exclude", nil),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp, calls := read(t, delivering(map[string]tftypes.Value{"workspaces": tc.state}), tc.api)

			if len(resp.Diagnostics) != 1 || resp.Diagnostics.WarningsCount() != 1 {
				t.Fatalf("want one warning and nothing else, got %v", resp.Diagnostics)
			}
			if got, want := resp.Diagnostics[0].Summary(), "Could not list the destination's workspaces"; got != want {
				t.Errorf("summary: got %q, want %q", got, want)
			}
			if got := resp.Diagnostics[0].Detail(); !strings.Contains(got, "\n  refused\n") {
				t.Errorf("detail: got %q, want the API's message in it", got)
			}
			if want := 1 + tc.api.failAt; len(calls) != want {
				t.Errorf("want %d requests, got %v", want, calls)
			}
			// Terraform refuses a refreshed state that holds an unknown value.
			if !resp.State.Raw.IsFullyKnown() {
				t.Errorf("got %s, want every value known", resp.State.Raw)
			}
			written := attributes(t, resp.State.Raw)
			if got := written["workspaces"]; !got.Equal(tc.want) {
				t.Errorf("workspaces: got %s, want %s", got, tc.want)
			}
			if got, want := written["display_name"], stringValue("new"); !got.Equal(want) {
				t.Errorf("display_name: got %s, want the API's %s", got, want)
			}
		})
	}
}

func TestReadThatCannotListLeavesStateAlone(t *testing.T) {
	t.Parallel()
	pages := [][]string{{"wrkspc_outside"}, {"wrkspc_a"}}
	for name, api := range map[string]remote{
		"a server error":                    {kind: "include", pages: pages, failAt: 1, status: http.StatusInternalServerError},
		"a server error on the second page": {kind: "include", pages: pages, failAt: 2, status: http.StatusInternalServerError},
		"a server error after a new type":   {kind: "exclude", pages: pages, failAt: 1, status: http.StatusInternalServerError},
		"not found":                         {kind: "include", pages: pages, failAt: 1, status: http.StatusNotFound},
		"rate limited":                      {kind: "include", pages: pages, failAt: 1, status: http.StatusTooManyRequests},
		"unauthorized":                      {kind: "include", pages: pages, failAt: 1, status: http.StatusUnauthorized},
		"a response cut off":                {kind: "include", pages: pages, failAt: 1, status: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := delivering(map[string]tftypes.Value{"workspaces": armValue("include", []string{"wrkspc_a"})})

			resp, _ := read(t, state, api)

			if len(resp.Diagnostics) != 1 || resp.Diagnostics.ErrorsCount() != 1 {
				t.Fatalf("want one error and nothing else, got %v", resp.Diagnostics)
			}
			if got, want := resp.Diagnostics[0].Detail(), "The provider could not list the destination's workspaces"; !strings.HasPrefix(got, want) {
				t.Errorf("detail: got %q, want it to start with %q", got, want)
			}
			if !resp.State.Raw.Equal(state) {
				t.Errorf("got %s, want the prior state", resp.State.Raw)
			}
		})
	}
}

func TestHostKey(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		a, b string
		same bool
	}{
		{"https://example.com/a", "https://example.com/b", true},
		{"https://example.com", "https://EXAMPLE.com", true},
		{"HTTPS://example.com", "https://example.com", true},
		{"https://example.com", "https://example.com:443", true},
		{"http://example.com", "http://example.com:80", true},
		{"https://example.com", "https://example.com:8443", false},
		{"https://example.com", "http://example.com", false},
		{"https://example.com", "http://example.com:443", false},
		{"https://example.com", "https://sub.example.com", false},
		{"https://example.com", "https://example.com.", false},
	} {
		a, okA := hostKey(tc.a)
		b, okB := hostKey(tc.b)
		if !okA || !okB {
			t.Errorf("hostKey(%q), hostKey(%q): ok %v, %v", tc.a, tc.b, okA, okB)
			continue
		}
		if (a == b) != tc.same {
			t.Errorf("%q and %q: keys %q and %q, want same = %v", tc.a, tc.b, a, b, tc.same)
		}
	}
	for _, bad := range []string{"", "example.com", "https://", "https://example.com:0", "::"} {
		if key, ok := hostKey(bad); ok {
			t.Errorf("hostKey(%q) = %q, want not ok", bad, key)
		}
	}
}
