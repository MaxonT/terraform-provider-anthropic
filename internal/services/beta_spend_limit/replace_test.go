// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_spend_limit_test

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_spend_limit"
)

// The API keeps one limit per scope and period, and `set` creates that limit or
// changes its amount. So a new scope or period must replace the resource: sent
// as an update it would make a second limit and leave the first one in place.
func TestAChangedScopeOrPeriodReplacesTheLimit(t *testing.T) {
	const state = `{"id": "spl_1", "amount": "50000", "period": "weekly", "scope": {"user": {"user_id": "user_a"}}}`
	for _, tc := range []struct {
		name    string
		config  string
		replace []string
	}{
		{"nothing", `{"amount": "50000", "period": "weekly", "scope": {"user": {"user_id": "user_a"}}}`, nil},
		{"amount", `{"amount": "60000", "period": "weekly", "scope": {"user": {"user_id": "user_a"}}}`, nil},
		{"period", `{"amount": "50000", "period": "daily", "scope": {"user": {"user_id": "user_a"}}}`, []string{`AttributeName("period")`}},
		{"period left out", `{"amount": "50000", "scope": {"user": {"user_id": "user_a"}}}`, nil},
		{"period left out, amount", `{"amount": "60000", "scope": {"user": {"user_id": "user_a"}}}`, nil},
		{"user", `{"amount": "50000", "period": "weekly", "scope": {"user": {"user_id": "user_b"}}}`, []string{`AttributeName("scope")`}},
		{"scope type", `{"amount": "50000", "period": "weekly", "scope": {"organization": {}}}`, []string{`AttributeName("scope")`}},
		{"scope and period", `{"amount": "50000", "period": "daily", "scope": {"organization": {}}}`, []string{`AttributeName("period")`, `AttributeName("scope")`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := newPlanner(t).replacedBy(state, tc.config); !slices.Equal(got, tc.replace) {
				t.Errorf("the plan replaces the limit because of %q, want %q", got, tc.replace)
			}
		})
	}
}

// planner drives the resource through the plugin framework's protocol server,
// as Terraform does, so that the schema's plan modifiers run. It needs no
// Terraform binary and sends no request. It is the planning part of the harness
// in internal/deletionprotection, whose test package can't be imported.
type planner struct {
	t      *testing.T
	server tfprotov6.ProviderServer
	typ    tftypes.Type
	// computed names the attributes that keep their prior value when the
	// configuration leaves them out.
	computed map[string]bool
}

const typeName = "anthropic_beta_spend_limit"

func newPlanner(t *testing.T) *planner {
	t.Helper()
	ctx := context.Background()
	schema := beta_spend_limit.ResourceSchema(ctx)
	p := &planner{
		t:        t,
		server:   providerserver.NewProtocol6(spendLimitOnly{})(),
		typ:      schema.Type().TerraformType(ctx),
		computed: map[string]bool{},
	}
	for name, attribute := range schema.Attributes {
		p.computed[name] = attribute.IsComputed()
	}
	return p
}

// spendLimitOnly is a provider that serves the spend limit alone.
type spendLimitOnly struct{}

func (spendLimitOnly) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "anthropic"
}

func (spendLimitOnly) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (spendLimitOnly) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (spendLimitOnly) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{beta_spend_limit.NewResource}
}

func (spendLimitOnly) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// replacedBy plans the change from state to config, both written as JSON, and
// returns the sorted paths of the attributes that require a replacement.
func (p *planner) replacedBy(state, config string) []string {
	p.t.Helper()
	prior, configured := p.object(state), p.object(config)
	resp, err := p.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         typeName,
		PriorState:       p.dynamic(prior),
		ProposedNewState: p.dynamic(p.proposedNew(prior, configured)),
		Config:           p.dynamic(configured),
	})
	if err != nil {
		p.t.Fatalf("plan: %v", err)
	}
	p.failOn("plan", resp.Diagnostics)
	var paths []string
	for _, path := range resp.RequiresReplace {
		paths = append(paths, path.String())
	}
	slices.Sort(paths)
	return paths
}

// object decodes JSON the way the framework decodes a state file. Attributes
// that the JSON leaves out are null.
func (p *planner) object(src string) tftypes.Value {
	p.t.Helper()
	resp, err := p.server.UpgradeResourceState(context.Background(), &tfprotov6.UpgradeResourceStateRequest{
		TypeName: typeName,
		RawState: &tfprotov6.RawState{JSON: []byte(src)},
	})
	if err != nil {
		p.t.Fatalf("object %s: %v", src, err)
	}
	p.failOn("object "+src, resp.Diagnostics)
	v, err := resp.UpgradedState.Unmarshal(p.typ)
	if err != nil {
		p.t.Fatalf("decode value: %v", err)
	}
	return v
}

// proposedNew merges the prior state and the configuration the way Terraform
// does before it asks a provider to plan: a configured value wins, and a
// computed attribute that the configuration leaves out keeps its prior value.
// Only top-level attributes are computed here, so it doesn't look inside scope.
func (p *planner) proposedNew(prior, config tftypes.Value) tftypes.Value {
	p.t.Helper()
	var before, configured map[string]tftypes.Value
	if err := prior.As(&before); err != nil {
		p.t.Fatal(err)
	}
	if err := config.As(&configured); err != nil {
		p.t.Fatal(err)
	}
	proposed := make(map[string]tftypes.Value, len(configured))
	for name, value := range configured {
		if value.IsNull() && p.computed[name] {
			value = before[name]
		}
		proposed[name] = value
	}
	return tftypes.NewValue(p.typ, proposed)
}

func (p *planner) dynamic(v tftypes.Value) *tfprotov6.DynamicValue {
	p.t.Helper()
	dv, err := tfprotov6.NewDynamicValue(p.typ, v)
	if err != nil {
		p.t.Fatalf("encode value: %v", err)
	}
	return &dv
}

func (p *planner) failOn(doing string, diags []*tfprotov6.Diagnostic) {
	p.t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			p.t.Fatalf("%s: %s: %s", doing, d.Summary, d.Detail)
		}
	}
}
