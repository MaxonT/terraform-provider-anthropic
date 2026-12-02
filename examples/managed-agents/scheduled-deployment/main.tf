# An agent that runs on a schedule. Each run starts a session.
#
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

resource "anthropic_beta_environment" "sandbox" {
  name = "nightly-report"
}

resource "anthropic_beta_agent" "reporter" {
  name   = "nightly-reporter"
  system = "You write short, factual reports."

  model = {
    id = "claude-opus-5"
  }

  tools = [
    { agent_toolset_20260401 = {} }
  ]
}

resource "anthropic_beta_deployment" "nightly" {
  name           = "nightly-report"
  environment_id = anthropic_beta_environment.sandbox.id

  # Follows the agent's latest version. Without `version`, the deployment stays
  # on the version it was created with.
  agent = {
    agent = {
      id      = anthropic_beta_agent.reporter.id
      version = anthropic_beta_agent.reporter.version
    }
  }

  # Weekdays at 09:00.
  schedule = {
    cron = {
      expression = "0 9 * * 1-5"
      timezone   = "America/Los_Angeles"
    }
  }

  initial_events = [
    {
      user_message = {
        content = [
          { text = { text = "Summarize yesterday's orders: revenue, refunds and the top products." } }
        ]
      }
    }
  ]
}

# `active`, or `paused` with the reason in `paused_reason`.
output "status" {
  value = anthropic_beta_deployment.nightly.status
}

output "upcoming_runs_at" {
  value = anthropic_beta_deployment.nightly.schedule.cron.upcoming_runs_at
}
