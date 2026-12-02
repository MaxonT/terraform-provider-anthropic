resource "anthropic_beta_memory" "example_beta_memory" {
  memory_store_id = anthropic_beta_memory_store.example_beta_memory_store.id
  content         = "Re-run a failed job once before you investigate; a second failure is not a flake."
  path            = "/runbooks/flaky-jobs.md"
}
