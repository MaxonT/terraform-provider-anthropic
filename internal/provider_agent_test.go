// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// The anthropic_beta_agent resource the provider serves checks MCP wiring in the
// plan.
func TestProviderServesTheAgentResourceThatChecksMCPWiring(t *testing.T) {
	ctx := context.Background()
	for _, newResource := range internal.NewProvider("test")().Resources(ctx) {
		r := newResource()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "anthropic"}, &meta)
		if meta.TypeName != "anthropic_beta_agent" {
			continue
		}
		var schema resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &schema)

		// An agent that declares an MCP server and has no tools to use it.
		agentT := schema.Schema.Type().TerraformType(ctx).(tftypes.Object)
		agent := map[string]tftypes.Value{}
		for name, typ := range agentT.AttributeTypes {
			agent[name] = tftypes.NewValue(typ, nil)
		}
		serversT := agentT.AttributeTypes["mcp_servers"].(tftypes.List)
		serverT := serversT.ElementType.(tftypes.Object)
		agent["mcp_servers"] = tftypes.NewValue(serversT, []tftypes.Value{
			tftypes.NewValue(serverT, map[string]tftypes.Value{
				"url": tftypes.NewValue(serverT.AttributeTypes["url"], map[string]tftypes.Value{
					"name": tftypes.NewValue(tftypes.String, "docs"),
					"url":  tftypes.NewValue(tftypes.String, "https://mcp.example.com/docs"),
				}),
			}),
		})
		planned := tftypes.NewValue(agentT, agent)

		planner, ok := r.(resource.ResourceWithModifyPlan)
		if !ok {
			t.Fatal("the registered anthropic_beta_agent resource does not modify plans")
		}
		resp := resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: planned, Schema: schema.Schema}}
		planner.ModifyPlan(ctx, resource.ModifyPlanRequest{
			Config: tfsdk.Config{Raw: planned, Schema: schema.Schema},
			Plan:   tfsdk.Plan{Raw: planned, Schema: schema.Schema},
			State:  tfsdk.State{Raw: tftypes.NewValue(agentT, nil), Schema: schema.Schema},
		}, &resp)
		if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Summary() != "MCP server is not used by any MCP toolset" {
			t.Fatalf("planning an agent whose MCP server no toolset uses: want that one diagnostic, got %v", resp.Diagnostics)
		}
		return
	}
	t.Fatal("the provider registers no anthropic_beta_agent resource")
}
