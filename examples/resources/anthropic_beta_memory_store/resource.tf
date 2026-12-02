resource "anthropic_beta_memory_store" "example_beta_memory_store" {
  name        = "team-runbooks"
  description = "Runbooks the agent reads before acting and extends with what it learns."
}
