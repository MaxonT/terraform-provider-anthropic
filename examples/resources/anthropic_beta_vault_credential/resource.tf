resource "anthropic_beta_vault_credential" "example_beta_vault_credential" {
  vault_id = anthropic_beta_vault.example_beta_vault.id
  auth = {
    static_bearer = {
      token_wo         = "bearer_exampletoken"
      token_wo_version = 1
      mcp_server_url   = "https://example-server.modelcontextprotocol.io/sse"
    }
  }
  display_name = "Example credential"
  metadata     = { environment = "production" }
}
