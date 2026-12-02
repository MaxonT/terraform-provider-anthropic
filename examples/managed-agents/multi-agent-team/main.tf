# A coordinator agent that delegates to a researcher, a writer, and copies of
# itself. Start sessions with the coordinator only.
#
# Destroying this configuration can't be undone. To allow it, first apply
# `deletion_protection = false` on the environment and the three agents.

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

variable "researcher_version" {
  description = "Pin the team to this researcher version; null tracks the latest."
  type        = number
  default     = null
}

resource "anthropic_beta_environment" "shared" {
  name        = "briefing-team"
  description = "Shared sandbox for the briefing team; unrestricted egress for research."

  config = {
    cloud = {
      networking = {
        unrestricted = {}
      }
      packages = {
        pip = ["matplotlib", "pandas"]
      }
    }
  }
}

resource "anthropic_beta_agent" "researcher" {
  name        = "briefing-researcher"
  description = "Finds and summarizes primary sources; never edits files."

  model = {
    id    = "claude-haiku-4-5"
    speed = "standard"
  }

  system = <<-EOT
    Research the question you are given. Prefer primary sources, quote them
    exactly, and return a bulleted digest with a URL on every claim.
  EOT

  # Turns every tool off, then enables the ones this role needs.
  tools = [
    {
      agent_toolset_20260401 = {
        default_config = {
          enabled = false
        }
        configs = [
          { web_search = { enabled = true } },
          { web_fetch = { enabled = true } },
          { read = { enabled = true } },
        ]
      }
    },
  ]
}

resource "anthropic_beta_agent" "writer" {
  name        = "briefing-writer"
  description = "Turns research digests into a formatted briefing document and data appendix."

  model = {
    id = "claude-sonnet-5"
  }

  system = "Write clear, sourced briefings. Produce a .docx for prose and an .xlsx appendix for any tables."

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

  # Skills need the `read` tool.
  skills = [
    { anthropic = { skill_id = "docx" } },
    { anthropic = { skill_id = "xlsx" } },
  ]
}

resource "anthropic_beta_agent" "lead" {
  name        = "briefing-lead"
  description = "Plans the briefing, fans work out to the researcher and writer, assembles the result."

  model = {
    id     = "claude-opus-5"
    effort = "high"
  }

  system = <<-EOT
    You lead a briefing team. Break the request into research questions, send
    each to the researcher in parallel, hand the digests to the writer, review
    the draft against the sources, and return the finished files.
  EOT

  tools = [
    { agent_toolset_20260401 = {} },
  ]

  multiagent = {
    coordinator = {
      agents = [
        {
          # Follows the researcher's latest version, unless
          # var.researcher_version pins one.
          agent = {
            id      = anthropic_beta_agent.researcher.id
            version = coalesce(var.researcher_version, anthropic_beta_agent.researcher.version)
          }
        },
        {
          # Without `version`, this entry doesn't follow later edits to the writer.
          agent = {
            id = anthropic_beta_agent.writer.id
          }
        },
        {
          self = {}
        },
      ]
    }
  }

  metadata = {
    team = "comms"
  }
}

output "session_request" {
  description = "Request body for creating a session."
  value = jsonencode({
    title          = "Weekly competitive briefing"
    agent          = anthropic_beta_agent.lead.id
    environment_id = anthropic_beta_environment.shared.id
  })
}

output "roster" {
  value = {
    lead       = anthropic_beta_agent.lead.id
    researcher = "${anthropic_beta_agent.researcher.id}@${anthropic_beta_agent.researcher.version}"
    writer     = anthropic_beta_agent.writer.id
  }
}
