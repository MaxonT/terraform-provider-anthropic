resource "anthropic_beta_skill" "example_beta_skill" {
  display_name = "House SQL style"

  # Put all files in one top-level directory, with SKILL.md at its root.
  file {
    path    = "sql-style/SKILL.md"
    content = <<-EOT
      ---
      name: sql-style
      description: Write SQL that follows the team's house style.
      ---

      Lowercase keywords, one clause per line, CTEs over nested subqueries.
    EOT
  }

  file {
    path    = "sql-style/conventions.md"
    content = "- lowercase keywords\n- one clause per line\n- prefer CTEs\n"
  }
}

# Publishes every file under runbooks/. The directory's name must match the
# `name` in runbooks/SKILL.md.
resource "anthropic_beta_skill" "from_directory" {
  dynamic "file" {
    for_each = fileset(path.module, "runbooks/**")
    content {
      path   = file.value
      source = "${path.module}/${file.value}"
    }
  }
}
