resource "anthropic_workspace_service_account" "example_workspace_service_account" {
  workspace_id       = anthropic_workspace.example_workspace.id
  service_account_id = "svac_01SDCCSbTxrXDpWc1phhtcfK"
  workspace_role     = "workspace_admin"
}
