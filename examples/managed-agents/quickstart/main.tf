# An environment and an agent that uses the built-in tools. Start sessions
# with an SDK or the `ant` CLI.
#
# Run with an `ant auth login` profile or an API key in ANTHROPIC_API_KEY.
# Destroying this configuration can't be undone. To allow it, first apply
# `deletion_protection = false` on the environment and the agent.

terraform {
  required_providers {
    anthropic = {
      source = "anthropics/anthropic"
    }
  }
}

# Your organization's ID, from the Claude Console or `ant auth status`.
variable "organization_id" {
  type = string
}

provider "anthropic" {
  organization_id = var.organization_id
}

# The container where the agent's tools run. It can reach only package
# registries and code hosts.
resource "anthropic_beta_environment" "sandbox" {
  name        = "quickstart"
  description = "Cloud sandbox for the quickstart agent."

  config = {
    cloud = {
      networking = {
        limited = {
          allow_package_managers = true
        }
      }
    }
  }
}

# Every change publishes a new version of the agent.
resource "anthropic_beta_agent" "assistant" {
  name        = "quickstart-assistant"
  description = "General-purpose assistant with the built-in toolset."

  model = {
    id = "claude-opus-5"
  }

  system = "You are a concise, careful assistant. Prefer small, verifiable steps."

  # The web tools are off because the environment's limited networking blocks
  # them. The other built-in tools run without approval.
  tools = [
    {
      agent_toolset_20260401 = {
        configs = [
          { web_search = { enabled = false } },
          { web_fetch = { enabled = false } },
        ]
      }
    },
  ]
}

# A session needs the agent ID and the environment ID.
output "agent_id" {
  value = anthropic_beta_agent.assistant.id
}

output "agent_version" {
  value = anthropic_beta_agent.assistant.version
}

output "environment_id" {
  value = anthropic_beta_environment.sandbox.id
}
