resource "anthropic_beta_organization_webhook" "example_beta_organization_webhook" {
  enabled_events = [
    "user_profile.enforcement_action_opened",
    "user_profile.enforcement_action_resolved",
  ]
  url  = "https://example.com/anthropic-webhooks"
  name = "Enforcement actions"
}
