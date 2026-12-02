// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package deletionprotection_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault_credential"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const api = "https://api.example.test"

// network stands where the network does, and records what would have left.
type network struct{ sent []string }

func (n *network) RoundTrip(r *http.Request) (*http.Response, error) {
	n.sent = append(n.sent, r.Method+" "+r.URL.String())
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{}`)),
		Request:    r,
	}, nil
}

func (n *network) client() *anthropic.Client {
	client := anthropic.NewClient(
		option.WithBaseURL(api),
		option.WithAPIKey("test-key"),
		option.WithMaxRetries(0),
		option.WithHTTPClient(&http.Client{Transport: n}),
	)
	return &client
}

// idRefused reports whether diags are one error, which blames the id.
func idRefused(diags []*tfprotov6.Diagnostic) bool {
	if len(diags) != 1 || find(diags, failed, "Request to the Anthropic API failed") == nil {
		return false
	}
	// The detail is wrapped to a width.
	detail := strings.Join(strings.Fields(diags[0].Detail), " ")
	return regexp.MustCompile(`dot segment|starts with ";"|missing required \w*id parameter`).MatchString(detail)
}

// texts makes diags readable in a failure.
func texts(diags []*tfprotov6.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		out = append(out, d.Severity.String()+": "+d.Summary+": "+d.Detail)
	}
	return out
}

// planAndApply is one step of terraform apply.
func (h *harness) planAndApply(prior, config tftypes.Value) (tftypes.Value, []*tfprotov6.Diagnostic) {
	h.t.Helper()
	plan := h.plan(prior, config)
	failOn(h.t, "plan", plan.diags)
	return h.apply(prior, plan, config)
}

// deletion_protection guards a resource against its own plan and its own
// Delete, so it counts on every other resource's requests going where that
// resource's code says, whatever its ids hold.
//
// An id goes into a request's path by the rule that all the Anthropic SDKs
// follow, and these are the cases of the tests that they share. The id is
// percent-encoded, so that it stays one segment of the path. It is refused,
// before anything is sent, only where encoding does not help: a dot segment
// names another path even when it is encoded, an empty one leaves the path of
// another endpoint, and some servers drop what follows a ";" before they look
// for either. The provider gets the rule from the Go SDK. This resource's id is
// an argument, so any value can reach it.
func TestAnIDIsOneSegmentOfThePathOrIsNotSent(t *testing.T) {
	const one = api + "/v1/organizations/claude_tag/slack_workspaces/"

	// The segment that is sent, or none where the id is refused.
	for id, segment := range map[string]string{
		"slws_01":                             "slws_01",
		"path/with/slashes":                   "path%2Fwith%2Fslashes",
		"../secrets":                          "..%2Fsecrets",
		"//example.com/":                      "%2F%2Fexample.com%2F",
		"https://example.com/":                "https:%2F%2Fexample.com%2F",
		`a\b`:                                 "a%5Cb",
		"%2e%2e":                              "%252e%252e",
		"item with spaces+symbols&more%stuff": "item%20with%20spaces+symbols&more%25stuff",
		"what?":                               "what%3F",
		"item#123":                            "item%23123",
		"a[0]":                                "a%5B0%5D",
		"café-123":                            "caf%C3%A9-123",
		"card:123":                            "card:123",
		"a;b":                                 "a;b",
		"!$'()*,=":                            "!$'()*,=",
		"...":                                 "...",
		"..":                                  "",
		".":                                   "",
		"..;x":                                "",
		".;x":                                 "",
		";x":                                  "",
		"":                                    "",
	} {
		t.Run(fmt.Sprintf("%q", id), func(t *testing.T) {
			wire := &network{}
			h := newHarness(t, beta_claude_tag_slack_workspace.NewResource, wire.client())
			quoted, err := json.Marshal(id)
			if err != nil {
				t.Fatal(err)
			}
			config := h.object(`{"id":` + string(quoted) + `,"settings":{}}`)
			changed := h.object(`{"id":` + string(quoted) + `,"settings":{"enabled":true}}`)

			for _, op := range []struct {
				name, method string
				run          func() (tftypes.Value, []*tfprotov6.Diagnostic)
			}{
				{"create", http.MethodPost, func() (tftypes.Value, []*tfprotov6.Diagnostic) { return h.planAndApply(h.null(), config) }},
				{"read", http.MethodGet, func() (tftypes.Value, []*tfprotov6.Diagnostic) { return h.read(config) }},
				{"update", http.MethodPost, func() (tftypes.Value, []*tfprotov6.Diagnostic) { return h.planAndApply(config, changed) }},
				{"import", http.MethodGet, func() (tftypes.Value, []*tfprotov6.Diagnostic) { return h.importState(url.PathEscape(id)) }},
			} {
				wire.sent = nil
				_, diags := op.run()
				if segment != "" {
					failOn(t, op.name, diags)
					if want := []string{op.method + " " + one + segment}; !slices.Equal(wire.sent, want) {
						t.Errorf("%s sent %q, want %q", op.name, wire.sent, want)
					}
					continue
				}
				if len(wire.sent) != 0 {
					t.Errorf("%s sent %q, want nothing", op.name, wire.sent)
				}
				if !idRefused(diags) {
					t.Errorf("%s: want one error, which blames the id: %q", op.name, texts(diags))
				}
			}
		})
	}
}

// A refusal is an error and nothing else. A create that was not sent made
// nothing, so nothing warns that it may have. A state that holds such an id
// stays as it is: a refusal does not show that the object is gone, and to drop
// it or to call it destroyed on a wrong guess would lose track of a live object.
func TestARefusedIDChangesNothing(t *testing.T) {
	const rest = `"display_name":"one","auth":{"static_bearer":{"token_wo_version":1,"mcp_server_url":"https://mcp.example.com/sse"`

	for _, ids := range []struct {
		vault, credential string
		sent              string // by a read and a delete, or none where an id is refused
	}{
		{"vlt/01", "vcrd/01", api + "/v1/vaults/vlt%2F01/credentials/vcrd%2F01"},
		{"..", "vcrd_01", ""},
		{"vlt_01", "..", ""},
	} {
		t.Run(ids.vault+" "+ids.credential, func(t *testing.T) {
			wire := &network{}
			h := newHarness(t, beta_vault_credential.NewResource, wire.client())
			state := h.object(`{"id":"` + ids.credential + `","vault_id":"` + ids.vault + `",` + rest + `}}}`)

			if ids.sent != "" {
				_, diags := h.read(state)
				failOn(t, "read", diags)
				_, diags = h.planAndApply(state, h.null())
				failOn(t, "delete", diags)
				if want := []string{"GET " + ids.sent, "DELETE " + ids.sent}; !slices.Equal(wire.sent, want) {
					t.Errorf("sent %q, want %q", wire.sent, want)
				}
				return
			}

			if ids.vault == ".." {
				config := h.object(`{"vault_id":"` + ids.vault + `",` + rest + `,"token_wo":"t"}}}`)
				if created, diags := h.planAndApply(h.null(), config); !idRefused(diags) || !created.IsNull() {
					t.Errorf("create: state %v with %q, want no state and one error", created, texts(diags))
				}
			}
			if read, diags := h.read(state); !idRefused(diags) || !read.Equal(state) {
				t.Errorf("read: state %v with %q, want the same state and one error", read, texts(diags))
			}
			if destroyed, diags := h.planAndApply(state, h.null()); !idRefused(diags) || !destroyed.Equal(state) {
				t.Errorf("delete: state %v with %q, want the same state and one error", destroyed, texts(diags))
			}
			if len(wire.sent) != 0 {
				t.Errorf("sent %q, want nothing", wire.sent)
			}
		})
	}
}
