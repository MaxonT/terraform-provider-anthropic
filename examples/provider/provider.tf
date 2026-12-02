provider "anthropic" {
  # The organization to manage. `ant auth status` shows its ID.
  organization_id = "00000000-0000-0000-0000-000000000000"

  # Optional: also pins the workspace the resources live in.
  # workspace_id = "wrkspc_00000000000000000000000"
}

# A second credential. Set `provider = anthropic.research` on a resource to use it.
provider "anthropic" {
  alias           = "research"
  organization_id = "00000000-0000-0000-0000-000000000000"
  profile         = "research" # ant auth login --profile research
}
