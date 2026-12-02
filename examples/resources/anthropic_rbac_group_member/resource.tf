resource "anthropic_rbac_group_member" "example_rbac_group_member" {
  rbac_group_id = anthropic_rbac_group.example_rbac_group.id
  user_id       = "user_01WxYzAbCdEfGhJkMnPqRsTu"
}
