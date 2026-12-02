# A coding agent with an environment, a vault of credentials, a skill, and a
# memory store. Pass the `session_request` output to an SDK to start a session.
#
# Destroying this configuration can't be undone. To allow it, first apply
# `deletion_protection = false` on the environment, vault, skill, memory store,
# and agent.

terraform {
  # Write-only arguments need 1.11.
  required_version = ">= 1.11"

  required_providers {
    anthropic = {
      source = "anthropics/anthropic"
    }
  }
}

# Your organization's ID, from the Claude Console or `ant auth status`.
variable "organization_id" {
  type = string
}

provider "anthropic" {
  organization_id = var.organization_id
}

# Set these secrets with TF_VAR_ environment variables. `ephemeral` keeps them
# out of saved plan files.
variable "github_token" {
  description = "Fine-grained GitHub token for the GitHub MCP server (repo contents + pull requests)."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "linear_api_key" {
  description = "Linear API key for the Linear MCP server."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "npm_registry_token" {
  description = "Read token for the private npm registry."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "end_user_id" {
  description = "Your identifier for the person this vault belongs to."
  type        = string
  default     = "usr_platform_oncall"
}

locals {
  github_mcp_url = "https://api.githubcopilot.com/mcp/"
  linear_mcp_url = "https://mcp.linear.app/mcp"
  npm_registry   = "npm.internal.example.com"
}

resource "anthropic_beta_environment" "ci" {
  name        = "backend-ci"
  description = "Node + Python toolchain; egress limited to the package registry and the agent's MCP servers."

  config = {
    cloud = {
      networking = {
        # Blocks every host that isn't allowed here.
        limited = {
          allowed_hosts          = [local.npm_registry]
          allow_mcp_servers      = true
          allow_package_managers = true
        }
      }
      packages = {
        apt = ["ripgrep"]
        npm = ["typescript@5.6.3", "pnpm"]
        pip = ["pre-commit==4.0.1"]
      }
    }
  }

  metadata = {
    team = "platform"
  }
}

# One vault for each end user. A session matches its credentials to MCP servers by URL.
resource "anthropic_beta_vault" "oncall" {
  display_name = "platform-oncall"
  metadata = {
    external_user_id = var.end_user_id
  }
}

# After you rotate a token, change its `token_wo_version` to send the new value.
resource "anthropic_beta_vault_credential" "github" {
  vault_id     = anthropic_beta_vault.oncall.id
  display_name = "github-mcp"

  auth = {
    static_bearer = {
      mcp_server_url   = local.github_mcp_url
      token_wo         = var.github_token
      token_wo_version = 1
    }
  }
}

resource "anthropic_beta_vault_credential" "linear" {
  vault_id     = anthropic_beta_vault.oncall.id
  display_name = "linear-mcp"

  auth = {
    static_bearer = {
      mcp_server_url   = local.linear_mcp_url
      token_wo         = var.linear_api_key
      token_wo_version = 1
    }
  }
}

# Available as $NPM_TOKEN, and sent only in headers of requests to the registry.
resource "anthropic_beta_vault_credential" "npm" {
  vault_id     = anthropic_beta_vault.oncall.id
  display_name = "npm-registry"

  auth = {
    environment_variable = {
      secret_name             = "NPM_TOKEN"
      secret_value_wo         = var.npm_registry_token
      secret_value_wo_version = 1
      networking = {
        limited = {
          allowed_hosts = [local.npm_registry]
        }
      }
      injection_location = {
        header = true
        body   = false
      }
    }
  }
}

# Publishes the backend-conventions/ directory. Adding, editing, or deleting a
# file publishes a new version on the next apply.
resource "anthropic_skill" "conventions" {
  display_name = "Backend conventions"

  dynamic "file" {
    for_each = fileset(path.module, "backend-conventions/**")
    content {
      path   = file.value
      source = "${path.module}/${file.value}"
    }
  }
}

resource "anthropic_beta_memory_store" "playbook" {
  name        = "backend-playbook"
  description = "Runbooks and hard-won lessons for the backend monorepo. Read before acting; append what you learn."
}

resource "anthropic_beta_memory" "flaky_tests" {
  memory_store_id = anthropic_beta_memory_store.playbook.id
  path            = "/runbooks/flaky-tests.md"
  content         = <<-EOT
    # Flaky tests
    Re-run once with `pnpm test --retry 1`. If it fails again it is not flaky:
    bisect with `git bisect run pnpm test -- <file>` and file a Linear issue.
  EOT
}

resource "anthropic_beta_memory" "release" {
  memory_store_id = anthropic_beta_memory_store.playbook.id
  path            = "/runbooks/release.md"
  content         = "Releases are cut from main by the release workflow; never tag by hand."
}

resource "anthropic_beta_agent" "coder" {
  name        = "backend-coder"
  description = "Fixes issues end to end: reads the Linear ticket, changes the code, opens a PR."

  model = {
    id     = "claude-opus-5"
    effort = "high"
  }

  system = <<-EOT
    You are the backend team's coding agent. Work the assigned Linear issue to a
    reviewed pull request: reproduce, fix with a test, run the checks, open the
    PR, and link it on the issue. Follow the backend-conventions skill and keep
    /mnt/memory/backend-playbook current with anything the next run should know.
  EOT

  # Each server needs an `mcp_toolset` in `tools`.
  mcp_servers = [
    { url = { name = "github", url = local.github_mcp_url } },
    { url = { name = "linear", url = local.linear_mcp_url } },
  ]

  tools = [
    {
      # Of the built-in tools, only bash waits for approval. Web search is off.
      agent_toolset_20260401 = {
        default_config = {
          permission_policy = "always_allow"
        }
        configs = [
          { bash = { permission_policy = "always_ask" } },
          { web_search = { enabled = false } },
        ]
      }
    },
    {
      # Every GitHub tool waits for approval, except the read tools in `configs`.
      mcp_toolset = {
        mcp_server_name = "github"
        default_config = {
          permission_policy = "always_ask"
        }
        configs = [
          { name = "get_file_contents", permission_policy = "always_allow" },
          { name = "search_code", permission_policy = "always_allow" },
          { name = "list_commits", permission_policy = "always_allow" },
          { name = "pull_request_read", permission_policy = "always_allow" },
          { name = "issue_read", permission_policy = "always_allow" },
        ]
      }
    },
    {
      mcp_toolset = {
        mcp_server_name = "linear"
      }
    },
    {
      # Your application runs this tool and sends the result to the session.
      custom = {
        name        = "trigger_ci"
        description = "Run the CI pipeline for a branch and return the run URL and final status."
        input_schema = jsonencode({
          type = "object"
          properties = {
            branch = { type = "string", description = "Branch to build." }
            suite  = { type = "string", enum = ["unit", "integration", "all"] }
          }
          required = ["branch"]
        })
      }
    },
  ]

  # Without `version`, the agent uses each skill's latest version.
  skills = [
    {
      custom = {
        skill_id = anthropic_skill.conventions.id
      }
    },
    {
      anthropic = {
        skill_id = "pdf"
      }
    },
  ]

  metadata = {
    team  = "platform"
    owner = "backend-oncall"
  }
}

# terraform output -raw session_request > session.json
output "session_request" {
  description = "Request body for creating a session."
  value = jsonencode({
    title = "Work the next backend issue"
    agent = {
      type    = "agent"
      id      = anthropic_beta_agent.coder.id
      version = anthropic_beta_agent.coder.version # Remove to use the latest version.
    }
    environment_id = anthropic_beta_environment.ci.id
    vault_ids      = [anthropic_beta_vault.oncall.id]
    resources = [
      {
        type            = "memory_store"
        memory_store_id = anthropic_beta_memory_store.playbook.id
        access          = "read_write"
        instructions    = "Team playbook. Check /runbooks before improvising; append new lessons."
      },
    ]
  })
}

output "agent_id" {
  value = anthropic_beta_agent.coder.id
}
