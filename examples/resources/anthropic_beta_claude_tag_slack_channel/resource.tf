resource "anthropic_beta_claude_tag_slack_channel" "example_beta_claude_tag_slack_channel" {
  slack = {
    channel_id   = "C0456EFGH"
    workspace_id = "T0123ABCD"
  }
  settings = {
    enabled      = true
    instructions = "Keep replies short."
  }
}
