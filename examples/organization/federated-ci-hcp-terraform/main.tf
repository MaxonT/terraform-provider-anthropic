# A workspace, a service account, and a federation rule that lets the runs of
# one HCP Terraform workspace act as that service account without a stored API
# key. The runs need a self-hosted agent.
#
# Run with an organization admin's `ant auth login --scope org:admin` profile.
# Destroying this configuration can't be undone. To allow it, first apply
# `deletion_protection = false` on the workspace, service account, issuer, and
# rule.

terraform {
  required_providers {
    anthropic = {
      source = "anthropics/anthropic"
    }
  }
}

variable "organization_id" {
  type = string
}

# The IDs of the HCP Terraform organization (`external-id` from
# `GET /api/v2/organizations/NAME`) and workspace (`ws-...`, on its overview page).
variable "hcp_terraform_organization_id" {
  type = string
}

variable "hcp_terraform_workspace_id" {
  type = string
}

provider "anthropic" {
  organization_id = var.organization_id
}

resource "anthropic_workspace" "research" {
  name = "research"
}

resource "anthropic_service_account" "ci" {
  name        = "research-hcp-terraform"
  description = "Deploys the research team's agents from CI."

  # A rename replaces the account, and the old one can't be archived while the
  # rule targets it.
  lifecycle {
    create_before_destroy = true
  }
}

resource "anthropic_workspace_service_account" "ci" {
  workspace_id       = anthropic_workspace.research.id
  service_account_id = anthropic_service_account.ci.id
  workspace_role     = "workspace_developer"
}

# For Terraform Enterprise, use its URL. Set `jwks` if Anthropic can't reach it.
resource "anthropic_federation_issuer" "hcp_terraform" {
  name       = "hcp-terraform"
  issuer_url = "https://app.terraform.io"
  # A run's token lasts up to 24 hours. Lower this to match your run timeouts.
  max_jwt_lifetime_seconds = 86400
}

# Every HCP Terraform organization shares this issuer, so the claims must
# identify yours. They use IDs because someone can reuse a name.
#
# The provider needs credentials to plan, so the rule also accepts plan tokens.
# That includes speculative plans, which run unreviewed code. Anyone who
# can push a branch to the connected repository or queue a plan can act as the
# service account. Limit who can do either, and turn off automatic speculative
# plans if you don't need them.
resource "anthropic_federation_rule" "deploy" {
  name      = "research-hcp-terraform-deploy"
  issuer_id = anthropic_federation_issuer.hcp_terraform.id
  match = {
    # Request the token for this audience.
    audience = "https://api.anthropic.com"
    claims = {
      terraform_organization_id = var.hcp_terraform_organization_id
      terraform_workspace_id    = var.hcp_terraform_workspace_id
    }
  }
  oauth_scope = "workspace:developer"
  target = {
    service_account = { service_account_id = anthropic_service_account.ci.id }
  }
  workspace_id = anthropic_workspace.research.id
}

output "workspace_id" {
  value = anthropic_workspace.research.id
}

# Set `TFC_WORKLOAD_IDENTITY_AUDIENCE` to `https://api.anthropic.com` on the
# HCP Terraform workspace. In the agent's pre-plan and pre-apply hooks, write
# `TFC_WORKLOAD_IDENTITY_TOKEN` to a file, and use that file and this ID in a
# federation profile:
# https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/terraform/authentication#run-terraform-from-a-pipeline
#
# Every run on the agent can read those files. Scope the agent pool to this HCP
# Terraform workspace, and delete the token file and the profile's stored
# credentials in the post-plan and post-apply hooks.
output "federation_rule_id" {
  value = anthropic_federation_rule.deploy.id
}
