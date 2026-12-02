// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Unit tests for the choice-object (discriminated union) wire mapping on
// the tools attribute. A choice object holds one pointer per variant; on
// the wire it is a single flat object discriminated by "type". These pin the
// four behaviours a naive implementation gets wrong.
package beta_agent

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
)

func mcpToolsModel(server string) BetaAgentToolsModel {
	return BetaAgentToolsModel{
		MCPToolset: &BetaAgentToolsModelMCPToolset{MCPServerName: types.StringValue(server)},
	}
}

// The chosen arm marshals to the flat wire object with its discriminator
// injected.
func TestUnionMarshal_injectsDiscriminator(t *testing.T) {
	data, err := apijson.Marshal(mcpToolsModel("docs"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got := string(data)
	for _, want := range []string{`"type":"mcp_toolset"`, `"mcp_server_name":"docs"`} {
		if !strings.Contains(got, want) {
			t.Errorf("marshalled %s; want it to contain %s", got, want)
		}
	}
}

// Switching arms leaves no same-variant prior state to diff against; the
// full arm body must still be sent, not just its discriminator.
func TestUnionMarshal_armSwitchSendsFullBody(t *testing.T) {
	prior := BetaAgentToolsModel{AgentToolset20260401: &BetaAgentToolsModelAgentToolset20260401{}}
	data, err := apijson.MarshalForUpdate(mcpToolsModel("docs"), prior)
	if err != nil {
		t.Fatalf("marshal for update: %v", err)
	}
	if got := string(data); !strings.Contains(got, `"mcp_server_name":"docs"`) {
		t.Errorf("arm switch dropped the body: %s", got)
	}
}

// With no arm set the union contributes nothing, so the parent omits the
// field rather than sending an explicit null.
func TestUnionMarshal_noArmEmitsNothing(t *testing.T) {
	data, err := apijson.Marshal(BetaAgentToolsModel{})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if len(data) != 0 {
		t.Errorf("no-arm union marshalled to %q; want empty (omitted)", string(data))
	}
}

// The wire object routes into the field named by its discriminator, and
// any previously-set sibling arm is cleared so an arm change never leaves
// two arms set.
func TestUnionUnmarshal_routesAndClearsSiblings(t *testing.T) {
	target := BetaAgentToolsModel{AgentToolset20260401: &BetaAgentToolsModelAgentToolset20260401{}}
	if err := apijson.Unmarshal([]byte(`{"type":"mcp_toolset","mcp_server_name":"docs"}`), &target); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if target.MCPToolset == nil {
		t.Fatal("mcp_toolset arm was not populated")
	}
	if got := target.MCPToolset.MCPServerName.ValueString(); got != "docs" {
		t.Errorf("mcp_server_name = %q; want %q", got, "docs")
	}
	if target.AgentToolset20260401 != nil {
		t.Error("stale agent_toolset arm survived an unmarshal into a different arm")
	}
}

// Decoding into a nil pointer must allocate rather than panic (the
// import/read path decodes into a nil model field).
func TestUnionUnmarshal_intoNilPointerAllocates(t *testing.T) {
	var target *BetaAgentToolsModel
	if err := apijson.Unmarshal([]byte(`{"type":"mcp_toolset","mcp_server_name":"docs"}`), &target); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if target == nil || target.MCPToolset == nil {
		t.Fatal("decoding into a nil target did not allocate the choice object")
	}
}
