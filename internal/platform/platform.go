// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package platform lets one provider block act through the AWS or Google Cloud
// gateway, or on Amazon Bedrock, instead of the first-party API. On a gateway the
// resources and their schemas stay the same, though an Aware resource can shape
// its requests, and Amazon Bedrock has resource types of its own. This package
// builds the client for the platform, says which resource types the platform
// serves, and keeps state written against one platform or workspace from being
// read or changed against another.
package platform

import (
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// Platform names where a provider block sends its requests, as written in the
// block's `platform` attribute.
type Platform string

const (
	FirstParty  Platform = "anthropic"
	AWS         Platform = "aws"
	GoogleCloud Platform = "google_cloud"
	Bedrock     Platform = "bedrock"
)

// Names lists every value `platform` accepts.
func Names() []string {
	return []string{string(FirstParty), string(AWS), string(GoogleCloud), string(Bedrock)}
}

// Title is the platform's name in messages.
func (p Platform) Title() string {
	switch p {
	case AWS:
		return "the AWS gateway"
	case GoogleCloud:
		return "the Google Cloud gateway"
	case Bedrock:
		return "Amazon Bedrock"
	case FirstParty:
		return "the Anthropic API"
	}
	// A stamp written by a newer provider can name a platform this one lacks.
	return fmt.Sprintf("platform %q", string(p))
}

// ProviderData is what the provider hands to the guards in this package. Each
// guard passes Client on to the resource or data source it wraps.
type ProviderData struct {
	Client   *anthropic.Client
	Platform Platform
	// These say where this block acts. AWSAccountID and Location are empty on the
	// first-party API, and AWSAccountID also when nothing checked the account.
	AWSAccountID string
	Location     string
	// WorkspaceID is empty on the first-party API when the credentials name no
	// workspace or nothing asked which one, and on Amazon Bedrock, where Location
	// includes the project.
	WorkspaceID string
	// Credential names the kind of first-party credential in messages, such as
	// "an Admin API key". It is empty on a gateway, and when
	// organization_id = "unchecked", where nothing asked the API.
	Credential string
	// OrganizationScoped says the credential acts on the whole organization.
	OrganizationScoped bool
}

// workspaceFor is the workspace this block reaches typeName in, or empty when
// it knows none.
func (d *ProviderData) workspaceFor(typeName string) string {
	if d.OrganizationScoped && !takesOrganizationToken[typeName] {
		return ""
	}
	return d.WorkspaceID
}

// Aware is a resource whose requests differ between platforms. A guard tells it
// where it acts before configuring it.
type Aware interface {
	UsePlatform(Platform)
}

// shared are the types both gateways serve, by the API spec. A type that is
// missing is refused, so a type added to the provider stays first-party until
// someone adds it.
var shared = []string{
	"anthropic_beta_agent", "anthropic_beta_agents",
	"anthropic_beta_environment", "anthropic_beta_environments",
	"anthropic_beta_memories", "anthropic_beta_memory",
	"anthropic_beta_memory_store", "anthropic_beta_memory_stores",
	"anthropic_beta_skill", "anthropic_beta_skills",
	"anthropic_beta_vault", "anthropic_beta_vaults",
	"anthropic_beta_vault_credential", "anthropic_beta_vault_credentials",
	"anthropic_compliance_settings",
	"anthropic_external_key",
	"anthropic_models",
	"anthropic_skill", "anthropic_skills",
}

var served = map[Platform]map[string]bool{
	AWS: typeSet(shared,
		// Each of these routes has its own IAM action.
		"anthropic_beta_telemetry_destination", "anthropic_beta_telemetry_destinations",
		"anthropic_workspace", "anthropic_workspaces",
	),
	GoogleCloud: typeSet(shared,
		"anthropic_beta_deployment", "anthropic_beta_deployments",
		"anthropic_rate_limits",
		// A narrowly scoped policy may be refused this list. Only the Console creates
		// workspaces, so the resource and its single data source stay refused.
		"anthropic_workspaces",
		// Not served on AWS, which answers 404 for a workspace it reads by id.
		"anthropic_workspace_rate_limits",
	),
}

// workspaceLevel are the resource types that live in a workspace, so credentials
// for another workspace cannot reach them. A type that is missing is never
// checked against a workspace: refusing an organization-level resource by
// mistake would cost more than missing a check.
var workspaceLevel = map[string]bool{
	"anthropic_beta_agent":              true,
	"anthropic_beta_deployment":         true,
	"anthropic_beta_environment":        true,
	"anthropic_beta_memory":             true,
	"anthropic_beta_memory_store":       true,
	"anthropic_beta_skill":              true,
	"anthropic_beta_tunnel":             true,
	"anthropic_beta_tunnel_certificate": true,
	"anthropic_beta_vault":              true,
	"anthropic_beta_vault_credential":   true,
	"anthropic_skill":                   true,
}

// takesOrganizationToken are the workspace-level types that accept an
// `org:admin` federation token, in the workspace that token is tied to.
var takesOrganizationToken = map[string]bool{
	"anthropic_beta_tunnel":             true,
	"anthropic_beta_tunnel_certificate": true,
}

// replacedOnChange are attributes that name a different object on a platform,
// so a change replaces it. On AWS an external key's id is its KMS ARN: updating
// the ARN in place would change an id that Terraform planned as unchanged.
var replacedOnChange = map[Platform]map[string]string{
	AWS: {"anthropic_external_key": "provider_config"},
}

func typeSet(common []string, extra ...string) map[string]bool {
	set := map[string]bool{}
	for _, name := range append(common[:len(common):len(common)], extra...) {
		set[name] = true
	}
	return set
}

// bedrockTypePrefix starts the name of every type that calls Amazon Bedrock's own
// API. No other platform has that API, and Amazon Bedrock has no other.
const bedrockTypePrefix = providerTypeName + "_beta_bedrock_"

// Serves reports whether the platform serves the resource or data source type.
func (p Platform) Serves(typeName string) bool {
	if ofBedrock := strings.HasPrefix(typeName, bedrockTypePrefix); ofBedrock || p == Bedrock {
		return ofBedrock && p == Bedrock
	}
	return p == FirstParty || served[p][typeName]
}

func unservedDetail(p Platform, typeName string) string {
	return fmt.Sprintf("%s is not available on %s. Remove it from this configuration. If it is in state, remove it with `terraform state rm`.", typeName, p.Title())
}
