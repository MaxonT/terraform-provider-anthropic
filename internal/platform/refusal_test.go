// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/ratelimit"
)

const (
	adminKey       = "an Admin API key"
	noWorkspaceKey = "a personal or service account key that isn't scoped to a workspace"
	adminLogin     = "an `org:admin` login or federation token"
	workspaceKey   = "an API key that acts in workspace wrkspc_01a"
	login          = "a login or token that acts in workspace wrkspc_01a"

	// What follows the credential's name for a toy of type anthropic_beta_agents.
	useAWorkspaceCredential     = " It is an organization-level credential, and anthropic_beta_agents is workspace-level. Most workspace-level resources need an API key or `ant auth login` profile for their workspace. The resource's documentation lists any exceptions."
	useAnOrganizationCredential = " anthropic_beta_agents is organization-level, and most such resources need an organization-level credential, such as an `ant auth login --scope org:admin` profile."
)

// names is the sentence every hint starts with.
func names(credential string) string { return "This run authenticates with " + credential + "." }

// statusAPI answers every request with the status its `status` parameter asks for.
func statusAPI(t *testing.T) *httptest.Server {
	t.Helper()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status, err := strconv.Atoi(r.URL.Query().Get("status"))
		if err != nil {
			t.Errorf("%s: %v", r.URL, err)
		}
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(status)
		if status >= 400 {
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"some_error","message":"the API's own words"}}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(api.Close)
	return api
}

// watchedClient is a client built the way the provider builds its own. Options
// in more replace its own.
func watchedClient(baseURL string, more ...option.RequestOption) *anthropic.Client {
	client := anthropic.NewClient(append([]option.RequestOption{
		option.WithHTTPClient(&http.Client{Transport: platform.NoteAnswers(http.DefaultTransport)}),
		option.WithBaseURL(baseURL),
		option.WithAPIKey("k"),
		option.WithMaxRetries(0),
	}, more...)...)
	return &client
}

// rateLimitedFirst makes a watchedClient's every request meet a 429 and reach
// the API on its second try. Each reading of the clock is 47 seconds later than
// the one before, so that is how long the wait seems to take.
func rateLimitedFirst() []option.RequestOption {
	var now time.Time
	limited := false
	api := roundTrip(func(r *http.Request) (*http.Response, error) {
		if limited = !limited; limited {
			return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After-Ms": {"1"}}, Body: http.NoBody}, nil
		}
		return http.DefaultTransport.RoundTrip(r)
	})
	clock := func() time.Time {
		now = now.Add(47 * time.Second)
		return now
	}
	return []option.RequestOption{
		option.WithHTTPClient(&http.Client{Transport: platform.NoteAnswers(ratelimit.Transport(api, clock))}),
		option.WithMaxRetries(1),
	}
}

// scriptedDataSource is anthropic_beta_agents with a Read that a test writes.
type scriptedDataSource struct {
	toyDataSource
	read func(ctx context.Context, diags *diag.Diagnostics)
}

func (d *scriptedDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	d.read(ctx, &resp.Diagnostics)
}

// readGuarded runs read behind a guard configured with data, on top of the
// diagnostics in earlier.
func readGuarded(t *testing.T, data *platform.ProviderData, earlier diag.Diagnostics, read func(context.Context, *diag.Diagnostics)) diag.Diagnostics {
	t.Helper()
	ctx := context.Background()
	guarded := platform.GuardDataSource(func() datasource.DataSource {
		return &scriptedDataSource{toyDataSource{suffix: "_beta_agents"}, read}
	})()
	if data != nil {
		var configured datasource.ConfigureResponse
		guarded.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: data}, &configured)
		if configured.Diagnostics.HasError() {
			t.Fatal(configured.Diagnostics)
		}
	}
	resp := datasource.ReadResponse{Diagnostics: earlier}
	guarded.Read(ctx, datasource.ReadRequest{}, &resp)
	return resp.Diagnostics
}

func TestARefusalNamesTheCredential(t *testing.T) {
	api := statusAPI(t)
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()

	firstParty := func(credential string, organizationScoped bool) *platform.ProviderData {
		return &platform.ProviderData{Platform: platform.FirstParty, Credential: credential, OrganizationScoped: organizationScoped}
	}
	for name, tc := range map[string]struct {
		data *platform.ProviderData
		// Each request is a path with the status to answer. The toy reports the
		// last one's error, as a resource does.
		requests []string
		prefix   string
		// want is what the error gains, or empty when it must stay as it was.
		want string
	}{
		"an Admin API key, workspace-level, 401":      {data: firstParty(adminKey, true), requests: []string{"v1/agents?status=401"}, want: names(adminKey) + useAWorkspaceCredential},
		"an Admin API key, workspace-level, 403":      {data: firstParty(adminKey, true), requests: []string{"v1/vaults/vlt_1?status=403"}, want: names(adminKey) + useAWorkspaceCredential},
		"an Admin API key, organization-level, 401":   {data: firstParty(adminKey, true), requests: []string{"v1/organizations/service_accounts?status=401"}, want: names(adminKey)},
		"an Admin API key, organization-level, 403":   {data: firstParty(adminKey, true), requests: []string{"v1/organizations/rbac_groups?status=403"}, want: names(adminKey)},
		"a key with no workspace, workspace-level":    {data: firstParty(noWorkspaceKey, true), requests: []string{"v1/skills?status=401"}, want: names(noWorkspaceKey) + useAWorkspaceCredential},
		"a key with no workspace, organization-level": {data: firstParty(noWorkspaceKey, true), requests: []string{"v1/organizations/workspaces?status=403"}, want: names(noWorkspaceKey)},
		"an org:admin login, workspace-level":         {data: firstParty(adminLogin, true), requests: []string{"v1/models?status=401"}, want: names(adminLogin) + useAWorkspaceCredential},
		"an org:admin login, organization-level":      {data: firstParty(adminLogin, true), requests: []string{"v1/organizations/me?status=403"}, want: names(adminLogin)},
		"a workspace key, organization-level, 401":    {data: firstParty(workspaceKey, false), requests: []string{"v1/organizations/workspaces?status=401"}, want: names(workspaceKey) + useAnOrganizationCredential},
		"a workspace key, organization-level, 403":    {data: firstParty(workspaceKey, false), requests: []string{"v1/organizations/workspaces/wrkspc_01a/members?status=403"}, want: names(workspaceKey) + useAnOrganizationCredential},
		"a workspace key, workspace-level, 401":       {data: firstParty(workspaceKey, false), requests: []string{"v1/agents?status=401"}, want: names(workspaceKey)},
		"a workspace key, workspace-level, 403":       {data: firstParty(workspaceKey, false), requests: []string{"v1/agents?status=403"}, want: names(workspaceKey)},
		"a login, organization-level":                 {data: firstParty(login, false), requests: []string{"v1/organizations/workspaces?status=403"}, want: names(login) + useAnOrganizationCredential},
		"a login, workspace-level":                    {data: firstParty(login, false), requests: []string{"v1/vaults?status=403"}, want: names(login)},

		"the Admin API's root":                       {data: firstParty(workspaceKey, false), requests: []string{"v1/organizations?status=403"}, want: names(workspaceKey) + useAnOrganizationCredential},
		"a path that only starts like the Admin API": {data: firstParty(workspaceKey, false), requests: []string{"v1/organizations_export?status=403"}, want: names(workspaceKey)},
		"a base_url with a path, organization-level": {data: firstParty(workspaceKey, false), prefix: "/proxy/anthropic", requests: []string{"v1/organizations/workspaces?status=403"}, want: names(workspaceKey) + useAnOrganizationCredential},
		"a base_url with a path, workspace-level":    {data: firstParty(adminKey, true), prefix: "/proxy/anthropic", requests: []string{"v1/agents?status=401"}, want: names(adminKey) + useAWorkspaceCredential},

		"400": {data: firstParty(adminKey, true), requests: []string{"v1/agents?status=400"}},
		"404": {data: firstParty(adminKey, true), requests: []string{"v1/agents?status=404"}},
		"409": {data: firstParty(adminKey, true), requests: []string{"v1/agents?status=409"}},
		"500": {data: firstParty(adminKey, true), requests: []string{"v1/agents?status=500"}},

		"another failure after a refusal":   {data: firstParty(adminKey, true), requests: []string{"v1/agents?status=401", "v1/agents?status=404"}},
		"no response after a refusal":       {data: firstParty(adminKey, true), requests: []string{"v1/agents?status=401", "down"}},
		"a refusal after a success":         {data: firstParty(adminKey, true), requests: []string{"v1/organizations/me?status=200", "v1/agents?status=401"}, want: names(adminKey) + useAWorkspaceCredential},
		"a refusal at each level":           {data: firstParty(workspaceKey, false), requests: []string{"v1/organizations/me?status=403", "v1/agents?status=403"}, want: names(workspaceKey)},
		"a token renewed after the refusal": {data: firstParty(adminLogin, true), requests: []string{"v1/organizations/me?status=403", "renew v1/oauth/token?status=200"}, want: names(adminLogin)},
		"a token refused after the refusal": {data: firstParty(adminLogin, true), requests: []string{"v1/organizations/me?status=403", "renew v1/oauth/token?status=401"}, want: names(adminLogin)},
		"only the token is refused":         {data: firstParty(adminLogin, true), requests: []string{"v1/oauth/token?status=401"}},

		"the AWS gateway":                   {data: &platform.ProviderData{Platform: platform.AWS, Credential: adminKey, OrganizationScoped: true}, requests: []string{"v1/agents?status=403"}},
		"the Google Cloud gateway":          {data: &platform.ProviderData{Platform: platform.GoogleCloud, Credential: adminKey, OrganizationScoped: true}, requests: []string{"v1/agents?status=403"}},
		"the organization check turned off": {data: firstParty("", false), requests: []string{"v1/organizations/workspaces?status=403"}},
		"a guard that was never configured": {requests: []string{"v1/agents?status=401"}},
	} {
		t.Run(name, func(t *testing.T) {
			client := watchedClient(api.URL + tc.prefix)
			var plain diag.Diagnostics
			got := readGuarded(t, tc.data, nil, func(ctx context.Context, diags *diag.Diagnostics) {
				var err error
				for _, request := range tc.requests {
					var ignored any
					if renewal, ok := strings.CutPrefix(request, "renew "); ok {
						// Whatever a renewal answers, the resource still reports its own error.
						_ = client.Post(ctx, renewal, nil, &ignored)
					} else if request == "down" {
						err = client.Get(ctx, "v1/agents", nil, &ignored, option.WithBaseURL(down.URL))
					} else {
						err = client.Get(ctx, request, nil, &ignored)
					}
				}
				plain = apierror.Explain(err, nil)
				diags.Append(plain...)
			})
			if len(plain) != 1 || len(got) != 1 {
				t.Fatalf("this test is about one error, got %v from %v", got, plain)
			}
			want := plain[0].Detail()
			if tc.want != "" {
				want += "\n\n" + tc.want
			}
			if got[0].Summary() != plain[0].Summary() || got[0].Severity() != diag.SeverityError || got[0].Detail() != want {
				t.Errorf("got  %s: %q\nwant %s: %q", got[0].Summary(), got[0].Detail(), plain[0].Summary(), want)
			}
		})
	}
}

func TestARefusalChangesOnlyTheErrorItCaused(t *testing.T) {
	api := statusAPI(t)
	client := watchedClient(api.URL)
	data := &platform.ProviderData{Platform: platform.FirstParty, Credential: adminKey, OrganizationScoped: true}
	hint := "\n\n" + names(adminKey) + useAWorkspaceCredential
	refuse := func(ctx context.Context) {
		var ignored any
		if err := client.Get(ctx, "v1/agents?status=401", nil, &ignored); err == nil {
			t.Fatal("the request was not refused")
		}
	}
	same := func(t *testing.T, got, want diag.Diagnostics) {
		t.Helper()
		if !got.Equal(want) {
			t.Errorf("got  %v\nwant %v", got, want)
		}
	}

	t.Run("the first error of several", func(t *testing.T) {
		same(t, readGuarded(t, data, nil, func(ctx context.Context, diags *diag.Diagnostics) {
			refuse(ctx)
			diags.AddWarning("a warning", "w")
			diags.AddError("first", "1")
			diags.AddError("second", "2")
		}), diag.Diagnostics{
			diag.NewWarningDiagnostic("a warning", "w"),
			diag.NewErrorDiagnostic("first", "1"+hint),
			diag.NewErrorDiagnostic("second", "2"),
		})
	})

	t.Run("not what was there before", func(t *testing.T) {
		earlier := diag.Diagnostics{diag.NewErrorDiagnostic("earlier", "e"), diag.NewWarningDiagnostic("earlier warning", "w")}
		same(t, readGuarded(t, data, earlier, func(ctx context.Context, diags *diag.Diagnostics) {
			refuse(ctx)
			diags.AddError("added", "a")
		}), diag.Diagnostics{
			diag.NewErrorDiagnostic("earlier", "e"),
			diag.NewWarningDiagnostic("earlier warning", "w"),
			diag.NewErrorDiagnostic("added", "a"+hint),
		})
	})

	t.Run("an earlier error alone", func(t *testing.T) {
		earlier := diag.Diagnostics{diag.NewErrorDiagnostic("earlier", "e")}
		same(t, readGuarded(t, data, earlier, func(ctx context.Context, _ *diag.Diagnostics) { refuse(ctx) }), earlier)
	})

	t.Run("no warning", func(t *testing.T) {
		same(t, readGuarded(t, data, nil, func(ctx context.Context, diags *diag.Diagnostics) {
			refuse(ctx)
			diags.AddWarning("a warning", "w")
		}), diag.Diagnostics{diag.NewWarningDiagnostic("a warning", "w")})
	})

	t.Run("an error keeps its attribute", func(t *testing.T) {
		same(t, readGuarded(t, data, nil, func(ctx context.Context, diags *diag.Diagnostics) {
			refuse(ctx)
			diags.AddAttributeError(path.Root("name"), "at an attribute", "a")
		}), diag.Diagnostics{diag.NewAttributeErrorDiagnostic(path.Root("name"), "at an attribute", "a"+hint)})
	})

	t.Run("an error with no request", func(t *testing.T) {
		same(t, readGuarded(t, data, nil, func(_ context.Context, diags *diag.Diagnostics) {
			diags.AddError("before any request", "b")
		}), diag.Diagnostics{diag.NewErrorDiagnostic("before any request", "b")})
	})

	t.Run("a refusal the data source got past", func(t *testing.T) {
		same(t, readGuarded(t, data, nil, func(ctx context.Context, diags *diag.Diagnostics) {
			refuse(ctx)
			var ignored any
			if err := client.Get(ctx, "v1/agents?status=200", nil, &ignored); err != nil {
				t.Fatal(err)
			}
			diags.AddError("a later failure", "l")
		}), diag.Diagnostics{diag.NewErrorDiagnostic("a later failure", "l")})
	})

	t.Run("a refusal of another call", func(t *testing.T) {
		readGuarded(t, data, nil, func(ctx context.Context, _ *diag.Diagnostics) { refuse(ctx) })
		same(t, readGuarded(t, data, nil, func(_ context.Context, diags *diag.Diagnostics) {
			diags.AddError("its own failure", "o")
		}), diag.Diagnostics{diag.NewErrorDiagnostic("its own failure", "o")})
	})

	t.Run("requests at the same time", func(t *testing.T) {
		same(t, readGuarded(t, data, nil, func(ctx context.Context, diags *diag.Diagnostics) {
			var wg sync.WaitGroup
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					var ignored any
					_ = client.Get(ctx, "v1/agents?status=401", nil, &ignored)
				}()
			}
			wg.Wait()
			diags.AddError("refused", "r")
		}), diag.Diagnostics{diag.NewErrorDiagnostic("refused", "r"+hint)})
	})
}

// refusedResource is refused whatever it does.
type refusedResource struct {
	toyResource
	client *anthropic.Client
	// request is a path with the status to answer.
	request string
}

func (r *refusedResource) refuse(ctx context.Context, diags *diag.Diagnostics) {
	var ignored any
	diags.Append(apierror.Explain(r.client.Get(ctx, r.request, nil, &ignored), nil)...)
}

func (r *refusedResource) Create(ctx context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	r.refuse(ctx, &resp.Diagnostics)
}

func (r *refusedResource) Read(ctx context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	r.refuse(ctx, &resp.Diagnostics)
}

func (r *refusedResource) Update(ctx context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.refuse(ctx, &resp.Diagnostics)
}

func (r *refusedResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.refuse(ctx, &resp.Diagnostics)
}

func (r *refusedResource) ImportState(ctx context.Context, _ resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.refuse(ctx, &resp.Diagnostics)
}

// guardRefused is a refusedResource behind a guard configured with an Admin API key.
func guardRefused(t *testing.T, suffix, request string, more ...option.RequestOption) resource.Resource {
	t.Helper()
	client := watchedClient(statusAPI(t).URL, more...)
	guarded := platform.GuardResource(func() resource.Resource {
		return &refusedResource{toyResource{suffix: suffix}, client, request}
	})()
	var configured resource.ConfigureResponse
	guarded.(resource.ResourceWithConfigure).Configure(context.Background(), resource.ConfigureRequest{
		ProviderData: &platform.ProviderData{Platform: platform.FirstParty, Credential: adminKey, OrganizationScoped: true},
	}, &configured)
	if configured.Diagnostics.HasError() {
		t.Fatal(configured.Diagnostics)
	}
	return guarded
}

// everyOperation runs each operation of a guarded resource.
func everyOperation(guarded resource.Resource) map[string]func() diag.Diagnostics {
	ctx := context.Background()
	return map[string]func() diag.Diagnostics{
		"create": func() diag.Diagnostics {
			var resp resource.CreateResponse
			guarded.Create(ctx, resource.CreateRequest{}, &resp)
			return resp.Diagnostics
		},
		"read": func() diag.Diagnostics {
			var resp resource.ReadResponse
			guarded.Read(ctx, resource.ReadRequest{}, &resp)
			return resp.Diagnostics
		},
		"update": func() diag.Diagnostics {
			var resp resource.UpdateResponse
			guarded.Update(ctx, resource.UpdateRequest{}, &resp)
			return resp.Diagnostics
		},
		"delete": func() diag.Diagnostics {
			var resp resource.DeleteResponse
			guarded.Delete(ctx, resource.DeleteRequest{}, &resp)
			return resp.Diagnostics
		},
		"import": func() diag.Diagnostics {
			var resp resource.ImportStateResponse
			guarded.(resource.ResourceWithImportState).ImportState(ctx, resource.ImportStateRequest{}, &resp)
			return resp.Diagnostics
		},
	}
}

func TestEveryOperationOnAResourceNamesTheCredential(t *testing.T) {
	for name, run := range everyOperation(guardRefused(t, "_beta_agent", "v1/agents?status=401")) {
		t.Run(name, func(t *testing.T) {
			got := run()
			if len(got) != 1 || got[0].Summary() != "Anthropic API error: 401 Unauthorized" {
				t.Fatalf("want the API's refusal alone, got %v", got)
			}
			if detail := got[0].Detail(); !strings.Contains(detail, "the API's own words") || !strings.HasSuffix(detail, "\n\n"+names(adminKey)+" It is an organization-level credential, and anthropic_beta_agent is workspace-level. Most workspace-level resources need an API key or `ant auth login` profile for their workspace. The resource's documentation lists any exceptions.") {
				t.Errorf("the error must keep the API's words and name the credential: %q", detail)
			}
		})
	}
}

// The guard explains a refusal and a wait separately, and an operation that met
// both must lose neither explanation.
func TestARefusalAfterAWaitOnARateLimitReportsBoth(t *testing.T) {
	const request = "v1/agents?status=401"
	check := func(t *testing.T, got diag.Diagnostics) {
		t.Helper()
		errs, warnings := got.Errors(), got.Warnings()
		if len(errs) != 1 || len(warnings) != 1 {
			t.Fatalf("want one error and one warning, got %v", got)
		}
		if detail := errs[0].Detail(); errs[0].Summary() != "Anthropic API error: 401 Unauthorized" || !strings.HasSuffix(detail, "\n\n"+names(adminKey)+useAWorkspaceCredential) {
			t.Errorf("the refusal must name the credential: %s: %q", errs[0].Summary(), detail)
		}
		if detail := warnings[0].Detail(); warnings[0].Summary() != "Waited on an API rate limit" || !strings.Contains(detail, "waited 47 seconds and tried again (1 retry).") {
			t.Errorf("the warning must explain the wait: %s: %q", warnings[0].Summary(), detail)
		}
	}
	for name, run := range everyOperation(guardRefused(t, "_beta_agents", request, rateLimitedFirst()...)) {
		t.Run(name, func(t *testing.T) { check(t, run()) })
	}
	t.Run("read data source", func(t *testing.T) {
		client := watchedClient(statusAPI(t).URL, rateLimitedFirst()...)
		data := &platform.ProviderData{Platform: platform.FirstParty, Credential: adminKey, OrganizationScoped: true}
		check(t, readGuarded(t, data, nil, func(ctx context.Context, diags *diag.Diagnostics) {
			var ignored any
			diags.Append(apierror.Explain(client.Get(ctx, request, nil, &ignored), nil)...)
		}))
	})
}

// The API refuses API keys and `ant auth login` logins for a tunnel, so the
// error must not tell everyone to use one of those.
func TestARefusalAllowsThatATypeNeedsAnotherKindOfCredential(t *testing.T) {
	var resp resource.CreateResponse
	guardRefused(t, "_beta_tunnel", "v1/tunnels?status=403").Create(context.Background(), resource.CreateRequest{}, &resp)
	got := resp.Diagnostics
	if len(got) != 1 || got[0].Summary() != "Anthropic API error: 403 Forbidden" {
		t.Fatalf("want the API's refusal alone, got %v", got)
	}
	detail := got[0].Detail()
	if !strings.HasSuffix(detail, "\n\n"+names(adminKey)+" It is an organization-level credential, and anthropic_beta_tunnel is workspace-level. Most workspace-level resources need an API key or `ant auth login` profile for their workspace. The resource's documentation lists any exceptions.") {
		t.Errorf("the error must say that a few types need another kind of credential: %q", detail)
	}
	if strings.Contains(detail, "Use credentials that act in the workspace instead") {
		t.Errorf("the error must not send a tunnel to credentials the API refuses for it: %q", detail)
	}
}
