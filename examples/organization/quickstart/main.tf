# A workspace with one member.
#
# Run with an Admin API key in ANTHROPIC_API_KEY or an organization admin's
# `ant auth login --scope org:admin` profile.
# Destroying this configuration can't be undone. To allow it, first apply
# `deletion_protection = false` on the workspace.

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

# The email of an organization member with the user or developer role.
variable "member_email" {
  type = string
}

provider "anthropic" {
  organization_id = var.organization_id
}

resource "anthropic_workspace" "research" {
  name = "research"
}

data "anthropic_organization_user" "member" {
  find_one_by = { email = var.member_email }
}

resource "anthropic_workspace_member" "member" {
  workspace_id   = anthropic_workspace.research.id
  user_id        = data.anthropic_organization_user.member.id
  workspace_role = "workspace_developer"
}

output "workspace_id" {
  value = anthropic_workspace.research.id
}
