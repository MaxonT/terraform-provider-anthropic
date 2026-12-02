# An environment and an agent. The caller passes the provider configuration.

terraform {
  required_providers {
    anthropic = {
      source = "anthropics/anthropic"
    }
  }
}

variable "name" {
  type = string
}

resource "anthropic_beta_environment" "sandbox" {
  name = "${var.name}-sandbox"
}

resource "anthropic_beta_agent" "assistant" {
  name   = "${var.name}-assistant"
  model  = { id = "claude-opus-5" }
  system = "You are a concise, careful assistant."
  tools  = [{ agent_toolset_20260401 = {} }]
}

output "agent_id" {
  value = anthropic_beta_agent.assistant.id
}

output "environment_id" {
  value = anthropic_beta_environment.sandbox.id
}
