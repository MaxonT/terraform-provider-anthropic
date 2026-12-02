resource "anthropic_workspace" "example_workspace" {
  name          = "Workspace Name"
  display_color = "#6C5BB9"
  tags = {
    env  = "prod"
    team = "platform"
  }
}
