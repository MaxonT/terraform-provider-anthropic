resource "anthropic_beta_bedrock_agent" "example_beta_bedrock_agent" {
  execution_identity = {
    aws_role = { role_arn = "arn:aws:iam::111122223333:role/ExampleAgentRole" }
  }
  model       = { id = "us.anthropic.claude-sonnet-5-5" }
  name        = "My First Agent"
  description = "A general-purpose starter agent."
  metadata    = { foo = "bar" }
  multiagent  = { coordinator = { agents = [{ self = {} }] } }
  skills      = [{ sandbox_path = { path = "/workspace/skills" } }]
  system      = "You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end."
  tools       = [{ agent_toolset_20260401 = {} }]
}
