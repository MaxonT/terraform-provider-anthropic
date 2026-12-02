# A workspace, a service account, and a federation rule that lets GitLab CI/CD
# act as that service account without a stored API key.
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

# The IDs of the project and its group: `id` and `namespace.id` from
# `GET /api/v4/projects/GROUP%2FPROJECT`. Update the group's ID if the project
# is transferred.
variable "gitlab_project_id" {
  type = string
}

variable "gitlab_namespace_id" {
  type = string
}

provider "anthropic" {
  organization_id = var.organization_id
}

resource "anthropic_workspace" "research" {
  name = "research"
}

resource "anthropic_service_account" "ci" {
  name        = "research-gitlab-ci"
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

# For a self-managed instance, use its URL. Set `jwks` if Anthropic can't reach it.
resource "anthropic_federation_issuer" "gitlab" {
  name       = "gitlab"
  issuer_url = "https://gitlab.com"
}

# Every project on GitLab.com shares this issuer, so the claims must identify
# yours. They use IDs because someone can reuse a path after a rename or deletion.
resource "anthropic_federation_rule" "deploy" {
  name      = "research-gitlab-deploy"
  issuer_id = anthropic_federation_issuer.gitlab.id
  match = {
    # Request the token for this audience.
    audience = "https://api.anthropic.com"
    claims = {
      project_id   = var.gitlab_project_id
      namespace_id = var.gitlab_namespace_id
      ref          = "main"
      # A tag can also be named `main`.
      ref_type = "branch"
      # Protect `main` in the project's repository settings.
      ref_protected = "true"
      # A merge request from a fork can use a branch named `main`. To also accept
      # scheduled or manual pipelines, list them in a `condition` instead.
      pipeline_source = "push"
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

# Declare the job's token under `id_tokens` in `.gitlab-ci.yml`, with
# `aud: https://api.anthropic.com`. For a job `timeout` over an hour, raise
# max_jwt_lifetime_seconds on the issuer and token_lifetime_seconds on the rule.
# To run Terraform in the job, use this ID in a federation profile:
# https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/terraform/authentication#run-terraform-from-a-pipeline
output "federation_rule_id" {
  value = anthropic_federation_rule.deploy.id
}
