// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential_test

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
)

// Turning on one location must mean the same on an existing credential as on a
// new one: the other location is off.
func TestALocationLeftOutOfInjectionLocationIsOff(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to string
		action   string
		holds    string
	}{
		{"header only, added later", `null`, `{"header": true}`, "update", "header=true body=false"},
		{"body only, added later", `null`, `{"body": true}`, "update", "header=false body=true"},
		{"body removed", `{"header": true, "body": true}`, `{"header": true}`, "update", "header=true body=false"},
		{"header swapped for body", `{"header": true}`, `{"body": true}`, "update", "header=false body=true"},
		{"header only from the start", `{"header": true}`, `{"header": true}`, "no-op", "header=true body=false"},
		{"both, added later", `null`, `{"header": true, "body": true}`, "no-op", "header=true body=true"},
		{"body turned off later", `null`, `{"body": false}`, "update", "header=true body=false"},
		{"header turned off later", `null`, `{"header": false}`, "update", "header=false body=true"},
		{"empty, added later", `null`, `{}`, "no-op", "header=true body=true"},
		{"never set", `null`, `null`, "no-op", "header=true body=true"},
		{"the object removed", `{"header": true}`, `null`, "no-op", "header=true body=false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &injectionAPI{}
			h := newHarness(t, api)
			h.apply(environmentVariable(tc.from))

			if got := h.apply(environmentVariable(tc.to)); got != tc.action {
				t.Errorf("the change planned %q, want %q", got, tc.action)
			}
			if got := api.holds(); got != tc.holds {
				t.Errorf("the API holds %q, want %q", got, tc.holds)
			}
			if got := h.apply(environmentVariable(tc.to)); got != "no-op" {
				t.Errorf("the plan after the apply is %q, want it empty", got)
			}
		})
	}
}

// Terraform plans again during the apply, once it knows every value, and fails
// if a value that the first plan showed as known is another one by then. What a
// location left out ends up as depends on the other location, so it can't be
// known before the other is.
func TestALocationIsNotKnownWhileTheOtherIsNot(t *testing.T) {
	location := tftypes.NewAttributePath().WithAttributeName("auth").WithAttributeName("environment_variable").WithAttributeName("injection_location")
	unknown := tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)
	for _, prior := range []struct {
		name, config string
		holds        map[string]tftypes.Value
	}{
		{"new", ``, map[string]tftypes.Value{"header": unknown, "body": unknown}},
		{"both on", `null`, map[string]tftypes.Value{"header": tftypes.NewValue(tftypes.Bool, true), "body": tftypes.NewValue(tftypes.Bool, true)}},
		{"header on", `{"header": true}`, map[string]tftypes.Value{"header": tftypes.NewValue(tftypes.Bool, true), "body": tftypes.NewValue(tftypes.Bool, false)}},
		{"body on", `{"body": true}`, map[string]tftypes.Value{"header": tftypes.NewValue(tftypes.Bool, false), "body": tftypes.NewValue(tftypes.Bool, true)}},
	} {
		for leftOut, other := range map[string]string{"header": "body", "body": "header"} {
			for _, final := range []struct {
				name     string
				resolved any
				want     tftypes.Value
			}{
				{"true", true, tftypes.NewValue(tftypes.Bool, false)},
				{"false", false, prior.holds[leftOut]},
				{"null", nil, prior.holds[leftOut]},
			} {
				t.Run(fmt.Sprintf("%s, %s turns out %s", prior.name, other, final.name), func(t *testing.T) {
					h := newHarness(t, &injectionAPI{})
					if prior.config != "" {
						h.apply(environmentVariable(prior.config))
					}
					plan := func(value any) tftypes.Value {
						planned, _ := h.plan(h.with(h.config(environmentVariable(`{}`)), location.WithAttributeName(other), value))
						return planned
					}

					first, last := plan(tftypes.UnknownValue), plan(final.resolved)
					if got := h.at(first, location.WithAttributeName(leftOut)); got.IsKnown() {
						t.Errorf("the first plan has %s = %s, want it unknown", leftOut, got)
					}
					if got := h.at(last, location.WithAttributeName(leftOut)); !got.Equal(final.want) {
						t.Errorf("the final plan has %s = %s, want %s", leftOut, got, final.want)
					}
					h.keepsWhatWasKnown(first, last)
				})
			}
		}
	}
}

// Nothing is planned for the locations of an object that isn't known yet.
func TestInjectionLocationInsideAnUnknownObject(t *testing.T) {
	auth := tftypes.NewAttributePath().WithAttributeName("auth")
	for _, prior := range []string{``, `null`, `{"header": true}`} {
		for _, unknown := range []*tftypes.AttributePath{
			auth,
			auth.WithAttributeName("environment_variable"),
			auth.WithAttributeName("environment_variable").WithAttributeName("injection_location"),
		} {
			for _, final := range []string{`null`, `{}`, `{"header": true}`, `{"body": true}`, `{"header": false}`} {
				t.Run(fmt.Sprintf("from %q, %s turns out to hold %s", prior, unknown, final), func(t *testing.T) {
					h := newHarness(t, &injectionAPI{})
					if prior != "" {
						h.apply(environmentVariable(prior))
					}
					first, _ := h.plan(h.with(h.config(environmentVariable(`null`)), unknown, tftypes.UnknownValue))
					if got := h.at(first, unknown); got.IsKnown() {
						t.Errorf("the first plan has %s = %s, want it unknown", unknown, got)
					}
					last, _ := h.plan(h.config(environmentVariable(final)))
					h.keepsWhatWasKnown(first, last)
				})
			}
		}
	}
}

// with is a configuration with the value at one path replaced, for an unknown
// value, which JSON can't spell.
func (h *harness) with(config tftypes.Value, at *tftypes.AttributePath, value any) tftypes.Value {
	h.t.Helper()
	config, err := tftypes.Transform(config, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if p.Equal(at) {
			return tftypes.NewValue(v.Type(), value), nil
		}
		return v, nil
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return config
}

func (h *harness) at(root tftypes.Value, p *tftypes.AttributePath) tftypes.Value {
	h.t.Helper()
	found, _, err := tftypes.WalkAttributePath(root, p)
	if err != nil {
		h.t.Fatalf("%s: %v", p, err)
	}
	return found.(tftypes.Value)
}

// keepsWhatWasKnown is the check Terraform makes on the plan of the apply: it
// may fill in what the first plan left unknown, and change nothing else.
func (h *harness) keepsWhatWasKnown(first, last tftypes.Value) {
	h.t.Helper()
	filledIn, err := tftypes.Transform(last, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if was, _, err := tftypes.WalkAttributePath(first, p); err == nil && !was.(tftypes.Value).IsKnown() {
			return was.(tftypes.Value), nil
		}
		return v, nil
	})
	if err != nil {
		h.t.Fatal(err)
	}
	diffs, err := first.Diff(filledIn)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, d := range diffs {
		h.t.Errorf("inconsistent final plan: %s was %s and is now %s", d.Path, d.Value1, d.Value2)
	}
}

// environmentVariable is the configuration of an environment_variable
// credential, as JSON, with the given injection_location.
func environmentVariable(location string) string {
	return fmt.Sprintf(`{
		"vault_id": "vlt_1",
		"auth": {"environment_variable": {
			"secret_name": "TOKEN", "secret_value_wo": "secret", "networking": {"unrestricted": {}},
			"injection_location": %s
		}}
	}`, location)
}

// injectionAPI stands in for one environment_variable credential.
type injectionAPI struct {
	mu           sync.Mutex
	header, body bool
}

func (api *injectionAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	if r.Method == http.MethodPost {
		body, _ := io.ReadAll(r.Body)
		sent := gjson.GetBytes(body, "auth.injection_location")
		if r.URL.Path == collection {
			// A create without the object turns both on, and with it, both off.
			api.header, api.body = !sent.Exists(), !sent.Exists()
		}
		if v := sent.Get("header"); v.Exists() {
			api.header = v.Bool()
		}
		if v := sent.Get("body"); v.Exists() {
			api.body = v.Bool()
		}
	}
	w.Header().Set("content-type", "application/json")
	_, _ = fmt.Fprintf(w, `{
		"type": "vault_credential", "id": "vcrd_1", "vault_id": "vlt_1", "display_name": null, "metadata": {},
		"auth": {
			"type": "environment_variable", "secret_name": "TOKEN", "networking": {"type": "unrestricted"},
			"injection_location": {"header": %t, "body": %t}
		},
		"created_at": "2026-11-01T00:00:00Z", "updated_at": "2026-11-01T00:00:00Z", "archived_at": null
	}`, api.header, api.body)
}

func (api *injectionAPI) holds() string {
	api.mu.Lock()
	defer api.mu.Unlock()
	return fmt.Sprintf("header=%t body=%t", api.header, api.body)
}
