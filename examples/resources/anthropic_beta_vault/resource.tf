resource "anthropic_beta_vault" "example_beta_vault" {
  display_name = "Example vault"
  metadata     = { environment = "production" }
}
