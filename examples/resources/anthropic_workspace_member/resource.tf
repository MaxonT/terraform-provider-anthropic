resource "anthropic_workspace_member" "example_workspace_member" {
  workspace_id   = anthropic_workspace.example_workspace.id
  user_id        = "user_01WxYzAbCdEfGhJkMnPqRsTu"
  workspace_role = "workspace_admin"
}
