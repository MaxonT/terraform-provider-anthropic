resource "anthropic_beta_agent" "example_beta_agent" {
  model = {
    id     = "claude-opus-5-5"
    effort = "high"
    speed  = "standard"
  }
  name        = "My First Agent"
  description = "A general-purpose starter agent."
  metadata    = { foo = "bar" }
  multiagent  = { multiagent_20261001 = { workflows = { enabled = {} } } }
  system      = "You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end."
  tools       = [{ agent_toolset_20260401 = {} }]
}
