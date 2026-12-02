resource "anthropic_federation_rule_workspace" "example_federation_rule_workspace" {
  federation_rule_id = anthropic_federation_rule.example_federation_rule.id
  workspace_id       = "wrkspc_01AbCdEfGhJkLmNpQrStUvWx"
}
