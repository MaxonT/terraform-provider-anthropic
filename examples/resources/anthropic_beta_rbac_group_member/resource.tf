resource "anthropic_beta_rbac_group_member" "example_beta_rbac_group_member" {
  rbac_group_id = anthropic_beta_rbac_group.example_beta_rbac_group.id
  user_id       = "user_01WxYzAbCdEfGhJkMnPqRsTu"
}
