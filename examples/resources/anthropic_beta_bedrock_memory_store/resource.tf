resource "anthropic_beta_bedrock_memory_store" "example_beta_bedrock_memory_store" {
  name        = "User Preferences"
  description = "Per-user preferences and project context."
}
