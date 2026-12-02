resource "anthropic_beta_claude_tag_slack_workspace" "example_beta_claude_tag_slack_workspace" {
  id = "slws_01Hq8TzW5mKc2YbX7vNd4RfJ"
  settings = {
    enabled      = true
    instructions = "Keep replies short."
  }
}
