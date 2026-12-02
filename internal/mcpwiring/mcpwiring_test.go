// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package mcpwiring_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/mcpwiring"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_agent"
)

// The values below are built from the resources' real schemas, so a schema
// that moves the names these checks read fails the tests instead of quietly
// switching the checks off.

// agentKind is a resource that checks its MCP wiring.
type agentKind struct {
	new    func() resource.Resource
	schema func(context.Context) schema.Schema
	// serverKind is the kind of MCP server the tests declare.
	serverKind string
}

func eachKind(t *testing.T, test func(t *testing.T, k agentKind)) {
	for name, k := range map[string]agentKind{
		"anthropic_beta_agent":         {beta_agent.NewResource, beta_agent.ResourceSchema, "url"},
		"anthropic_beta_bedrock_agent": {beta_bedrock_agent.NewResource, beta_bedrock_agent.ResourceSchema, "aws_agentcore_gateway"},
	} {
		t.Run(name, func(t *testing.T) { test(t, k) })
	}
}

func (k agentKind) agentType() tftypes.Object {
	ctx := context.Background()
	return k.schema(ctx).Type().TerraformType(ctx).(tftypes.Object)
}

// object builds a value of an object type: every attribute null except those
// given.
func object(t *testing.T, typ tftypes.Type, attrs map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	objT, ok := typ.(tftypes.Object)
	if !ok {
		t.Fatalf("%s is not an object type", typ)
	}
	full := map[string]tftypes.Value{}
	for name, at := range objT.AttributeTypes {
		full[name] = tftypes.NewValue(at, nil)
	}
	for name, v := range attrs {
		if _, ok := objT.AttributeTypes[name]; !ok {
			t.Fatalf("the schema has no attribute %q here", name)
		}
		full[name] = v
	}
	return tftypes.NewValue(objT, full)
}

// entry is one item of `mcp_servers` or of `tools` in a test: by default an
// MCP server, or an MCP toolset, with a known name.
type entry struct {
	name string
	is   int
}

const (
	named         = iota
	unknownName   // the name is not known yet
	nullName      // the name is left out
	unknownObject // the item's server, or its `mcp_toolset`, is not known yet
	unknownItem   // the whole item is not known yet
	otherTool     // a tool that is not an MCP toolset
)

// list is the `mcp_servers` or `tools` attribute in a test: unknown, or null
// (nil items), or the items given.
type list struct {
	unknown bool
	items   []entry
}

func of(names ...string) list {
	l := list{items: []entry{}}
	for _, n := range names {
		l.items = append(l.items, entry{name: n, is: named})
	}
	return l
}

func (l list) and(is int) list {
	return list{items: append(slices.Clone(l.items), entry{is: is})}
}

func (l list) with(names ...string) list {
	return list{items: append(slices.Clone(l.items), of(names...).items...)}
}

func str(e entry) tftypes.Value {
	switch e.is {
	case unknownName:
		return tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	case nullName:
		return tftypes.NewValue(tftypes.String, nil)
	}
	return tftypes.NewValue(tftypes.String, e.name)
}

func listValue(listT tftypes.Type, l list, item func(tftypes.Object, entry) tftypes.Value) tftypes.Value {
	if l.unknown {
		return tftypes.NewValue(listT, tftypes.UnknownValue)
	}
	if l.items == nil {
		return tftypes.NewValue(listT, nil)
	}
	itemT := listT.(tftypes.List).ElementType.(tftypes.Object)
	values := []tftypes.Value{}
	for _, e := range l.items {
		if e.is == unknownItem {
			values = append(values, tftypes.NewValue(itemT, tftypes.UnknownValue))
			continue
		}
		values = append(values, item(itemT, e))
	}
	return tftypes.NewValue(listT, values)
}

func (k agentKind) serversValue(t *testing.T, l list) tftypes.Value {
	t.Helper()
	return listValue(k.agentType().AttributeTypes["mcp_servers"], l, func(itemT tftypes.Object, e entry) tftypes.Value {
		serverT := itemT.AttributeTypes[k.serverKind]
		if e.is == unknownObject {
			return object(t, itemT, map[string]tftypes.Value{k.serverKind: tftypes.NewValue(serverT, tftypes.UnknownValue)})
		}
		return object(t, itemT, map[string]tftypes.Value{k.serverKind: object(t, serverT, map[string]tftypes.Value{"name": str(e)})})
	})
}

func (k agentKind) toolsValue(t *testing.T, l list) tftypes.Value {
	t.Helper()
	return listValue(k.agentType().AttributeTypes["tools"], l, func(itemT tftypes.Object, e entry) tftypes.Value {
		toolsetT := itemT.AttributeTypes["mcp_toolset"].(tftypes.Object)
		switch e.is {
		case otherTool:
			return object(t, itemT, map[string]tftypes.Value{
				"agent_toolset_20260401": object(t, itemT.AttributeTypes["agent_toolset_20260401"], nil),
			})
		case unknownObject:
			return object(t, itemT, map[string]tftypes.Value{"mcp_toolset": tftypes.NewValue(toolsetT, tftypes.UnknownValue)})
		}
		// What the toolset leaves to the server is unknown in a plan.
		return object(t, itemT, map[string]tftypes.Value{"mcp_toolset": object(t, toolsetT, map[string]tftypes.Value{
			"mcp_server_name": str(e),
			"configs":         tftypes.NewValue(toolsetT.AttributeTypes["configs"], tftypes.UnknownValue),
			"default_config":  tftypes.NewValue(toolsetT.AttributeTypes["default_config"], tftypes.UnknownValue),
		})})
	})
}

func (k agentKind) agentValue(t *testing.T, servers, tools list, more map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	attrs := map[string]tftypes.Value{
		"name":        tftypes.NewValue(tftypes.String, "support"),
		"mcp_servers": k.serversValue(t, servers),
		"tools":       k.toolsValue(t, tools),
	}
	for name, v := range more {
		attrs[name] = v
	}
	return object(t, k.agentType(), attrs)
}

// reported renders each diagnostic as "<attribute path>: <summary>", and
// fails on one that is not at an attribute.
func reported(t *testing.T, diags diag.Diagnostics) []string {
	t.Helper()
	got := []string{}
	for _, d := range diags {
		at, ok := d.(diag.DiagnosticWithPath)
		if !ok {
			t.Fatalf("want only diagnostics at an attribute, got %v", d)
		}
		got = append(got, at.Path().String()+": "+d.Summary())
	}
	return got
}

const (
	undeclared = ": MCP toolset names an undeclared MCP server"
	unused     = ": MCP server is not used by any MCP toolset"
)

func TestCheckMCPWiring(t *testing.T) { eachKind(t, testCheckMCPWiring) }

func testCheckMCPWiring(t *testing.T, k agentKind) {
	var null list
	unknown := list{unknown: true}

	cases := map[string]struct {
		servers, tools list
		want           []string
	}{
		// Wired correctly, or not using MCP at all.
		"no servers and no tools":             {null, null, nil},
		"no servers and only other tools":     {null, of().and(otherTool), nil},
		"empty lists":                         {of(), of(), nil},
		"each server has its toolset":         {of("docs", "search"), of("search", "docs").and(otherTool), nil},
		"two toolsets on one server":          {of("docs"), of("docs", "docs"), nil},
		"the server list repeats a used name": {of("docs", "docs"), of("docs"), nil},

		// A toolset names a server that is not declared.
		"toolset names an undeclared server":   {of("docs"), of("docs", "tickets"), []string{"tools[1]" + undeclared}},
		"several toolsets name undeclared":     {of("docs"), of("wiki", "docs", "tickets"), []string{"tools[0]" + undeclared, "tools[2]" + undeclared}},
		"toolset with mcp_servers left out":    {null, of("docs"), []string{"tools[0]" + undeclared}},
		"toolset with an empty mcp_servers":    {of(), of("docs"), []string{"tools[0]" + undeclared}},
		"toolset index counts the other tools": {of("docs"), of().and(otherTool).with("tickets", "docs"), []string{"tools[1]" + undeclared}},

		// A declared server that no toolset names.
		"server without a toolset":       {of("docs", "search"), of("docs"), []string{"mcp_servers[1]" + unused}},
		"several servers without":        {of("wiki", "docs", "search"), of("docs"), []string{"mcp_servers[0]" + unused, "mcp_servers[2]" + unused}},
		"server with tools left out":     {of("docs"), null, []string{"mcp_servers[0]" + unused}},
		"server with an empty tools":     {of("docs"), of(), []string{"mcp_servers[0]" + unused}},
		"server with only other tools":   {of("docs"), of().and(otherTool), []string{"mcp_servers[0]" + unused}},
		"a misspelling is both mistakes": {of("docs"), of("dcos"), []string{"tools[0]" + undeclared, "mcp_servers[0]" + unused}},
		"names are compared exactly":     {of("Docs", "my_server"), of("docs", "my.server"), []string{"tools[0]" + undeclared, "tools[1]" + undeclared, "mcp_servers[0]" + unused, "mcp_servers[1]" + unused}},

		// An unknown server name may be the one a toolset asks for, so no
		// toolset is called undeclared; servers are still checked against the
		// toolsets, which are all known.
		"unknown server name, toolset may match it": {of("docs").and(unknownName), of("docs", "tickets"), nil},
		"unknown server name, another unused":       {of("docs").and(unknownName), of("tickets"), []string{"mcp_servers[0]" + unused}},
		"unknown server object":                     {of("docs").and(unknownObject), of("docs", "tickets"), nil},
		"unknown server item":                       {of("docs").and(unknownItem), of("docs", "tickets"), nil},
		"unknown mcp_servers":                       {unknown, of("docs"), nil},

		// An unknown toolset may be the one that uses a server, so no server
		// is called unused; toolsets are still checked against the servers,
		// which are all known.
		"unknown toolset name, may use the server": {of("docs", "search"), of("docs").and(unknownName), nil},
		"unknown toolset name, another undeclared": {of("docs"), of("tickets").and(unknownName), []string{"tools[0]" + undeclared}},
		"unknown mcp_toolset object":               {of("docs", "search"), of("docs").and(unknownObject), nil},
		"unknown tool item":                        {of("docs", "search"), of("docs").and(unknownItem), nil},
		"unknown tools":                            {of("docs"), unknown, nil},

		"unknown on both sides": {of("docs").and(unknownName), of("tickets").and(unknownName), nil},
		"both lists unknown":    {unknown, unknown, nil},

		// A name left out is the schema's error to report; the name meant
		// may be the one the other side has.
		"server name left out":  {of().and(nullName), of("docs"), nil},
		"toolset name left out": {of("docs"), of().and(nullName), nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := reported(t, mcpwiring.Check(k.agentValue(t, c.servers, c.tools, nil)))
			if !slices.Equal(got, c.want) {
				t.Errorf("reported:\n got  %q\n want %q", got, c.want)
			}
		})
	}
}

// Each message names the one stray server and says how to fix it. It does not
// list the other servers the agent declares or uses.
func TestCheckMCPWiringNamesOnlyTheStrayServer(t *testing.T) {
	eachKind(t, testCheckMCPWiringNamesOnlyTheStrayServer)
}

func testCheckMCPWiringNamesOnlyTheStrayServer(t *testing.T, k agentKind) {
	diags := mcpwiring.Check(k.agentValue(t, of("docs", "search"), of("search", "tickets"), nil))
	if len(diags) != 2 {
		t.Fatalf("want one diagnostic for the toolset and one for the server, got %v", diags)
	}
	for i, c := range []struct {
		says  []string
		omits []string // the other server names in the agent
	}{
		{
			says:  []string{`mcp_servers declares no server named exactly "tickets"`},
			omits: []string{"docs", "search"},
		},
		{
			says:  []string{`No mcp_toolset in tools uses a server named exactly "docs"`, `mcp_toolset = { mcp_server_name = "docs" }`},
			omits: []string{"search", "tickets"},
		},
	} {
		detail := diags[i].Detail()
		for _, text := range c.says {
			if !strings.Contains(detail, text) {
				t.Errorf("diagnostic %d should say %q, got:\n%s", i, text, detail)
			}
		}
		for _, name := range c.omits {
			if strings.Contains(detail, name) {
				t.Errorf("diagnostic %d should not name the server %q, got:\n%s", i, name, detail)
			}
		}
	}
}

// A value this check cannot read is none of its business: it reports nothing
// rather than fail a plan over a shape it does not know.
func TestCheckMCPWiringIgnoresWhatItCannotRead(t *testing.T) {
	eachKind(t, testCheckMCPWiringIgnoresWhatItCannotRead)
}

func testCheckMCPWiringIgnoresWhatItCannotRead(t *testing.T, k agentKind) {
	for name, v := range map[string]tftypes.Value{
		"unknown agent": tftypes.NewValue(k.agentType(), tftypes.UnknownValue),
		"null agent":    tftypes.NewValue(k.agentType(), nil),
		"not an agent":  tftypes.NewValue(tftypes.String, "agent"),
		"no such lists": tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"name": tftypes.String}}, map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "support")}),
	} {
		if diags := mcpwiring.Check(v); len(diags) != 0 {
			t.Errorf("%s: want no diagnostics, got %v", name, diags)
		}
	}
}

// No agent has two kinds of MCP server today, so this one is made up. A server's
// name counts whichever kind holds it.
func TestCheckMCPWiringReadsEveryKindOfServer(t *testing.T) {
	kindT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"name": tftypes.String}}
	serverT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"url": kindT, "gateway": kindT}}
	toolsetT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"mcp_server_name": tftypes.String}}
	toolT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"mcp_toolset": toolsetT}}
	agentT := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"mcp_servers": tftypes.List{ElementType: serverT},
		"tools":       tftypes.List{ElementType: toolT},
	}}
	type kinds = map[string]tftypes.Value
	named := func(name string) tftypes.Value {
		return object(t, kindT, kinds{"name": tftypes.NewValue(tftypes.String, name)})
	}
	notKnown := tftypes.NewValue(kindT, tftypes.UnknownValue)
	docs := object(t, serverT, kinds{"url": named("docs")})
	search := object(t, serverT, kinds{"gateway": named("search")})

	for name, c := range map[string]struct {
		servers []tftypes.Value
		tools   []string
		want    []string
	}{
		"each kind is used":       {[]tftypes.Value{docs, search}, []string{"search", "docs"}, nil},
		"neither kind is used":    {[]tftypes.Value{docs, search}, nil, []string{"mcp_servers[0]" + unused, "mcp_servers[1]" + unused}},
		"a toolset names neither": {[]tftypes.Value{docs, search}, []string{"docs", "search", "tickets"}, []string{"tools[2]" + undeclared}},

		// Which name such a server has is not known, so it may be the one a
		// toolset asks for. The servers beside it are still checked.
		"a server of no kind":              {[]tftypes.Value{object(t, serverT, nil), search}, []string{"tickets"}, []string{"mcp_servers[1]" + unused}},
		"a server of two kinds":            {[]tftypes.Value{object(t, serverT, kinds{"url": named("docs"), "gateway": named("wiki")}), search}, []string{"tickets"}, []string{"mcp_servers[1]" + unused}},
		"a kind that is not known":         {[]tftypes.Value{object(t, serverT, kinds{"gateway": notKnown}), docs}, []string{"tickets"}, []string{"mcp_servers[1]" + unused}},
		"one kind known, the other not":    {[]tftypes.Value{object(t, serverT, kinds{"url": named("docs"), "gateway": notKnown})}, []string{"tickets"}, nil},
		"one kind not known, the other is": {[]tftypes.Value{object(t, serverT, kinds{"url": notKnown, "gateway": named("docs")})}, []string{"tickets"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			tools := []tftypes.Value{}
			for _, uses := range c.tools {
				tools = append(tools, object(t, toolT, map[string]tftypes.Value{
					"mcp_toolset": object(t, toolsetT, map[string]tftypes.Value{"mcp_server_name": tftypes.NewValue(tftypes.String, uses)}),
				}))
			}
			got := reported(t, mcpwiring.Check(object(t, agentT, map[string]tftypes.Value{
				"mcp_servers": tftypes.NewValue(agentT.AttributeTypes["mcp_servers"], c.servers),
				"tools":       tftypes.NewValue(agentT.AttributeTypes["tools"], tools),
			})))
			if !slices.Equal(got, c.want) {
				t.Errorf("reported:\n got  %q\n want %q", got, c.want)
			}
		})
	}
}

func (k agentKind) plan(t *testing.T, config, state, planned tftypes.Value) *resource.ModifyPlanResponse {
	t.Helper()
	ctx := context.Background()
	schema := k.schema(ctx)
	resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: planned, Schema: schema}}
	k.new().(resource.ResourceWithModifyPlan).ModifyPlan(ctx, resource.ModifyPlanRequest{
		Config: tfsdk.Config{Raw: config, Schema: schema},
		Plan:   tfsdk.Plan{Raw: planned, Schema: schema},
		State:  tfsdk.State{Raw: state, Schema: schema},
	}, resp)
	return resp
}

// The check runs where the apply would send the agent to the API, and nowhere
// else.
func TestPlanChecksMCPWiringOnlyWhenTheAgentIsWritten(t *testing.T) {
	eachKind(t, testPlanChecksMCPWiringOnlyWhenTheAgentIsWritten)
}

func testPlanChecksMCPWiringOnlyWhenTheAgentIsWritten(t *testing.T, k agentKind) {
	absent := tftypes.NewValue(k.agentType(), nil)
	stored := map[string]tftypes.Value{
		"id":      tftypes.NewValue(tftypes.String, "agent_1"),
		"version": tftypes.NewValue(tftypes.Number, 3),
	}
	wired := k.agentValue(t, of("docs"), of("docs"), stored)
	miswired := k.agentValue(t, of("docs", "search"), of("docs"), stored)

	// Create.
	if got := reported(t, k.plan(t, miswired, absent, miswired).Diagnostics); !slices.Equal(got, []string{"mcp_servers[1]" + unused}) {
		t.Errorf("creating a miswired agent: got %q", got)
	}
	if diags := k.plan(t, wired, absent, wired).Diagnostics; len(diags) != 0 {
		t.Errorf("creating a wired agent: got %v", diags)
	}

	// Update: the check does not take the place of the plan's other
	// modifications, such as replanning version.
	resp := k.plan(t, miswired, wired, miswired)
	if got := reported(t, resp.Diagnostics); !slices.Equal(got, []string{"mcp_servers[1]" + unused}) {
		t.Errorf("updating to a miswired agent: got %q", got)
	}
	version, _, err := tftypes.WalkAttributePath(resp.Plan.Raw, tftypes.NewAttributePath().WithAttributeName("version"))
	if err != nil || version.(tftypes.Value).IsKnown() {
		t.Errorf("an update must replan version, got %v (%v)", version, err)
	}

	// The planned values are what the apply sends, so they are what is
	// checked: with ignore_changes the configuration can differ from them.
	if diags := k.plan(t, miswired, miswired, wired).Diagnostics; len(diags) != 0 {
		t.Errorf("a wired plan from a miswired configuration: got %v", diags)
	}
	if got := reported(t, k.plan(t, wired, wired, miswired).Diagnostics); !slices.Equal(got, []string{"mcp_servers[1]" + unused}) {
		t.Errorf("a miswired plan from a wired configuration: got %q", got)
	}

	// Nothing changes, so nothing is sent: an agent that is already stored
	// this way must not start failing every plan.
	if diags := k.plan(t, miswired, miswired, miswired).Diagnostics; len(diags) != 0 {
		t.Errorf("an unchanged agent: got %v", diags)
	}
}

// The plan Terraform asks for when it destroys an agent has no planned agent,
// only the stored one. Nothing is reported for it, however the stored agent
// is wired. (This is that one request. `terraform destroy` also plans the
// configuration as written before it, like any other run.) The stored agents
// have deletion protection off, or that would refuse the plan.
func TestPlanWithNoPlannedAgentIsNotChecked(t *testing.T) {
	eachKind(t, testPlanWithNoPlannedAgentIsNotChecked)
}

func testPlanWithNoPlannedAgentIsNotChecked(t *testing.T, k agentKind) {
	absent := tftypes.NewValue(k.agentType(), nil)
	unprotected := map[string]tftypes.Value{"deletion_protection": tftypes.NewValue(tftypes.Bool, false)}
	for name, stored := range map[string]tftypes.Value{
		"wired":                k.agentValue(t, of("docs"), of("docs"), unprotected),
		"server without a use": k.agentValue(t, of("docs", "search"), of("docs"), unprotected),
		"toolset without one":  k.agentValue(t, of("docs"), of("docs", "tickets"), unprotected),
	} {
		if diags := k.plan(t, absent, stored, absent).Diagnostics; len(diags) != 0 {
			t.Errorf("no planned agent, an agent stored %s: want no diagnostics, got %v", name, diags)
		}
	}
}

// A miswired agent is reported with warnings: the plan still stands.
func TestMCPWiringIsReportedAsWarnings(t *testing.T) { eachKind(t, testMCPWiringIsReportedAsWarnings) }

func testMCPWiringIsReportedAsWarnings(t *testing.T, k agentKind) {
	misspelled := k.agentValue(t, of("docs"), of("dcos"), nil)
	diags := mcpwiring.Check(misspelled)
	if len(diags) != 2 || diags.WarningsCount() != 2 {
		t.Fatalf("want two warnings for a misspelled server name, got %v", diags)
	}
	resp := k.plan(t, misspelled, tftypes.NewValue(k.agentType(), nil), misspelled)
	if resp.Diagnostics.HasError() || resp.Diagnostics.WarningsCount() != 2 {
		t.Errorf("planning the agent: want two warnings and no error, got %v", resp.Diagnostics)
	}
}
