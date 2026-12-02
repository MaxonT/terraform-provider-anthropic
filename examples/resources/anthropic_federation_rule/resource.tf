resource "anthropic_federation_rule" "example_federation_rule" {
  issuer_id = "fdis_01SDCCSbTxrXDpWc1phhtcfK"
  match = {
    claims = {
      event_name          = "push"
      ref                 = "refs/heads/main"
      repository_id       = "123456789"
      repository_owner_id = "987654321"
    }
  }
  name        = "prod-deploy-pipeline"
  oauth_scope = "workspace:developer"
  target = {
    service_account = { service_account_id = "svac_01SDCCSbTxrXDpWc1phhtcfK" }
  }
  workspace_id = "wrkspc_01AbCdEfGhJkLmNpQrStUvWx"
}
