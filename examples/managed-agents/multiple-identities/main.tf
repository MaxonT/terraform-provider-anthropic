# Three identities in one configuration, each with its own provider block.
#
# Destroying this configuration can't be undone. To allow it, first apply
# `deletion_protection = false` on the memory store, and on the environment and
# agent in the module.

terraform {
  # Ephemeral variables need 1.10.
  required_version = ">= 1.10"

  required_providers {
    anthropic = {
      source = "anthropics/anthropic"
    }
  }
}

variable "organization_id" {
  type = string
}

variable "research_organization_id" {
  type = string
}

variable "automation_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

# The credentials in the environment.
provider "anthropic" {
  organization_id = var.organization_id
}

# The profile from `ant auth login --profile research`, in another organization.
provider "anthropic" {
  alias           = "research"
  organization_id = var.research_organization_id
  profile         = "research"
}

# An API key for a workspace in the first organization.
provider "anthropic" {
  alias           = "automation"
  organization_id = var.organization_id
  api_key         = var.automation_api_key
}

module "production" {
  source = "./modules/agent-stack"
  name   = "prod"
}

module "research" {
  source    = "./modules/agent-stack"
  name      = "research"
  providers = { anthropic = anthropic.research }
}

resource "anthropic_beta_memory_store" "shared_notes" {
  provider = anthropic.automation
  name     = "shared-notes"
}

output "agent_ids" {
  value = {
    production = module.production.agent_id
    research   = module.research.agent_id
  }
}
