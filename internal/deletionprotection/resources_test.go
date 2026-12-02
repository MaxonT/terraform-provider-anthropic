// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package deletionprotection_test

import (
	"cmp"
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/deletionprotection"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_memory_store"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_channel"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_environment"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_memory_store"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_skill"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_tunnel"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_issuer"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_rule"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/service_account"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/skill"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	failed    = tfprotov6.DiagnosticSeverityError
	warned    = tfprotov6.DiagnosticSeverityWarning
	attribute = "deletion_protection"

	// recovery must stay word for word in both refusals to destroy: the
	// provider cannot tell a deposed object from a current one.
	recovery = "First note the ids of both objects from `terraform show`: once the resource is removed from state, Terraform no longer holds them."

	ruleConfig = `{"issuer_id":"fdis_01","name":"ci","oauth_scope":"workspace:developer","applies_to_all_workspaces":true,
		"match":{"subject_prefix":"repo:acme/deploys:ref:refs/heads/main"},"target":{"service_account":{"service_account_id":"svac_01"}}}`

	bedrockAgentConfig = `{"name":"assistant","model":{"id":"us.anthropic.claude-sonnet-5-5"},
		"execution_identity":{"aws_role":{"role_arn":"arn:aws:iam::111122223333:role/first"}}}`
)

// protected describes one protected resource and the endpoint that stands in
// for the API in its tests.
type protected struct {
	typeName string
	new      func() resource.Resource
	schema   func(context.Context) schema.Schema
	summary  string
	// verb is what destroying the resource does to it.
	verb string
	// warning is the summary of the warning on a plan that destroys or
	// replaces the resource unprotected, if it has one.
	warning string
	// afterImport is what the refusals to destroy add about an import, if
	// anything: the import then leaves the configuration something to apply.
	afterImport string
	// fixed counts the attributes whose change replaces the resource.
	fixed int
	// base is the collection's path; update and destroy are the requests that
	// change and destroy one object; created is what the server adds to a new
	// object. Where no argument can be written in place, update is the read that
	// an update makes instead.
	base    string
	update  string
	destroy string
	created string
	// config is a minimal configuration, and changed is the same one with an
	// attribute that updates in place set differently.
	config  string
	changed string
}

var protectedResources = []protected{
	{
		typeName: "anthropic_workspace",
		new:      workspace.NewResource,
		schema:   workspace.ResourceSchema,
		summary:  "Workspace is protected from deletion",
		verb:     "archive",
		base:     "/v1/organizations/workspaces",
		update:   "POST",
		destroy:  "POST /archive",
		created: `{"id":"wrkspc_01","type":"workspace","display_color":"#6c5bb9","external_key_id":null,
			"data_residency":{"workspace_geo":"us","default_inference_geo":"global","allowed_inference_geos":"unrestricted"},
			"archived_at":null,"compartment_id":"33333333-3333-3333-3333-333333333333","created_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"name":"research"}`,
		changed: `{"name":"research-two"}`,
	},
	{
		typeName: "anthropic_service_account",
		new:      service_account.NewResource,
		schema:   service_account.ResourceSchema,
		summary:  "Service account is protected from deletion",
		verb:     "archive",
		fixed:    1,
		base:     "/v1/organizations/service_accounts",
		update:   "POST",
		destroy:  "POST /archive",
		created: `{"id":"svac_01","type":"service_account","organization_role":"developer","description":null,
			"archived_at":null,"archived_by_actor_id":null,
			"created_at":"2026-01-01T00:00:00Z","created_by_actor_id":"user_01",
			"updated_at":"2026-01-01T00:00:00Z","updated_by_actor_id":"user_01"}`,
		config:  `{"name":"ci"}`,
		changed: `{"name":"ci","description":"Runs the deploy pipeline."}`,
	},
	{
		typeName: "anthropic_federation_issuer",
		new:      federation_issuer.NewResource,
		schema:   federation_issuer.ResourceSchema,
		summary:  "Federation issuer is protected from deletion",
		verb:     "archive",
		base:     "/v1/organizations/federation_issuers",
		update:   "POST",
		destroy:  "POST /archive",
		created: `{"id":"fdis_01","type":"federation_issuer","check_jti":false,"max_jwt_lifetime_seconds":3600,
			"jwks":{"type":"discovery"},"jwks_polling_disabled_at":null,
			"poll_status":{"consecutive_failures":0,"last_fetched_at":null,"next_poll_at":null},
			"archived_at":null,"archived_by_actor_id":null,
			"created_at":"2026-01-01T00:00:00Z","created_by_actor_id":"user_01",
			"updated_at":"2026-01-01T00:00:00Z","updated_by_actor_id":"user_01"}`,
		config:  `{"issuer_url":"https://issuer.example.com","name":"ci"}`,
		changed: `{"issuer_url":"https://issuer.example.com","name":"ci-two"}`,
	},
	{
		typeName:    "anthropic_skill",
		new:         skill.NewResource,
		schema:      skill.ResourceSchema,
		summary:     "Skill is protected from deletion",
		verb:        "delete",
		warning:     "This plan deletes the skill",
		afterImport: "An import records no files, so the next apply publishes the configured files as a new version of that skill.",
		fixed:       1,
		base:        "/v1/skills",
		update:      "POST /versions",
		destroy:     "DELETE",
		created: `{"id":"skill_01","type":"skill","display_name":"Notes","latest_version_id":"skillver_01",
			"source":{"type":"custom"},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"file":[{"path":"notes/SKILL.md","content":"---\nname: notes\ndescription: d\n---\nbody\n"}]}`,
		changed: `{"file":[{"path":"notes/SKILL.md","content":"---\nname: notes\ndescription: d\n---\nmore\n"}]}`,
	},
	{
		typeName: "anthropic_federation_rule",
		new:      federation_rule.NewResource,
		schema:   federation_rule.ResourceSchema,
		summary:  "Federation rule is protected from deletion",
		verb:     "archive",
		fixed:    1,
		base:     "/v1/organizations/federation_rules",
		update:   "POST",
		destroy:  "POST /archive",
		created: `{"id":"fdrl_01","type":"federation_rule","issuer_name":"ci","token_lifetime_seconds":3600,"workspace_ids":[],
			"archived_at":null,"archived_by_actor_id":null,
			"created_at":"2026-01-01T00:00:00Z","created_by_actor_id":"user_01",
			"updated_at":"2026-01-01T00:00:00Z","updated_by_actor_id":"user_01"}`,
		config:  ruleConfig,
		changed: strings.TrimSuffix(ruleConfig, "}") + `,"description":"Deploys from main."}`,
	},
	{
		typeName:    "anthropic_beta_skill",
		new:         beta_skill.NewResource,
		schema:      beta_skill.ResourceSchema,
		summary:     "Skill is protected from deletion",
		verb:        "delete",
		warning:     "This plan deletes the skill",
		afterImport: "An import records no files, so the next apply publishes the configured files as a new version of that skill.",
		fixed:       1,
		base:        "/v1/skills",
		update:      "POST /versions",
		destroy:     "DELETE",
		created: `{"id":"skill_01","type":"skill","display_name":"Notes","latest_version_id":"skillver_01",
			"source":{"type":"custom"},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"file":[{"path":"notes/SKILL.md","content":"---\nname: notes\ndescription: d\n---\nbody\n"}]}`,
		changed: `{"file":[{"path":"notes/SKILL.md","content":"---\nname: notes\ndescription: d\n---\nmore\n"}]}`,
	},
	{
		typeName: "anthropic_beta_vault",
		new:      beta_vault.NewResource,
		schema:   beta_vault.ResourceSchema,
		summary:  "Vault is protected from deletion",
		verb:     "delete",
		base:     "/v1/vaults",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"vlt_01","type":"vault","metadata":{},"archived_at":null,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"display_name":"oncall"}`,
		changed: `{"display_name":"oncall-two"}`,
	},
	{
		typeName: "anthropic_beta_memory_store",
		new:      beta_memory_store.NewResource,
		schema:   beta_memory_store.ResourceSchema,
		summary:  "Memory store is protected from deletion",
		verb:     "delete",
		base:     "/v1/memory_stores",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"memstore_01","type":"memory_store","metadata":{},"archived_at":null,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"name":"playbook"}`,
		changed: `{"name":"playbook-two"}`,
	},
	{
		typeName: "anthropic_beta_agent",
		new:      beta_agent.NewResource,
		schema:   beta_agent.ResourceSchema,
		summary:  "Agent is protected from deletion",
		verb:     "archive",
		base:     "/v1/agents",
		update:   "POST",
		destroy:  "POST /archive",
		created: `{"id":"agent_01","type":"agent","version":1,"description":null,"system":null,"metadata":{},
			"mcp_servers":[],"skills":[],"tools":[],"multiagent":null,"archived_at":null,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"name":"assistant","model":{"id":"claude-opus-5"}}`,
		changed: `{"name":"assistant-two","model":{"id":"claude-opus-5"}}`,
	},
	{
		typeName: "anthropic_beta_environment",
		new:      beta_environment.NewResource,
		schema:   beta_environment.ResourceSchema,
		summary:  "Environment is protected from deletion",
		verb:     "delete",
		base:     "/v1/environments",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"env_01","type":"environment","description":"","metadata":{},"scope":"organization",
			"config":{"type":"cloud","networking":{"type":"unrestricted"},
				"packages":{"type":"packages","apt":[],"cargo":[],"gem":[],"go":[],"npm":[],"pip":[]}},
			"archived_at":null,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"name":"sandbox"}`,
		changed: `{"name":"sandbox-two"}`,
	},
	{
		// The same type with a config block that sets some of its arguments, so
		// that state holds the server's values for the rest.
		typeName: "anthropic_beta_environment",
		new:      beta_environment.NewResource,
		schema:   beta_environment.ResourceSchema,
		summary:  "Environment is protected from deletion",
		verb:     "delete",
		base:     "/v1/environments",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"env_01","type":"environment","description":"","metadata":{},"scope":"organization",
			"config":{"type":"cloud","networking":{"type":"limited","allow_mcp_servers":false,"allow_package_managers":false,"allowed_hosts":[]},
				"packages":{"type":"packages","apt":[],"cargo":[],"gem":[],"go":[],"npm":[],"pip":[]}},
			"archived_at":null,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config: `{"name":"sandbox","config":{"cloud":{
			"networking":{"limited":{"allowed_hosts":["npm.example.com"],"allow_package_managers":true}},"packages":{"npm":["pnpm"]}}}}`,
		changed: `{"name":"sandbox","config":{"cloud":{
			"networking":{"limited":{"allowed_hosts":["npm.example.com"],"allow_package_managers":true}},"packages":{"npm":["pnpm","typescript"]}}}}`,
	},
	{
		typeName: "anthropic_rbac_group",
		new:      rbac_group.NewResource,
		schema:   rbac_group.ResourceSchema,
		summary:  "RBAC group is protected from deletion",
		verb:     "delete",
		base:     "/v1/organizations/rbac_groups",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"rbac_group_01","type":"rbac_group","source_type":"direct","role_ids":[],
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"name":"engineers"}`,
		changed: `{"name":"engineers-two"}`,
	},
	{
		typeName: "anthropic_beta_rbac_group",
		new:      beta_rbac_group.NewResource,
		schema:   beta_rbac_group.ResourceSchema,
		summary:  "RBAC group is protected from deletion",
		verb:     "delete",
		base:     "/v1/organizations/rbac_groups",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"rbac_group_01","type":"rbac_group","source_type":"direct","role_ids":[],
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"name":"engineers"}`,
		changed: `{"name":"engineers-two"}`,
	},
	{
		typeName: "anthropic_beta_claude_tag_slack_channel",
		new:      beta_claude_tag_slack_channel.NewResource,
		schema:   beta_claude_tag_slack_channel.ResourceSchema,
		summary:  "Claude Tag Slack channel is protected from deletion",
		verb:     "delete",
		fixed:    1,
		base:     "/v1/organizations/claude_tag/slack_channels",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"slch_01","type":"slack_channel","sources":null,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"slack":{"channel_id":"C0456EFGH","workspace_id":"T0123ABCD"},"settings":{"reply_mode":"mention_only"}}`,
		changed: `{"slack":{"channel_id":"C0456EFGH","workspace_id":"T0123ABCD"},"settings":{"reply_mode":"thread"}}`,
	},
	{
		typeName: "anthropic_beta_tunnel",
		new:      beta_tunnel.NewResource,
		schema:   beta_tunnel.ResourceSchema,
		summary:  "Tunnel is protected from deletion",
		verb:     "archive",
		fixed:    1,
		base:     "/v1/tunnels",
		update:   "GET",
		destroy:  "POST /archive",
		created: `{"id":"tnl_01","type":"tunnel","domain":"tnl-01.tunnels.example.com",
			"archived_at":null,"created_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"display_name":"office"}`,
		changed: withBetas(`{"display_name":"office"}`, "a-beta"),
	},
	{
		typeName: "anthropic_beta_bedrock_agent",
		new:      beta_bedrock_agent.NewResource,
		schema:   beta_bedrock_agent.ResourceSchema,
		summary:  "Agent is protected from deletion",
		verb:     "archive",
		fixed:    1,
		base:     "/v1/agents",
		update:   "POST",
		destroy:  "POST /archive",
		created: `{"id":"agent_01","type":"agent","version":1,"description":null,"system":null,"metadata":{},
			"mcp_servers":[],"skills":[],"tools":[],"multiagent":null,"archived_at":null,"resource_arn":null,"created_by":null,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  bedrockAgentConfig,
		changed: strings.Replace(bedrockAgentConfig, "assistant", "assistant-two", 1),
	},
	{
		typeName: "anthropic_beta_bedrock_memory_store",
		new:      beta_bedrock_memory_store.NewResource,
		schema:   beta_bedrock_memory_store.ResourceSchema,
		summary:  "Memory store is protected from deletion",
		verb:     "delete",
		fixed:    1,
		base:     "/v1/memory_stores",
		update:   "POST",
		destroy:  "DELETE",
		created: `{"id":"memstore_01","type":"memory_store","metadata":{},"archived_at":null,
			"backend":{"type":"managed"},"resource_arn":null,"created_by":null,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
		config:  `{"name":"playbook"}`,
		changed: `{"name":"playbook-two"}`,
	},
}

var (
	workspaceResource      = protectedResources[0]
	serviceAccountResource = protectedResources[1]
	issuerResource         = protectedResources[2]
	skillResource          = protectedResources[3]
	ruleResource           = protectedResources[4]
	environmentResource    = protectedResources[9]
	slackChannelResource   = protectedResources[13]
	tunnelResource         = protectedResources[14]
	bedrockAgentResource   = protectedResources[15]
	bedrockStoreResource   = protectedResources[16]
)

// forEach runs test once per protected resource, with a created one in state.
func forEach(t *testing.T, test func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value)) {
	for _, r := range protectedResources {
		t.Run(r.typeName, func(t *testing.T) {
			h, api := r.start(t)
			test(t, r, h, api, create(t, h, api, r))
		})
	}
}

func (r protected) start(t *testing.T) (*harness, *fakeAPI) {
	t.Helper()
	api, client := newFakeAPI(t, r.base, r.update, r.destroy, r.created)
	return newHarness(t, r.new, client), api
}

func create(t *testing.T, h *harness, api *fakeAPI, r protected) tftypes.Value {
	t.Helper()
	plan := h.plan(h.null(), h.object(r.config))
	failOn(t, "plan the create", plan.diags)
	state, diags := h.apply(h.null(), plan, h.object(r.config))
	failOn(t, "create", diags)
	api.took()
	return state
}

// withProtection is a configuration with deletion_protection written in it.
func withProtection(config, value string) string {
	return strings.TrimSuffix(config, "}") + `,"` + attribute + `":` + value + `}`
}

// withBetas is a configuration with one value written in its betas.
func withBetas(config, value string) string {
	return strings.TrimSuffix(config, "}") + `,"betas":["` + value + `"]}`
}

// withDisplayName is a skill's configuration with display_name written in it.
func withDisplayName(config, value string) string {
	return strings.TrimSuffix(config, "}") + `,"display_name":"` + value + `"}`
}

func (h *harness) protection(state tftypes.Value, value any) tftypes.Value {
	h.t.Helper()
	return h.with(state, attribute, tftypes.NewValue(tftypes.Bool, value))
}

// unknownAt is config with the attribute name not known until apply.
func unknownAt(t *testing.T, config tftypes.Value, name string) tftypes.Value {
	t.Helper()
	marked, err := tftypes.Transform(config, func(at *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if steps := at.Steps(); len(steps) > 0 && steps[len(steps)-1] == tftypes.AttributeName(name) {
			return tftypes.NewValue(v.Type(), tftypes.UnknownValue), nil
		}
		return v, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return marked
}

func wantRequests(t *testing.T, doing string, api *fakeAPI, want ...string) {
	t.Helper()
	if got := api.took(); !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: requests = %v, want %v", doing, got, want)
	}
}

func wantProtection(t *testing.T, doing string, state tftypes.Value, want string) {
	t.Helper()
	if got := boolAttribute(t, state, attribute); got != want {
		t.Fatalf("%s: deletion_protection = %s, want %s", doing, got, want)
	}
}

func wantDetail(t *testing.T, d *tfprotov6.Diagnostic, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(d.Detail, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, d.Detail)
		}
	}
}

func TestIsProtected(t *testing.T) {
	for v, want := range map[types.Bool]bool{
		types.BoolNull():       true,
		types.BoolUnknown():    true,
		types.BoolValue(true):  true,
		types.BoolValue(false): false,
	} {
		if got := deletionprotection.IsProtected(v); got != want {
			t.Errorf("IsProtected(%s) = %t, want %t", v, got, want)
		}
	}
}

// A configuration that leaves the attribute out is protected, plans no drift,
// and reads back as it is. An explicit false survives a read.
func TestDefaultIsProtected(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		wantProtection(t, "after a create", state, "true")
		read, diags := h.read(state)
		failOn(t, "read", diags)
		if !read.Equal(state) {
			t.Fatalf("a refresh changed the state:\n%s\nwant\n%s", read, state)
		}
		plan := h.plan(read, h.object(r.config))
		failOn(t, "plan", plan.diags)
		if !plan.state.Equal(state) {
			t.Fatalf("an unchanged configuration plans a change:\n%s\nwant\n%s", plan.state, state)
		}
		read, diags = h.read(h.protection(state, false))
		failOn(t, "read", diags)
		wantProtection(t, "a read of an unprotected resource", read, "false")
		plan = h.plan(read, h.object(r.config))
		failOn(t, "plan", plan.diags)
		wantProtection(t, "removing false from the configuration", plan.state, "true")
	})
}

func TestDestroyIsRefusedAtPlan(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		refusal := find(h.plan(state, h.null()).diags, failed, r.summary)
		if refusal == nil {
			t.Fatalf("the destroy plan must fail with %q", r.summary)
		}
		wantDetail(t, refusal,
			"which "+r.verb+"s it",
			"set deletion_protection = false, apply that change, and run the destroy again",
			"`removed` block with `lifecycle { destroy = false }`",
			recovery,
			r.afterImport,
		)
		wantRequests(t, "the plan", api)
	})
}

// Delete is what stops a replacement Terraform forces (`-replace`,
// `replace_triggered_by`, a tainted resource): a provider's plan never sees one.
func TestDeleteRefusesWithoutARequest(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		after, diags := h.apply(state, planned{state: h.null()}, h.null())
		refusal := find(diags, failed, r.summary)
		if refusal == nil {
			t.Fatalf("Delete must fail with %q, got %v", r.summary, diags)
		}
		wantDetail(t, refusal, "did not "+r.verb+" it and sent no request", "`terraform untaint`", recovery, r.afterImport)
		if !after.Equal(state) {
			t.Fatalf("a refused Delete must keep the state, got\n%s", after)
		}
		wantRequests(t, "the refused Delete", api)
	})
}

// A plan that destroys an unprotected resource passes, sends nothing, and warns
// only for a kind that asks to.
func TestUnprotectedDestroyPlan(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		diags := h.plan(h.protection(state, false), h.null()).diags
		failOn(t, "plan the destroy", diags)
		if warning := find(diags, warned, r.warning); (warning != nil) != (r.warning != "") {
			t.Errorf("want the warning %q, got %v", r.warning, diags)
		}
		wantRequests(t, "the plan", api)
	})
}

// Turning protection off changes nothing else in the plan and sends nothing;
// once applied, a destroy goes through.
func TestTurningProtectionOffThenDestroying(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		off := h.object(withProtection(r.config, "false"))
		plan := h.plan(state, off)
		failOn(t, "plan turning protection off", plan.diags)
		if len(plan.replace) != 0 {
			t.Fatalf("turning protection off replaces the resource: %v", plan.replace)
		}
		if want := h.protection(state, false); !plan.state.Equal(want) {
			t.Fatalf("turning protection off must change nothing else in the plan:\n%s\nwant\n%s", plan.state, want)
		}
		unprotected, diags := h.apply(state, plan, off)
		failOn(t, "turn protection off", diags)
		if !unprotected.Equal(plan.state) {
			t.Fatalf("the applied state differs from the plan:\n%s\nwant\n%s", unprotected, plan.state)
		}
		wantRequests(t, "turning protection off", api)

		plan = h.plan(unprotected, h.null())
		failOn(t, "plan the destroy", plan.diags)
		after, diags := h.apply(unprotected, plan, h.null())
		failOn(t, "destroy", diags)
		if !after.IsNull() {
			t.Fatalf("the destroyed resource is still in state:\n%s", after)
		}
		wantRequests(t, "destroy", api, api.at(r.destroy))
	})
}

// State may not hold an unknown, so a change to the attribute alone that is
// still unknown at apply records the default, whatever state held, and sends
// nothing.
func TestUnknownProtectionRecordsTheDefault(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		config := h.protection(h.object(r.config), tftypes.UnknownValue)
		for _, held := range []bool{true, false} {
			doing := fmt.Sprintf("with %t in state", held)
			prior := h.protection(state, held)
			plan := h.plan(prior, config)
			failOn(t, doing, plan.diags)
			if want := h.protection(state, tftypes.UnknownValue); !plan.state.Equal(want) {
				t.Fatalf("%s: the plan must change nothing else:\n%s\nwant\n%s", doing, plan.state, want)
			}
			after, diags := h.apply(prior, plan, config)
			failOn(t, doing, diags)
			wantProtection(t, doing, after, "true")
			wantRequests(t, doing, api)
		}
	})
}

// An unknown beside a real write resolves like every other unknown, to a null
// that reads as protected until a refresh records the default. An update that
// writes nothing records the default itself.
func TestUnknownProtectionBesideAWrite(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		config := h.protection(h.object(r.changed), tftypes.UnknownValue)
		for doing, prior := range map[string]tftypes.Value{"an update": state, "a create": h.null()} {
			plan := h.plan(prior, config)
			failOn(t, doing, plan.diags)
			after, diags := h.apply(prior, plan, config)
			failOn(t, doing, diags)
			want := "null"
			if r.update == "GET" && !prior.IsNull() {
				want = "true"
			}
			wantProtection(t, doing, after, want)
		}
	})
}

// A partly configured nested object leaves computed members for the plan to
// keep, and a change to the attribute alone must still send nothing.
func TestTurningProtectionOffWithNestedConfiguration(t *testing.T) {
	for _, c := range []struct {
		r      protected
		config string
	}{
		{workspaceResource, `{"name":"research","data_residency":{"workspace_geo":"us"}}`},
		{issuerResource, `{"issuer_url":"https://issuer.example.com","name":"ci","jwks":{"discovery":{}}}`},
		{environmentResource, `{"name":"sandbox","config":{"cloud":{}}}`},
		{environmentResource, `{"name":"sandbox","config":{"cloud":{"packages":{"pip":["ruff"]}}}}`},
	} {
		r := c.r
		r.config = c.config
		h, api := r.start(t)
		state := create(t, h, api, r)
		off := h.object(withProtection(c.config, "false"))
		plan := h.plan(state, off)
		failOn(t, "plan", plan.diags)
		if want := h.protection(state, false); !plan.state.Equal(want) {
			t.Fatalf("%s: the plan must change nothing else:\n%s\nwant\n%s", c.config, plan.state, want)
		}
		_, diags := h.apply(state, plan, off)
		failOn(t, "apply", diags)
		wantRequests(t, c.config, api)
	}
}

// A change beside the attribute still reaches the API, and the attribute does
// not (fakeAPI checks). If the API refuses it, protection stays as it was.
func TestUpdateBesideTheAttribute(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		off := h.object(withProtection(r.changed, "false"))
		plan := h.plan(state, off)
		failOn(t, "plan the update", plan.diags)

		api.refuse(true)
		after, diags := h.apply(state, plan, off)
		if !slices.ContainsFunc(diags, func(d *tfprotov6.Diagnostic) bool { return d.Severity == failed }) {
			t.Fatalf("the update must fail when the API refuses it, got %v", diags)
		}
		if !after.Equal(state) {
			t.Fatalf("a failed update must leave the state as it was:\n%s\nwant\n%s", after, state)
		}

		api.took()
		api.refuse(false)
		after, diags = h.apply(state, plan, off)
		failOn(t, "update", diags)
		wantProtection(t, "after the update", after, "false")
		wantRequests(t, "the update", api, api.at(r.update))
	})
}

// `betas` goes out in a header, so a change to it beside the attribute writes
// nothing. The update reads the resource once with the new list instead: every
// later refresh sends the list in state, so a list that the API refuses must
// fail the apply and leave the state as it was.
func TestBetasBesideTheAttribute(t *testing.T) {
	for _, r := range protectedResources {
		if _, has := r.schema(context.Background()).Attributes["betas"]; !has {
			continue
		}
		t.Run(r.typeName, func(t *testing.T) {
			h, api := r.start(t)
			state := create(t, h, api, r)

			refused := h.object(withProtection(withBetas(r.config, refusedBeta), "false"))
			plan := h.plan(state, refused)
			failOn(t, "plan a list that the API refuses", plan.diags)
			after, diags := h.apply(state, plan, refused)
			if !slices.ContainsFunc(diags, func(d *tfprotov6.Diagnostic) bool { return d.Severity == failed }) {
				t.Fatalf("the update must fail when the API refuses the list, got %v", diags)
			}
			if !after.Equal(state) {
				t.Fatalf("a failed update must leave the state as it was:\n%s\nwant\n%s", after, state)
			}
			wantRequests(t, "the refused update", api, api.at("GET"))

			config := h.object(withProtection(withBetas(r.config, "a-beta"), "false"))
			var written map[string]tftypes.Value
			if err := config.As(&written); err != nil {
				t.Fatal(err)
			}
			plan = h.plan(state, config)
			failOn(t, "plan", plan.diags)
			if want := h.with(h.protection(state, false), "betas", written["betas"]); !plan.state.Equal(want) {
				t.Fatalf("the plan must change nothing else:\n%s\nwant\n%s", plan.state, want)
			}
			after, diags = h.apply(state, plan, config)
			failOn(t, "update", diags)
			if !after.Equal(plan.state) {
				t.Fatalf("the applied state differs from the plan:\n%s\nwant\n%s", after, plan.state)
			}
			wantRequests(t, "the update", api, api.at("GET"))
		})
	}
}

// State written before the attribute existed holds null. It plans no change,
// even without a refresh, counts as protected, and a refresh records the
// default.
func TestStateFromBeforeTheAttribute(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		old := h.protection(state, nil)
		plan := h.plan(old, h.object(r.config))
		failOn(t, "plan", plan.diags)
		if !plan.state.Equal(old) {
			t.Fatalf("old state plans a change:\n%s\nwant\n%s", plan.state, old)
		}
		if find(h.plan(old, h.null()).diags, failed, r.summary) == nil {
			t.Fatal("the destroy plan of old state must be refused")
		}
		if _, diags := h.apply(old, planned{state: h.null()}, h.null()); find(diags, failed, r.summary) == nil {
			t.Fatalf("Delete of old state must be refused, got %v", diags)
		}
		wantRequests(t, "plans and the refused Delete", api)
		read, diags := h.read(old)
		failOn(t, "read", diags)
		wantProtection(t, "a refresh of old state", read, "true")
	})
}

func TestImportRecordsTheDefault(t *testing.T) {
	forEach(t, func(t *testing.T, r protected, h *harness, api *fakeAPI, state tftypes.Value) {
		imported, diags := h.importState(api.id)
		failOn(t, "import", diags)
		wantProtection(t, "an import", imported, "true")
		read, diags := h.read(imported)
		failOn(t, "read", diags)
		plan := h.plan(read, h.object(r.config))
		failOn(t, "plan after the import", plan.diags)
		if r.afterImport != "" {
			if len(plan.replace) != 0 || plan.state.Equal(read) {
				t.Fatalf("the plan after the import must update the resource in place, replacing %v:\n%s", plan.replace, plan.state)
			}
			return
		}
		if !plan.state.Equal(read) {
			t.Fatalf("the imported resource plans a change:\n%s\nwant\n%s", plan.state, read)
		}
	})
}

// A new attribute whose change replaces the resource fails this test until its
// resource's ModifyPlan checks it and TestFixedAttributeChange covers it.
func TestFixedAttributeCount(t *testing.T) {
	for _, r := range protectedResources {
		if got := countFixed(reflect.ValueOf(r.schema(context.Background()))); got != r.fixed {
			t.Errorf("%s has %d attributes whose change replaces it; its tests expect %d: check its ModifyPlan", r.typeName, got, r.fixed)
		}
	}
}

// countFixed counts the arguments at or below node, a schema or a part of one,
// that have one of the framework's RequiresReplace plan modifiers.
func countFixed(node reflect.Value) (count int) {
	if node.Kind() == reflect.Interface {
		node = node.Elem()
	}
	if a, ok := node.Interface().(schema.Attribute); ok && (a.IsRequired() || a.IsOptional()) {
		modifiers := node.FieldByName("PlanModifiers")
		for i := 0; modifiers.IsValid() && i < modifiers.Len(); i++ {
			if modifiers.Index(i).Elem().Type().Name() == "requiresReplaceIfModifier" {
				count++
				break
			}
		}
	}
	if nested := node.FieldByName("NestedObject"); nested.IsValid() {
		count += countFixed(nested)
	}
	for _, name := range []string{"Attributes", "Blocks"} {
		if children := node.FieldByName(name); children.IsValid() {
			for _, key := range children.MapKeys() {
				count += countFixed(children.MapIndex(key))
			}
		}
	}
	return count
}

// A change to an attribute that replaces the resource is refused at that
// attribute while the resource is protected, even if the same change turns
// protection off, and quotes no value. Unprotected, it plans a replacement.
func TestFixedAttributeChange(t *testing.T) {
	const name = `AttributeName("name")`
	const issuer = `AttributeName("issuer_id")`
	otherIssuer := strings.Replace(ruleConfig, "fdis_01", "fdis_02", 1)
	const displayName = `AttributeName("display_name")`
	const file = `AttributeName("file")`
	const slack = `AttributeName("slack")`
	otherChannel := strings.Replace(slackChannelResource.config, "C0456EFGH", "C0789IJKL", 1)
	const identity = `AttributeName("execution_identity")`
	otherRole := strings.Replace(bedrockAgentConfig, "role/first", "role/second", 1)
	const renamed = `{"file":[{"path":"field-notes/SKILL.md","content":"---\nname: field-notes\ndescription: d\n---\nbody\n"}]}`
	for _, c := range []struct {
		name      string
		r         protected
		config    string
		unknownAt string
		at        string
		quoted    []string
		// keep is how the refusal says to keep the resource, where that is not
		// to revert the change.
		keep string
	}{
		{name: "rename", r: serviceAccountResource, config: `{"name":"deploy"}`, at: name, quoted: []string{"deploy", `"ci"`}},
		{name: "rename turning protection off", r: serviceAccountResource, config: `{"name":"deploy","deletion_protection":false}`, at: name, quoted: []string{"deploy", `"ci"`}},
		{name: "name not known until apply", r: serviceAccountResource, config: `{"name":"x"}`, unknownAt: "name", at: name},
		{name: "another issuer", r: ruleResource, config: otherIssuer, at: issuer, quoted: []string{"fdis_02", "fdis_01"}},
		{name: "another issuer turning protection off", r: ruleResource, config: withProtection(otherIssuer, "false"), at: issuer, quoted: []string{"fdis_02", "fdis_01"}},
		// What a replaced issuer does to the rules that reference its id.
		{name: "issuer not known until apply", r: ruleResource, config: ruleConfig, unknownAt: "issuer_id", at: issuer},
		{name: "new display name", r: skillResource, config: withDisplayName(skillResource.config, "Field notes"), at: displayName, quoted: []string{"Field notes", "Notes"}},
		{name: "new display name turning protection off", r: skillResource, config: withProtection(withDisplayName(skillResource.config, "Field notes"), "false"), at: displayName, quoted: []string{"Field notes", "Notes"}},
		{name: "display name not known until apply", r: skillResource, config: withDisplayName(skillResource.config, "x"), unknownAt: "display_name", at: displayName},
		{name: "SKILL.md renamed", r: skillResource, config: renamed, at: file, quoted: []string{"field-notes"}},
		{name: "SKILL.md renamed turning protection off", r: skillResource, config: withProtection(renamed, "false"), at: file, quoted: []string{"field-notes"}},
		{name: "another Slack channel", r: slackChannelResource, config: otherChannel, at: slack, quoted: []string{"C0789IJKL", "C0456EFGH"}},
		{name: "another Slack channel turning protection off", r: slackChannelResource, config: withProtection(otherChannel, "false"), at: slack, quoted: []string{"C0789IJKL", "C0456EFGH"}},
		{name: "Slack channel not known until apply", r: slackChannelResource, config: slackChannelResource.config, unknownAt: "channel_id", at: slack},
		{name: "tunnel renamed", r: tunnelResource, config: `{"display_name":"branch"}`, at: displayName, quoted: []string{"branch", "office"}},
		{name: "tunnel renamed turning protection off", r: tunnelResource, config: `{"display_name":"branch","deletion_protection":false}`, at: displayName, quoted: []string{"branch", "office"}},
		{name: "tunnel name not known until apply", r: tunnelResource, config: tunnelResource.config, unknownAt: "display_name", at: displayName},
		{name: "tunnel name removed", r: tunnelResource, config: `{}`, at: displayName, quoted: []string{"office"}, keep: "set display_name to the value it has in state"},
		{name: "tunnel name removed turning protection off", r: tunnelResource, config: `{"deletion_protection":false}`, at: displayName, quoted: []string{"office"}, keep: "set display_name to the value it has in state"},
		{name: "another role", r: bedrockAgentResource, config: otherRole, at: identity, quoted: []string{"role/first", "role/second"}},
		{name: "another role turning protection off", r: bedrockAgentResource, config: withProtection(otherRole, "false"), at: identity, quoted: []string{"role/first", "role/second"}},
		{name: "role not known until apply", r: bedrockAgentResource, config: bedrockAgentConfig, unknownAt: "role_arn", at: identity},
		{name: "backend not known until apply", r: bedrockStoreResource, config: bedrockStoreResource.config, unknownAt: "backend", at: `AttributeName("backend")`},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := c.r
			h, api := r.start(t)
			state := create(t, h, api, r)
			config := unknownAt(t, h.object(c.config), c.unknownAt)
			failOn(t, "validate", h.validate(config))

			refusal := find(h.plan(state, config).diags, failed, r.summary)
			if refusal == nil {
				t.Fatalf("the plan must fail with %q", r.summary)
			}
			if refusal.Attribute == nil || refusal.Attribute.String() != c.at {
				t.Errorf("the refusal must point at %s, got %v", c.at, refusal.Attribute)
			}
			wantDetail(t, refusal, "it "+r.verb+"s this one and creates a new one", "apply that change on its own", cmp.Or(c.keep, "revert the change"))
			for _, q := range c.quoted {
				if strings.Contains(refusal.Detail, q) {
					t.Errorf("the refusal quotes %s:\n%s", q, refusal.Detail)
				}
			}

			plan := h.plan(h.protection(state, false), config)
			failOn(t, "plan the unprotected change", plan.diags)
			if !reflect.DeepEqual(plan.replace, []string{c.at}) {
				t.Fatalf("an unprotected change must replace at %s, got %v", c.at, plan.replace)
			}
			if warning := find(plan.diags, warned, r.warning); (warning != nil) != (r.warning != "") {
				t.Errorf("want the warning %q, got %v", r.warning, plan.diags)
			} else if warning != nil && warning.Attribute.String() != c.at {
				t.Errorf("the warning must point at %s, got %v", c.at, warning.Attribute)
			}
			wantRequests(t, "the plans", api)
		})
	}
}

// No edit replaces a workspace. A different geo fails the plan, protected or
// not, and one that is not known until apply passes it.
func TestGeoNeverReplacesTheWorkspace(t *testing.T) {
	const geo = `AttributeName("data_residency").AttributeName("workspace_geo")`
	r := workspaceResource
	h, api := r.start(t)
	state := create(t, h, api, r)
	for _, prior := range []tftypes.Value{state, h.protection(state, false)} {
		// Only "us" is accepted, in any case, so the change a valid configuration can make is one of case.
		respelled := h.object(`{"name":"research","data_residency":{"workspace_geo":"US"}}`)
		failOn(t, "validate", h.validate(respelled))
		plan := h.plan(prior, respelled)
		refusal := find(plan.diags, failed, "data_residency.workspace_geo cannot be changed once it is set")
		if refusal == nil || refusal.Attribute == nil || refusal.Attribute.String() != geo {
			t.Fatalf("a respelled geo must be refused at %s, got %v", geo, refusal)
		}
		for _, q := range []string{`"US"`, `"us"`} {
			if strings.Contains(refusal.Detail, q) {
				t.Errorf("the refusal quotes %s:\n%s", q, refusal.Detail)
			}
		}
		if len(plan.replace) != 0 {
			t.Fatalf("a respelled geo replaces the workspace: %v", plan.replace)
		}

		unknown := unknownAt(t, h.object(`{"name":"research","data_residency":{"workspace_geo":"us"}}`), "workspace_geo")
		failOn(t, "validate", h.validate(unknown))
		plan = h.plan(prior, unknown)
		failOn(t, "plan a geo that is not known until apply", plan.diags)
		if len(plan.replace) != 0 {
			t.Fatalf("a geo that is not known until apply replaces the workspace: %v", plan.replace)
		}
	}
	wantRequests(t, "the plans", api)
}

// A geo the configuration leaves out, or writes as it is, forces nothing, even
// when state holds none and the plan leaves it unknown.
func TestUnchangedGeoIsNotRefused(t *testing.T) {
	r := workspaceResource
	h, api := r.start(t)
	state := create(t, h, api, r)
	var noGeo map[string]tftypes.Value
	if err := h.object(`{"data_residency":{"default_inference_geo":"global"}}`).As(&noGeo); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		prior  tftypes.Value
		config string
	}{
		{state, `{"name":"research"}`},
		{state, `{"name":"research","data_residency":{"workspace_geo":"us"}}`},
		{h.with(state, "data_residency", noGeo["data_residency"]), `{"name":"renamed","data_residency":{"default_inference_geo":"global"}}`},
	} {
		plan := h.plan(c.prior, h.object(c.config))
		failOn(t, c.config, plan.diags)
		if len(plan.replace) != 0 {
			t.Fatalf("%s replaces the workspace: %v", c.config, plan.replace)
		}
	}
}

// The server rewrites a rule's target.service_account.service_account_name on a real update, so
// such an update plans it unknown, and moving the rule to another service
// account is not a replacement. A change to the attribute alone keeps the name:
// an unknown would make it a real update that reaches the API.
func TestServiceAccountNameIsPlannedOnlyForARealUpdate(t *testing.T) {
	r := ruleResource
	h, api := r.start(t)
	var named map[string]tftypes.Value
	if err := h.object(`{"target":{"service_account":{"service_account_id":"svac_01","service_account_name":"ci"}}}`).As(&named); err != nil {
		t.Fatal(err)
	}
	state := h.with(create(t, h, api, r), "target", named["target"])

	off := h.object(withProtection(r.config, "false"))
	plan := h.plan(state, off)
	failOn(t, "plan turning protection off", plan.diags)
	if want := h.protection(state, false); !plan.state.Equal(want) {
		t.Fatalf("turning protection off must change nothing else in the plan:\n%s\nwant\n%s", plan.state, want)
	}
	_, diags := h.apply(state, plan, off)
	failOn(t, "turn protection off", diags)
	wantRequests(t, "turning protection off", api)

	name := tftypes.NewAttributePath().WithAttributeName("target").WithAttributeName("service_account").WithAttributeName("service_account_name")
	for _, config := range []string{r.changed, strings.Replace(r.config, "svac_01", "svac_02", 1)} {
		plan := h.plan(state, h.object(config))
		failOn(t, config, plan.diags)
		if len(plan.replace) != 0 {
			t.Fatalf("%s replaces the rule: %v", config, plan.replace)
		}
		planned, _, err := tftypes.WalkAttributePath(plan.state, name)
		if err != nil {
			t.Fatal(err)
		}
		if planned.(tftypes.Value).IsKnown() {
			t.Fatalf("%s: the service account's name must be planned unknown, got %s", config, planned)
		}
	}
}
