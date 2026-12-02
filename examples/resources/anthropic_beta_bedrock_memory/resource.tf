resource "anthropic_beta_bedrock_memory" "example_beta_bedrock_memory" {
  memory_store_id = anthropic_beta_bedrock_memory_store.example_beta_bedrock_memory_store.id
  content         = "Prefers short answers, with dates in ISO 8601 format."
  path            = "/preferences/formatting.md"
}
