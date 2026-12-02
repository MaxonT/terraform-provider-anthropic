resource "anthropic_federation_issuer" "example_federation_issuer" {
  issuer_url = "https://token.actions.githubusercontent.com"
  name       = "github-actions"
}
