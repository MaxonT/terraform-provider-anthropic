// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package orgguard

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	testOrg       = "11111111-1111-1111-1111-111111111111"
	testWorkspace = "wrkspc_01AAAAAAAAAAAAAAAAAAAAAA"
)

func TestResolveAcceptsOnlyTheUUID(t *testing.T) {
	for in, want := range map[string]string{
		testOrg:                                testOrg,
		"  " + testOrg + "\n":                  testOrg,
		"ABCDEF01-2345-6789-abcd-EF0123456789": "abcdef01-2345-6789-abcd-ef0123456789",
	} {
		got, err := Resolve(in)
		if err != nil || got != want {
			t.Errorf("Resolve(%q) = %q, %v; want %s", in, got, err, want)
		}
	}

	// An `org_…` id gets its own error, which quotes the value as typed and asks
	// for the UUID.
	for _, in := range []string{"org_0137EWfWxhwVEGTT5BcjfE2L", "org_02abc", "org_"} {
		got, err := Resolve(in)
		if err == nil {
			t.Errorf("Resolve(%q) = %q; want an error", in, got)
			continue
		}
		for _, want := range []string{`organization_id = "` + in + `"`, "isn't accepted", "Use the organization's UUID."} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Resolve(%q) error must contain %q, got %v", in, want, err)
			}
		}
	}

	// Any other value gets the general error, which offers only the UUID.
	for _, in := range []string{"acme", "ORG_0137EWfWxhwVEGTT5BcjfE2L", testOrg[1:], testOrg + "1", strings.ReplaceAll(testOrg, "-", "")} {
		_, err := Resolve(in)
		if err == nil || !strings.Contains(err.Error(), `organization_id = "`+in+`"`) || !strings.Contains(err.Error(), "expected an organization UUID") || strings.Contains(err.Error(), "org_") {
			t.Errorf("Resolve(%q) must fail with the general error, got %v", in, err)
		}
	}
}

func TestResolveHasNoEnvironmentFallback(t *testing.T) {
	// The pin lives in the configuration it protects; nothing ambient supplies it.
	t.Setenv("ANTHROPIC_ORGANIZATION_ID", testOrg)
	if _, err := Resolve(""); err == nil || !strings.Contains(err.Error(), "organization_id is required") {
		t.Fatalf("an empty organization_id must be an error regardless of environment, got %v", err)
	}
}

// api fakes the endpoint Lookup probes, answering for organization org.
func api(t *testing.T, org string) *anthropic.Client {
	t.Helper()
	return apiIn(t, org, "")
}

// apiIn is api for credentials that act in workspace (omitted when empty).
func apiIn(t *testing.T, org, workspace string) *anthropic.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		if r.URL.Path != "/v1/models" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if org == "" {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"boom"}}`))
			return
		}
		w.Header().Set(orgIDHeader, org)
		if workspace != "" {
			w.Header().Set(workspaceIDHeader, workspace)
		}
		_, _ = w.Write([]byte(`{"data":[],"has_more":false,"first_id":null,"last_id":null}`))
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"), option.WithMaxRetries(0))
	return &c
}

func TestVerify(t *testing.T) {
	ctx := context.Background()

	got, err := Verify(ctx, api(t, testOrg), testOrg, Token)
	if err != nil || got.ID != testOrg {
		t.Fatalf("Verify = %+v, %v", got, err)
	}

	// Credentials for another organization are refused, and the error names both.
	other := "22222222-2222-2222-2222-222222222222"
	_, err = Verify(ctx, api(t, other), testOrg, Token)
	if err == nil || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), testOrg) || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("mismatch must be refused with both ids named, got %v", err)
	}

	// An API failure is an error, never a pass.
	if _, err = Verify(ctx, api(t, ""), testOrg, Token); err == nil {
		t.Fatal("a failed identity lookup must not verify")
	}
}

// An id from the API that is not a UUID identifies no organization. The error is
// about the response: advice on what to write in organization_id has no place
// in it.
func TestVerifyIgnoresAnAPIValueThatIsNotAUUID(t *testing.T) {
	const notUUID = "org_0137EWfWxhwVEGTT5BcjfE2L"
	for name, tc := range map[string]struct {
		client *anthropic.Client
		kind   CredentialKind
	}{
		"models header":       {api(t, notUUID), Token},
		"organization header": {adminAPI(t, notUUID, true, nil), AdminKey},
		"organization body":   {adminAPI(t, notUUID, false, nil), AdminKey},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Verify(context.Background(), tc.client, testOrg, tc.kind)
			if err == nil {
				t.Fatalf("Verify = %+v; want an error", got)
			}
			if !strings.Contains(err.Error(), "the API response did not identify the organization") {
				t.Errorf("the error must say the response named no organization, got %v", err)
			}
			for _, hint := range []string{"organization_id", "Console", "ant auth status", notUUID} {
				if strings.Contains(err.Error(), hint) {
					t.Errorf("the error must not mention %q, got %v", hint, err)
				}
			}
		})
	}
}

// adminAPI fakes the API as an Admin API key for organization org sees it: the
// models probe rejects the key and only the organization endpoint answers.
// header says whether that answer carries the organization header or only the
// body; requests records every path requested.
func adminAPI(t *testing.T, org string, header bool, requests *[]string) *anthropic.Client {
	t.Helper()
	c := anthropic.NewClient(option.WithBaseURL(adminAPIServerWith(t, org, header, requests)), option.WithAPIKey("test-key"), option.WithMaxRetries(0))
	return &c
}

// adminAPIServer is adminAPI's server alone, for a client with another
// credential.
func adminAPIServer(t *testing.T, org string) string {
	t.Helper()
	return adminAPIServerWith(t, org, true, nil)
}

func adminAPIServerWith(t *testing.T, org string, header bool, requests *[]string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests != nil {
			*requests = append(*requests, r.URL.Path)
		}
		w.Header().Set("content-type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
		case "/v1/organizations/me":
			if org == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
				return
			}
			if header {
				w.Header().Set(orgIDHeader, org)
			}
			_, _ = w.Write([]byte(`{"id":"` + org + `","name":"Acme","type":"organization"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestVerifyOrganizationScopedCredentials(t *testing.T) {
	ctx := context.Background()

	// A credential the probe rejects but the Admin API accepts is verified
	// through that API, from the header or else the body, and acts in no
	// workspace.
	for _, header := range []bool{true, false} {
		var requests []string
		got, err := Verify(ctx, adminAPI(t, testOrg, header, &requests), testOrg, APIKey)
		if err != nil || got.ID != testOrg || !got.OrganizationScoped || got.WorkspaceID != "" {
			t.Fatalf("Verify (header %v) = %+v, %v", header, got, err)
		}
		if strings.Join(requests, " ") != "/v1/models /v1/organizations/me" {
			t.Fatalf("expected the models probe and then the organization probe, got %v", requests)
		}
	}

	// The pin still applies: another organization's Admin API key is refused.
	other := "22222222-2222-2222-2222-222222222222"
	if _, err := Verify(ctx, adminAPI(t, other, true, nil), testOrg, APIKey); err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("mismatch must be refused, got %v", err)
	}

	// When neither API accepts the credential, the probe's error is reported.
	_, err := Verify(ctx, adminAPI(t, "", true, nil), testOrg, APIKey)
	if err == nil || !strings.Contains(err.Error(), "invalid x-api-key") {
		t.Fatalf("a credential no API accepts must not verify, got %v", err)
	}

	// A server error on the probe is reported as is; the Admin API is not asked.
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.Path)
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"boom"}}`))
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))
	if _, err := Verify(ctx, &c, testOrg, Token); err == nil {
		t.Fatal("a failed identity lookup must not verify")
	}
	if strings.Join(requests, " ") != "/v1/models" {
		t.Fatalf("a server error must not fall through to the organization probe, got %v", requests)
	}

	// An organization-level credential cannot satisfy a workspace pin, and the
	// error says so instead of reporting a missing header.
	err = CheckWorkspace(Identity{ID: testOrg, OrganizationScoped: true}, testWorkspace)
	if err == nil || !strings.Contains(err.Error(), "cannot be combined with workspace_id") || !strings.Contains(err.Error(), testWorkspace) {
		t.Fatalf("an organization-level credential must not verify a workspace pin, got %v", err)
	}
}

// The probe rejects a valid organization-level credential too, so when the
// organization endpoint then fails for another reason, that failure is the one
// reported: the user must not be told a working credential was refused.
func TestVerifyReportsTheOrganizationEndpointsOwnFailure(t *testing.T) {
	for meStatus, want := range map[int]int{
		http.StatusInternalServerError: http.StatusInternalServerError,
		http.StatusTooManyRequests:     http.StatusTooManyRequests,
		// Both refuse the credential: the probe's refusal stands.
		http.StatusForbidden: http.StatusUnauthorized,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("content-type", "application/json")
			status := meStatus
			if r.URL.Path == "/v1/models" {
				status = http.StatusUnauthorized
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"boom"}}`))
		}))
		t.Cleanup(srv.Close)
		c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))
		_, err := Verify(context.Background(), &c, testOrg, APIKey)
		var apiErr *anthropic.Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != want {
			t.Errorf("organization endpoint answering %d: want the error with status %d, got %v", meStatus, want, err)
		}
	}

	// So is an answer that accepts the credential but names no organization.
	_, err := Verify(context.Background(), adminAPI(t, "acme", false, nil), testOrg, APIKey)
	if want := "could not verify which organization the credentials belong to: the API response did not identify the organization"; err == nil || err.Error() != want {
		t.Errorf("want %q, got %v", want, err)
	}
}

// The Admin API accepts both an Admin API key and an `org:admin` token, but
// only the key is refused for service accounts and federation, so Verify is
// told which one it has and messages name it.
func TestOrganizationScopedCredentialKind(t *testing.T) {
	ctx := context.Background()
	key, err := Verify(ctx, adminAPI(t, testOrg, true, nil), testOrg, APIKey)
	if err != nil || !key.AdminAPIKey || key.Credential() != "an Admin API key" {
		t.Fatalf("an API key must be recorded as an Admin API key, got %+v, %v", key, err)
	}

	// Without environment defaults, so an exported credential cannot reach the fake.
	token := anthropic.NewClient(option.WithoutEnvironmentDefaults(), option.WithBaseURL(adminAPIServer(t, testOrg)), option.WithAuthToken("tok-org-admin"), option.WithMaxRetries(0))
	login, err := Verify(ctx, &token, testOrg, Token)
	if err != nil || !login.OrganizationScoped || login.AdminAPIKey {
		t.Fatalf("a bearer token accepted only by the Admin API must be organization-scoped and not a key, got %+v, %v", login, err)
	}
	err = CheckWorkspace(login, testWorkspace)
	if err == nil || strings.Contains(err.Error(), "Admin API key") || !strings.Contains(err.Error(), "org:admin") {
		t.Fatalf("the workspace pin error must name the token, not an Admin API key, got %v", err)
	}
}

func TestKeyKind(t *testing.T) {
	for key, want := range map[string]CredentialKind{
		"sk-ant-admin01-test":  AdminKey,
		"sk-ant-admin":         AdminKey,
		"sk-ant-api03-test":    APIKey,
		"an-admin-api-key":     APIKey,
		" sk-ant-admin01-test": APIKey,
		"SK-ANT-ADMIN01-test":  APIKey,
		"":                     APIKey,
	} {
		if got := KeyKind(key); got != want {
			t.Errorf("KeyKind(%q) = %v, want %v", key, got, want)
		}
	}
}

// The probe is sure to reject a key that says it is an Admin API key, so only
// the organization endpoint is asked.
func TestAdminKeySkipsTheProbe(t *testing.T) {
	ctx := context.Background()

	for _, header := range []bool{true, false} {
		var requests []string
		got, err := Verify(ctx, adminAPI(t, testOrg, header, &requests), testOrg, AdminKey)
		if err != nil || got.ID != testOrg || !got.OrganizationScoped || !got.AdminAPIKey || got.NoWorkspaceKey || got.WorkspaceID != "" {
			t.Fatalf("Verify (header %v) = %+v, %v", header, got, err)
		}
		if strings.Join(requests, " ") != "/v1/organizations/me" {
			t.Fatalf("expected the organization probe alone, got %v", requests)
		}
	}

	// The pin still applies.
	other := "22222222-2222-2222-2222-222222222222"
	if _, err := Verify(ctx, adminAPI(t, other, true, nil), testOrg, AdminKey); err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("mismatch must be refused, got %v", err)
	}

	// A rejected key reports the organization endpoint's error, and the probe is
	// not tried instead.
	var requests []string
	_, err := Verify(ctx, noWorkspaceKeyAPI(t, testOrg, http.StatusForbidden, &requests), testOrg, AdminKey)
	if err == nil || !strings.Contains(err.Error(), "could not verify which organization the credentials belong to") || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("a rejected key must report the organization endpoint's error, got %v", err)
	}
	if strings.Join(requests, " ") != "/v1/organizations/me" {
		t.Fatalf("expected the organization probe alone, got %v", requests)
	}
}

// noWorkspaceKeyAPI fakes the API as a personal or service account key that isn't
// scoped to a workspace sees it: the models probe refuses it with the
// documented 400 and the organization endpoint answers with meStatus.
func noWorkspaceKeyAPI(t *testing.T, org string, meStatus int, requests *[]string) *anthropic.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r.URL.Path)
		w.Header().Set("content-type", "application/json")
		if r.URL.Path == "/v1/models" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"This API key is not scoped to a workspace, so this request must include the anthropic-workspace-id header with the ID of the workspace to use. Add the header, or use an API key that is scoped to a workspace."}}`))
			return
		}
		if meStatus != http.StatusOK {
			w.WriteHeader(meStatus)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"permission_error","message":"refused"}}`))
			return
		}
		w.Header().Set(orgIDHeader, org)
		_, _ = w.Write([]byte(`{"id":"` + org + `","name":"Acme","type":"organization"}`))
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"), option.WithMaxRetries(0))
	return &c
}

func TestVerifyKeyNotScopedToAWorkspace(t *testing.T) {
	ctx := context.Background()

	// The organization endpoint names the key's organization.
	var requests []string
	got, err := Verify(ctx, noWorkspaceKeyAPI(t, testOrg, http.StatusOK, &requests), testOrg, APIKey)
	if err != nil || got.ID != testOrg || !got.OrganizationScoped || !got.NoWorkspaceKey || got.AdminAPIKey || got.WorkspaceID != "" {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
	if strings.Join(requests, " ") != "/v1/models /v1/organizations/me" {
		t.Fatalf("expected the models probe and then the organization probe, got %v", requests)
	}

	// It is not an Admin API key, and a workspace pin can't be checked against it.
	err = CheckWorkspace(got, testWorkspace)
	if err == nil || strings.Contains(err.Error(), "Admin API key") || !strings.Contains(err.Error(), "isn't scoped to a workspace") || !strings.Contains(err.Error(), testWorkspace) {
		t.Fatalf("the workspace pin error must describe the key, got %v", err)
	}

	// The pin still applies: another organization's key is refused.
	other := "22222222-2222-2222-2222-222222222222"
	if _, err := Verify(ctx, noWorkspaceKeyAPI(t, other, http.StatusOK, &requests), testOrg, APIKey); err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("mismatch must be refused, got %v", err)
	}

	// When the organization endpoint refuses the key too, its error is reported:
	// the probe's refusal was expected, and its advice to add a header doesn't apply.
	_, err = Verify(ctx, noWorkspaceKeyAPI(t, testOrg, http.StatusForbidden, &requests), testOrg, APIKey)
	if err == nil || !strings.Contains(err.Error(), "refused") || strings.Contains(err.Error(), noWorkspaceKeyRefusal) {
		t.Fatalf("a key no API accepts must not verify, and the error must be the organization endpoint's, got %v", err)
	}
}

// The organization endpoint accepts a workspace's keys too, so any other 400 on
// the probe must not go there and be read as a key with no workspace.
func TestVerifyDoesNotGoPastOther400s(t *testing.T) {
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.Path)
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"anthropic-workspace-id header must be a valid workspace ID."}}`))
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))
	if _, err := Verify(context.Background(), &c, testOrg, APIKey); err == nil || !strings.Contains(err.Error(), "valid workspace ID") {
		t.Fatalf("another 400 must be reported, got %v", err)
	}
	if strings.Join(requests, " ") != "/v1/models" {
		t.Fatalf("another 400 must not fall through to the organization probe, got %v", requests)
	}
}

// refusal is one endpoint's answer in refusingAPI: a status, and the identity
// headers it carries (each omitted when empty).
type refusal struct {
	status         int
	org, workspace string
	message        string // "refused by the …" when empty
}

// refusingAPI fakes the API as a token sees it when its scopes don't allow the
// models probe: the probe answers with probe, the organization endpoint with me.
func refusingAPI(t *testing.T, probe, me refusal, requests *[]string) *anthropic.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests != nil {
			*requests = append(*requests, r.URL.Path)
		}
		answer, name := me, "organization endpoint"
		if r.URL.Path == "/v1/models" {
			answer, name = probe, "probe"
		}
		w.Header().Set("content-type", "application/json")
		if answer.org != "" {
			w.Header().Set(orgIDHeader, answer.org)
		}
		if answer.workspace != "" {
			w.Header().Set(workspaceIDHeader, answer.workspace)
		}
		w.WriteHeader(answer.status)
		if answer.status == http.StatusOK {
			_, _ = w.Write([]byte(`{"id":"` + answer.org + `","name":"Acme","type":"organization"}`))
			return
		}
		if answer.message == "" {
			answer.message = "refused by the " + name
		}
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"error","message":"` + answer.message + `"}}`))
	}))
	t.Cleanup(srv.Close)
	// Without environment defaults, so an exported credential cannot reach the fake.
	c := anthropic.NewClient(option.WithoutEnvironmentDefaults(), option.WithBaseURL(srv.URL), option.WithAuthToken("tok"), option.WithMaxRetries(0))
	return &c
}

// verifyToken is Verify for refusingAPI's token.
func verifyToken(client *anthropic.Client, want string) (Identity, error) {
	return Verify(context.Background(), client, want, Token)
}

// A token can be allowed neither request and still manage resources, as one
// with only `workspace:manage_tunnels` is. The probe's 403 names its
// organization and workspace, and the pins are checked against those.
func TestVerifyTokenRefusedByBothRequests(t *testing.T) {
	named := refusal{status: http.StatusForbidden, org: testOrg, workspace: testWorkspace}
	refused := refusal{status: http.StatusForbidden}

	var requests []string
	got, err := verifyToken(refusingAPI(t, named, refused, &requests), testOrg)
	if err != nil || got != (Identity{ID: testOrg, WorkspaceID: testWorkspace}) {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
	if strings.Join(requests, " ") != "/v1/models /v1/organizations/me" {
		t.Fatalf("the organization endpoint must be asked before the 403 is read, got %v", requests)
	}
	if err := CheckWorkspace(got, testWorkspace); err != nil {
		t.Fatalf("matching workspace: %v", err)
	}

	// Both pins still apply.
	other := "22222222-2222-2222-2222-222222222222"
	_, err = verifyToken(refusingAPI(t, named, refused, nil), other)
	if err == nil || !strings.Contains(err.Error(), "belong to organization "+testOrg) || !strings.Contains(err.Error(), "organization_id = "+other) || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("mismatch must be refused with both ids named, got %v", err)
	}
	otherWorkspace := "wrkspc_01BBBBBBBBBBBBBBBBBBBBBB"
	err = CheckWorkspace(got, otherWorkspace)
	if err == nil || !strings.Contains(err.Error(), "act in workspace "+testWorkspace) || !strings.Contains(err.Error(), "workspace_id = "+otherWorkspace) {
		t.Fatalf("another workspace must be refused with both ids named, got %v", err)
	}

	// A 403 that names only the organization verifies that and no workspace.
	got, err = verifyToken(refusingAPI(t, refusal{status: http.StatusForbidden, org: testOrg}, refused, nil), testOrg)
	if err != nil || got != (Identity{ID: testOrg}) {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
	if err := CheckWorkspace(got, testWorkspace); err == nil || !strings.Contains(err.Error(), "did not identify a workspace") {
		t.Fatalf("a 403 that names no workspace must not verify a workspace pin, got %v", err)
	}
}

// An `org:admin` token acts on the whole organization, and the 403 it gets from
// the probe names the workspace it is tied to.
func TestVerifyPrefersTheOrganizationEndpointToTheProbeRefusal(t *testing.T) {
	probe := refusal{status: http.StatusForbidden, org: testOrg, workspace: testWorkspace}
	got, err := verifyToken(refusingAPI(t, probe, refusal{status: http.StatusOK, org: testOrg}, nil), testOrg)
	if err != nil || got != (Identity{ID: testOrg, WorkspaceID: testWorkspace, OrganizationScoped: true}) {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
}

// Scopes apply only to tokens, so a key that both requests refuse is refused
// for some other reason, and the run says so before it plans anything.
func TestVerifyReadsNoRefusalOfAnAPIKey(t *testing.T) {
	probe := refusal{status: http.StatusForbidden, org: testOrg, workspace: testWorkspace}
	got, err := Verify(context.Background(), refusingAPI(t, probe, refusal{status: http.StatusForbidden}, nil), testOrg, APIKey)
	if err == nil || got != (Identity{}) || !strings.Contains(err.Error(), "could not verify which organization the credentials belong to: ") || !strings.Contains(err.Error(), "refused by the probe") {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
}

func TestVerifyReadsNoOtherRefusal(t *testing.T) {
	for name, tc := range map[string]struct {
		probe, me refusal
		want      string
	}{
		"a 403 that names no organization": {
			refusal{status: http.StatusForbidden, workspace: testWorkspace},
			refusal{status: http.StatusForbidden},
			"refused by the probe",
		},
		"a 403 with a malformed organization id": {
			refusal{status: http.StatusForbidden, org: "acme", workspace: testWorkspace},
			refusal{status: http.StatusForbidden},
			"refused by the probe",
		},
		"a 401": {
			refusal{status: http.StatusUnauthorized, org: testOrg, workspace: testWorkspace},
			refusal{status: http.StatusUnauthorized},
			"refused by the probe",
		},
		"a 404": {
			refusal{status: http.StatusNotFound, org: testOrg, workspace: testWorkspace},
			refusal{status: http.StatusNotFound},
			"refused by the probe",
		},
		"the 400 for no workspace": {
			refusal{status: http.StatusBadRequest, org: testOrg, workspace: testWorkspace, message: noWorkspaceKeyRefusal},
			refusal{status: http.StatusForbidden},
			"refused by the organization endpoint",
		},
		// The organization endpoint hasn't said the token is not `org:admin`.
		// Either request's error will do.
		"a 403 when the organization endpoint fails": {
			refusal{status: http.StatusForbidden, org: testOrg, workspace: testWorkspace},
			refusal{status: http.StatusInternalServerError},
			"refused by the ",
		},
		// Only the probe's headers are read, never the organization endpoint's.
		"an organization endpoint 403 that names the organization": {
			refusal{status: http.StatusForbidden},
			refusal{status: http.StatusForbidden, org: testOrg},
			"refused by the probe",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := verifyToken(refusingAPI(t, tc.probe, tc.me, nil), testOrg)
			if err == nil || got != (Identity{}) {
				t.Fatalf("Verify = %+v, %v", got, err)
			}
			if !strings.HasPrefix(err.Error(), "could not verify which organization the credentials belong to: ") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("the error must be today's (%s), got %v", tc.want, err)
			}
		})
	}
}

func TestResolveWorkspace(t *testing.T) {
	for _, in := range []string{testWorkspace, "  " + testWorkspace + "\n", "wrkspc_01AAAAAAAAAA_AAAAAAAAAAA"} {
		if got, err := ResolveWorkspace(in); err != nil || got != strings.TrimSpace(in) {
			t.Errorf("ResolveWorkspace(%q) = %q, %v", in, got, err)
		}
	}
	// A set workspace_id must be a workspace id: an empty string, an
	// organization id or a case-folded id is refused, not read as "unset".
	for _, bad := range []string{"", "acme", "wrkspc_", "wrkspc_01AA!AAA", testOrg, "org_0137EWfWxhwVEGTT5BcjfE2L", "WRKSPC_01AAAAAAAAAAAAAAAAAAAAAA"} {
		if _, err := ResolveWorkspace(bad); err == nil {
			t.Errorf("ResolveWorkspace(%q) should fail", bad)
		}
	}
}

func TestCheckWorkspace(t *testing.T) {
	ctx := context.Background()

	// The probe that verifies the organization also reports the workspace.
	got, err := Verify(ctx, apiIn(t, testOrg, testWorkspace), testOrg, Token)
	if err != nil || got.WorkspaceID != testWorkspace {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
	if err := CheckWorkspace(got, testWorkspace); err != nil {
		t.Fatalf("matching workspace: %v", err)
	}

	// Another workspace of the same organization is refused, and the error
	// names both. Ids are compared exactly: a case-folded id is another one.
	other := "wrkspc_01BBBBBBBBBBBBBBBBBBBBBB"
	err = CheckWorkspace(got, other)
	if err == nil || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), testWorkspace) || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("mismatch must be refused with both ids named, got %v", err)
	}
	if err := CheckWorkspace(got, strings.ToLower(testWorkspace)); err == nil {
		t.Fatal("workspace ids must be compared exactly")
	}

	// A response that names no workspace, or a malformed one, never verifies a
	// workspace pin (the organization check itself still passes).
	for _, header := range []string{"", "not-a-workspace"} {
		got, err := Verify(ctx, apiIn(t, testOrg, header), testOrg, Token)
		if err != nil || got.WorkspaceID != "" {
			t.Fatalf("Verify with workspace header %q = %+v, %v", header, got, err)
		}
		if err := CheckWorkspace(got, testWorkspace); err == nil || !strings.Contains(err.Error(), "did not identify a workspace") {
			t.Fatalf("a response with workspace header %q must not verify a workspace pin, got %v", header, err)
		}
	}
}

func TestUncheckedTurnsTheCheckOff(t *testing.T) {
	// The sentinel resolves as itself and is not an id.
	if got, err := Resolve("unchecked"); err != nil || got != Unchecked {
		t.Errorf("Resolve(%q) = %q, %v; want %q", "unchecked", got, err, Unchecked)
	}
	// Any other spelling of it is refused, and the error quotes it as written.
	for _, in := range []string{"UNCHECKED", "Unchecked", " unchecked ", "\tunchecked", "unchecked\n"} {
		if got, err := Resolve(in); err == nil || !strings.Contains(err.Error(), strconv.Quote(in)) {
			t.Errorf("Resolve(%q) = %q, %v; want an error that quotes the value as written", in, got, err)
		}
	}
	// A typo near it is still an error, and the error names the sentinel.
	if _, err := Resolve("uncheck"); err == nil || !strings.Contains(err.Error(), Unchecked) {
		t.Errorf("Resolve(\"uncheck\") should fail and mention %q, got %v", Unchecked, err)
	}

	// Verify makes no request at all and reports the check as off.
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))
	got, err := Verify(context.Background(), &c, Unchecked, Token)
	if err != nil || got.ID != Unchecked || got.String() != Unchecked {
		t.Fatalf("Verify(Unchecked) = %+v, %v; want the sentinel back with no lookup", got, err)
	}
	if requests != 0 {
		t.Errorf("Verify(Unchecked) sent %d request(s); it must send none", requests)
	}
}
