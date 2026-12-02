resource "anthropic_beta_spend_limit" "example_beta_spend_limit" {
  amount = "50000"
  scope  = { user = { user_id = "user_01WxYzAbCdEfGhJkMnPqRsTu" } }
  period = "monthly"
}
