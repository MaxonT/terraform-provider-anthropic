# Anthropic Terraform Provider

> [!NOTE]
> **Public beta.** This provider is beta pre-release software, provided under your agreement with Anthropic, such as the [Commercial Terms of Service](https://www.anthropic.com/legal/commercial-terms), and the Beta Services section of the [Service Specific Terms](https://www.anthropic.com/legal/service-specific-terms).
>
> As we continue development, there may be breaking changes that require updates to your configuration.
>
> **We'd love your feedback!** Please share any suggestions, bug reports, feature requests, or general thoughts by [filing an issue](https://github.com/anthropics/terraform-provider-anthropic/issues/new).

The Anthropic Terraform provider manages your Anthropic organization and your Claude Managed Agents resources as code.

## Documentation

Full documentation is available at **[platform.claude.com/docs/en/cli-sdks-libraries/sdks/terraform](https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/terraform)**.
The [Terraform Registry](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs) has a reference page for every resource and data source.

## Installation

`terraform init` installs the provider from the Terraform Registry for any configuration that uses `source = "anthropics/anthropic"`.

`anthropics/anthropic` is the only official source address for this provider.
A provider runs with access to your Anthropic credentials, and one installed from any other address could read them.

## Getting started

<!-- x-release-please-start-version -->

```hcl
terraform {
  required_providers {
    anthropic = {
      source  = "anthropics/anthropic"
      version = "~> 0.1.0"
    }
  }
}

provider "anthropic" {
  organization_id = "00000000-0000-0000-0000-000000000000" # From Organization settings in the Claude Console
}

resource "anthropic_workspace" "research" {
  name = "research"
}
```

<!-- x-release-please-end -->

Set `ANTHROPIC_API_KEY` to an Admin API key, then run `terraform init` and `terraform apply`.
For other credentials, see [Authenticate the Terraform provider](https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/terraform/authentication).

The [`examples`](examples) directory has complete configurations.

## Requirements

[Terraform](https://developer.hashicorp.com/terraform/install) 1.0 or later (1.11 or later to set write-only secrets).

## Contributing

This provider is maintained by Anthropic.
See [CONTRIBUTING.md](./CONTRIBUTING.md).

## License

This project is licensed under the Apache License, Version 2.0 (see [LICENSE](LICENSE)), except for files whose header names another license.
Files with HashiCorp's copyright header are licensed under the Mozilla Public License 2.0.
Files with the Go Authors' copyright notice contain code adapted from the Go standard library, which is under a BSD 3-Clause license.
