# An agent and a memory store on Amazon Bedrock. Start sessions with an SDK or
# the `ant` CLI, and attach the memory store in each session's `resources`.
#
# Creating the agent sets its role. To do that, run as an IAM role that has
# iam:PassRole on the agent's role.
#
# Destroying this configuration can't be undone. To allow it, first apply
# `deletion_protection = false` on the agent and the memory store.

terraform {
  required_providers {
    anthropic = {
      source = "anthropics/anthropic"
    }
  }
}

# The account that your AWS credentials belong to.
variable "aws_account_id" {
  type = string
}

# A region where the account has Claude Managed Agents.
variable "aws_region" {
  type = string
}

# The IAM role a session runs as unless it names another. Changing it replaces
# the agent.
variable "agent_role_arn" {
  type = string
}

provider "anthropic" {
  platform       = "bedrock"
  aws_region     = var.aws_region
  aws_account_id = var.aws_account_id

  # Without these, the provider uses the AWS default credential chain and the
  # `default` project.
  # aws_profile  = "my-profile"
  # workspace_id = "proj_..."
}

resource "anthropic_beta_bedrock_agent" "assistant" {
  name   = "bedrock-assistant"
  system = "You are a concise, careful assistant. Read your notes before you start."

  # An inference profile ID. Outside the US, change the `us.` prefix.
  model = { id = "us.anthropic.claude-sonnet-5-5" }

  execution_identity = { aws_role = { role_arn = var.agent_role_arn } }

  # Only bash waits for approval. `always_allow` lets the other built-in tools
  # and the memory tools run without it.
  tools = [
    {
      agent_toolset_20260401 = {
        default_config = { permission_policy = "always_allow" }
        configs        = [{ bash = { permission_policy = "always_ask" } }]
      }
    },
    { memory_toolset_20261030 = { default_config = { permission_policy = "always_allow" } } },
  ]
}

resource "anthropic_beta_bedrock_memory_store" "notes" {
  name        = "assistant-notes"
  description = "Notes the agent reads before it starts and adds to as it learns."
}

resource "anthropic_beta_bedrock_memory" "style" {
  memory_store_id = anthropic_beta_bedrock_memory_store.notes.id
  path            = "/style.md"
  content         = "Answer in one paragraph unless asked for more."
}

output "agent_id" {
  value = anthropic_beta_bedrock_agent.assistant.id
}

output "memory_store_id" {
  value = anthropic_beta_bedrock_memory_store.notes.id
}
