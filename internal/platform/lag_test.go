// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_organization_webhook"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_issuer"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_rule"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_rule_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/service_account"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace_service_account"
)

type answer struct {
	status int
	body   string
	// anonymous leaves out the header that names the organization.
	anonymous bool
}

func apiError(status int, message string) answer {
	return answer{status: status, body: fmt.Sprintf(`{"type":"error","error":{"type":"error","message":%q}}`, message)}
}

var started = time.Now()

// stamp is in whole seconds, as timestamps in state are.
func stamp(age time.Duration) string { return started.Add(-age).UTC().Format(time.RFC3339) }

// scripted is provider data for an API that gives answers in turn and then
// repeats the last, and a count of the requests it got.
func scripted(t *testing.T, answers []answer) (*platform.ProviderData, *int) {
	t.Helper()
	requests := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		a := answers[min(requests, len(answers)-1)]
		requests++
		w.Header().Set("content-type", "application/json")
		if !a.anonymous {
			w.Header().Set("anthropic-organization-id", "11111111-1111-1111-1111-111111111111")
		}
		w.WriteHeader(a.status)
		_, _ = w.Write([]byte(a.body))
	}))
	t.Cleanup(api.Close)
	return &platform.ProviderData{Client: watchedClient(api.URL), Platform: platform.FirstParty, Credential: "a login"}, &requests
}

// object is a value of typ with the attributes it shares with attrs set.
func object(typ tftypes.Type, attrs map[string]any) tftypes.Value {
	vals := map[string]tftypes.Value{}
	for name, attrType := range typ.(tftypes.Object).AttributeTypes {
		vals[name] = tftypes.NewValue(attrType, attrs[name])
	}
	return tftypes.NewValue(typ, vals)
}

func summaries(diags diag.Diagnostics) string {
	var out []string
	for _, d := range diags {
		out = append(out, d.Summary())
	}
	return strings.Join(out, "; ")
}

func TestA404ThatDoesNotShowAnObjectIsGone(t *testing.T) {
	const (
		recent, old = time.Minute, 11 * time.Minute
		allTries    = 6
		notYet      = "Resource not found yet"
		refused     = "Cannot tell whether the resource exists"
		dropped     = "Resource not found"
		apiNotFound = "Anthropic API error: 404 Not Found"
		apiInvalid  = "Anthropic API error: 400 Bad Request"
	)
	issuer, rule, attachment := federation_issuer.NewResource, federation_rule.NewResource, federation_rule_workspace.NewResource
	missing := apiError(http.StatusNotFound, "not found")
	hidden := missing
	hidden.anonymous = true
	noIssuer := apiError(http.StatusBadRequest, "issuer fdis_1 not found in organization")
	found := answer{status: http.StatusOK, body: `{"id":"id_1","workspace_id":"wrkspc_1"}`}
	updated := func(age time.Duration) answer {
		return answer{status: http.StatusOK, body: fmt.Sprintf(`{"id":"id_1","updated_at":%q}`, stamp(age))}
	}
	archived := answer{status: http.StatusOK, body: fmt.Sprintf(`{"id":"id_1","archived_at":%q}`, stamp(0))}
	listed := answer{status: http.StatusOK, body: `{"data":[{"workspace_id":"wrkspc_1"}],"next_page":null}`}
	unlisted := answer{status: http.StatusOK, body: `{"data":[],"next_page":null}`}

	for _, tc := range []struct {
		name        string
		operation   string
		resource    func() resource.Resource
		age         time.Duration
		answers     []answer
		interrupted bool
		// unchecked is a run with organization_id = "unchecked", which has no
		// credential to name.
		unchecked bool
		requests  int
		diags     string
		// gone says that a read took the object out of state.
		gone bool
		// kept says that a read which succeeded left state as it was.
		kept bool
	}{
		{name: "a new rule shows up", operation: "read", resource: rule, age: recent, answers: []answer{missing, missing, found}, requests: 3},
		{name: "a new issuer shows up", operation: "read", resource: issuer, age: recent, answers: []answer{missing, found}, requests: 2},
		{name: "a new rule stays missing", operation: "read", resource: rule, age: recent, answers: []answer{missing}, requests: allTries, diags: notYet},
		{name: "an interrupted wait", operation: "read", resource: rule, age: recent, answers: []answer{missing}, interrupted: true, requests: 1, diags: notYet},
		{name: "an old rule is missing", operation: "read", resource: rule, age: old, answers: []answer{missing}, requests: 1, diags: dropped, gone: true},
		{name: "a new rule was archived", operation: "read", resource: rule, age: recent, answers: []answer{archived}, requests: 1, diags: "Resource archived", gone: true},
		{name: "a read from before a recent update", operation: "read", resource: rule, age: recent, answers: []answer{updated(old)}, requests: 1, kept: true},
		{name: "a read from the second of a recent update", operation: "read", resource: rule, age: recent, answers: []answer{updated(recent)}, requests: 1},
		{name: "a read from after a recent update", operation: "read", resource: rule, age: recent, answers: []answer{updated(0)}, requests: 1},
		{name: "a read from before an old update", operation: "read", resource: rule, age: old, answers: []answer{updated(2 * old)}, requests: 1},
		{name: "a service account read from before an update", operation: "read", resource: service_account.NewResource, age: recent, answers: []answer{updated(old)}, requests: 1},
		{name: "a clock slightly behind", operation: "read", resource: rule, age: -recent, answers: []answer{missing, found}, requests: 2},
		{name: "a clock far behind", operation: "read", resource: rule, age: -old, answers: []answer{missing}, requests: 1, diags: dropped, gone: true},
		{name: "a failure after a 404", operation: "read", resource: rule, age: recent, answers: []answer{missing, apiError(http.StatusBadRequest, "no")}, requests: 2, diags: apiInvalid},
		{name: "a new attachment shows up", operation: "read", resource: attachment, age: recent, answers: []answer{missing, unlisted, listed}, requests: 3},
		{name: "a new attachment was removed", operation: "read", resource: attachment, age: recent, answers: []answer{unlisted}, requests: allTries, diags: dropped, gone: true},
		{name: "a new attachment's rule stays missing", operation: "read", resource: attachment, age: recent, answers: []answer{missing}, requests: allTries, diags: notYet},
		{name: "an old attachment was removed", operation: "read", resource: attachment, age: old, answers: []answer{unlisted}, requests: 1, diags: dropped, gone: true},
		{name: "a new service account is missing", operation: "read", resource: service_account.NewResource, age: recent, answers: []answer{missing}, requests: 1, diags: dropped, gone: true},

		{name: "a new rule is archived once found", operation: "delete", resource: rule, age: recent, answers: []answer{missing, found}, requests: 2},
		{name: "a new issuer stays missing", operation: "delete", resource: issuer, age: recent, answers: []answer{missing}, requests: allTries, diags: notYet},
		{name: "a new attachment is removed once found", operation: "delete", resource: attachment, age: recent, answers: []answer{missing, found}, requests: 2},
		{name: "an old rule is gone already", operation: "delete", resource: rule, age: old, answers: []answer{missing}, requests: 1},

		{name: "a new issuer is updated once found", operation: "update", resource: issuer, age: recent, answers: []answer{missing, found}, requests: 2},
		{name: "an old issuer is missing", operation: "update", resource: issuer, age: old, answers: []answer{missing}, requests: 1, diags: apiNotFound},

		{name: "an attachment waits for its rule", operation: "create", resource: attachment, answers: []answer{missing, found}, requests: 2},
		{name: "an attachment to no rule", operation: "create", resource: attachment, answers: []answer{missing}, requests: allTries, diags: apiNotFound},
		{name: "a rule waits for its issuer", operation: "create", resource: rule, answers: []answer{noIssuer, found}, requests: 2},
		{name: "a rule of no issuer", operation: "create", resource: rule, answers: []answer{noIssuer}, requests: allTries, diags: apiInvalid},
		{name: "a rule refused for another reason", operation: "create", resource: rule, answers: []answer{apiError(http.StatusBadRequest, "name is too long")}, requests: 1, diags: apiInvalid},
		{name: "a rule that may have been created", operation: "create", resource: rule, answers: []answer{apiError(http.StatusInternalServerError, "issuer fdis_1 not found in organization")}, requests: 1, diags: "Anthropic API error: 500 Internal Server Error; The resource may have been created"},
		{name: "an issuer is not found at create", operation: "create", resource: issuer, answers: []answer{missing}, requests: 1, diags: apiNotFound},

		{name: "hidden: a new rule", operation: "read", resource: rule, age: recent, answers: []answer{hidden}, requests: 1, diags: refused},
		{name: "hidden: an old issuer", operation: "read", resource: issuer, age: old, answers: []answer{hidden}, requests: 1, diags: refused},
		{name: "hidden: a new attachment", operation: "read", resource: attachment, age: recent, answers: []answer{hidden}, requests: 1, diags: refused},
		{name: "hidden: a service account", operation: "read", resource: service_account.NewResource, age: old, answers: []answer{hidden}, requests: 1, diags: refused},
		{name: "hidden: a membership", operation: "read", resource: workspace_service_account.NewResource, age: old, answers: []answer{hidden}, requests: 1, diags: refused},
		{name: "hidden: a webhook", operation: "read", resource: beta_organization_webhook.NewResource, age: old, answers: []answer{hidden}, requests: 1, diags: refused},
		{name: "hidden: a destroy", operation: "delete", resource: service_account.NewResource, age: old, answers: []answer{hidden}, requests: 1, diags: refused},
		{name: "hidden: a create", operation: "create", resource: attachment, answers: []answer{hidden}, requests: 1, diags: apiNotFound},
		{name: "hidden: an unchecked run", operation: "read", resource: rule, age: old, answers: []answer{hidden}, unchecked: true, requests: 1, diags: refused},
		{name: "hidden: an unchecked run", operation: "delete", resource: issuer, age: old, answers: []answer{hidden}, unchecked: true, requests: 1, diags: refused},
		{name: "a new rule shows up in an unchecked run", operation: "read", resource: rule, age: recent, answers: []answer{missing, found}, unchecked: true, requests: 2},
		{name: "a membership was removed", operation: "read", resource: workspace_service_account.NewResource, age: old, answers: []answer{missing}, requests: 1, diags: dropped, gone: true},
		{name: "a type that hides nothing", operation: "read", resource: workspace.NewResource, age: old, answers: []answer{hidden}, requests: 1, diags: dropped, gone: true},
		{name: "an open refusal", operation: "delete", resource: service_account.NewResource, age: old, answers: []answer{apiError(http.StatusForbidden, "no")}, requests: 1, diags: "Anthropic API error: 403 Forbidden"},
		{name: "an open refusal", operation: "read", resource: rule, age: recent, answers: []answer{apiError(http.StatusForbidden, "no")}, requests: 1, diags: "Anthropic API error: 403 Forbidden"},
	} {
		t.Run(tc.operation+": "+tc.name, func(t *testing.T) {
			ctx := context.Background()
			if tc.interrupted {
				platform.SkipPauses(t, context.Canceled)
			} else {
				platform.SkipPauses(t, nil)
			}
			data, requests := scripted(t, tc.answers)
			if tc.unchecked {
				data.Credential = ""
			}
			guarded := platform.GuardResource(tc.resource)()
			guarded.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: data}, &resource.ConfigureResponse{})
			var schema resource.SchemaResponse
			guarded.Schema(ctx, resource.SchemaRequest{}, &schema)
			typ := schema.Schema.Type().TerraformType(ctx)
			attrs := map[string]any{
				"id": "id_1", "name": "one", "issuer_id": "fdis_1", "federation_rule_id": "fdrl_1", "service_account_id": "svac_1", "deletion_protection": false,
				"created_at": stamp(tc.age), "updated_at": stamp(tc.age),
			}
			if _, named := typ.(tftypes.Object).AttributeTypes["issuer_id"]; !named {
				attrs["workspace_id"] = "wrkspc_1"
			}
			state := tfsdk.State{Schema: schema.Schema, Raw: object(typ, attrs)}
			attrs["name"] = "two"
			plan := tfsdk.Plan{Schema: schema.Schema, Raw: object(typ, attrs)}

			var diags diag.Diagnostics
			switch tc.operation {
			case "create":
				resp := resource.CreateResponse{State: tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(typ, nil)}}
				guarded.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
				diags = resp.Diagnostics
			case "read":
				resp := resource.ReadResponse{State: state}
				guarded.Read(ctx, resource.ReadRequest{State: state}, &resp)
				diags = resp.Diagnostics
				if gone := resp.State.Raw.IsNull(); gone != tc.gone {
					t.Errorf("out of state: %t, want %t", gone, tc.gone)
				}
				if kept := resp.State.Raw.Equal(state.Raw); kept != (tc.kept || diags.HasError()) {
					t.Errorf("state left as it was: %t: %s", kept, resp.State.Raw)
				}
			case "update":
				resp := resource.UpdateResponse{State: state}
				guarded.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
				diags = resp.Diagnostics
			case "delete":
				resp := resource.DeleteResponse{State: state}
				guarded.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
				diags = resp.Diagnostics
			}
			if got := summaries(diags); got != tc.diags {
				t.Errorf("diagnostics = %q, want %q", got, tc.diags)
			}
			if *requests != tc.requests {
				t.Errorf("made %d requests, want %d", *requests, tc.requests)
			}
			if tc.diags == notYet && diags.HasError() && strings.Count(diags[0].Detail(), " 10 minutes") != 2 {
				t.Errorf("the error must say how long it lasts: %s", diags[0].Detail())
			}
			if tc.answers[0].anonymous && diags.HasError() && strings.Contains(diags[0].Detail(), "This run authenticates with a login.") == tc.unchecked {
				t.Errorf("the refusal must name the credential, unless the run knows none: %s", diags[0].Detail())
			}
		})
	}
}

func TestOnlyALaggingDataSourceTriesA404Again(t *testing.T) {
	for id, tc := range map[string]struct {
		dataSource func() datasource.DataSource
		requests   int
	}{
		"federation_rule_id": {federation_rule.NewFederationRuleDataSource, 2},
		"service_account_id": {service_account.NewServiceAccountDataSource, 1},
	} {
		ctx := context.Background()
		platform.SkipPauses(t, nil)
		data, requests := scripted(t, []answer{apiError(http.StatusNotFound, "not found"), {status: http.StatusOK, body: `{"id":"id_1"}`}})
		guarded := platform.GuardDataSource(tc.dataSource)()
		guarded.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: data}, &datasource.ConfigureResponse{})
		var schema datasource.SchemaResponse
		guarded.Schema(ctx, datasource.SchemaRequest{}, &schema)
		config := object(schema.Schema.Type().TerraformType(ctx), map[string]any{id: "id_1"})

		resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema, Raw: config}}
		guarded.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema.Schema, Raw: config}}, &resp)
		if *requests != tc.requests || resp.Diagnostics.HasError() != (tc.requests == 1) {
			t.Errorf("%s: got %q after %d requests, want %d", id, summaries(resp.Diagnostics), *requests, tc.requests)
		}
	}
}

func TestTheTablesFor404sNameResourceTypes(t *testing.T) {
	ctx := context.Background()
	types := map[string]bool{}
	for _, newResource := range internal.NewProvider("test")().Resources(ctx) {
		var metadata resource.MetadataResponse
		newResource().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "anthropic"}, &metadata)
		types[metadata.TypeName] = true
	}
	for _, table := range platform.TablesFor404s() {
		for name := range table {
			if !types[name] {
				t.Errorf("%s is not a resource type", name)
			}
		}
	}
}
