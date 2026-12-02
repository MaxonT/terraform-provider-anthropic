resource "anthropic_beta_telemetry_destination" "example_beta_telemetry_destination" {
  endpoint_url = "https://gateway.example.com"
  workspaces   = { all = {} }
}
