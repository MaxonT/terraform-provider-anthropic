# Contributing to the Anthropic Terraform Provider

Thank you for your interest in contributing. This document explains the process and what to expect.

## Contributor License Agreement

Before we can accept your contribution, you must sign our Contributor License Agreement.
The CLA bot will prompt you on your first pull request; sign by replying to the bot's comment.
This is a one-time requirement per contributor.

If you are contributing on behalf of your employer and your employer may have rights in your contribution, your employer should sign our Corporate CLA.
Contact opensource-cla@anthropic.com to arrange this.

## Licensing

This project is licensed under the Apache License, Version 2.0 (see [LICENSE](LICENSE)), except for files whose header names another license.
[NOTICE](NOTICE) lists them.

## Getting started

### Prerequisites

Go and the [Terraform CLI](https://developer.hashicorp.com/terraform/install).

You can [install Go manually](https://go.dev/doc/install); the minimum version is the `go` directive in `go.mod`.

### Development setup

To set up the repository, run:

```sh
$ scripts/bootstrap
$ scripts/build-provider
```

This will install all the required dependencies and build the Provider binary into the root directory.

### Running tests

To execute the schema and unit tests, run:

```sh
$ scripts/test
```

Note that this does not run [acceptance tests](https://developer.hashicorp.com/terraform/plugin/framework/acctests) by default, because
those tests interact with real resources in the cloud and could incur fees.

To enable the running of acceptance tests, use the `TF_ACC` environment variable:

```sh
$ TF_ACC=1 scripts/test
```

### Running the Provider locally

To run a local build, point Terraform straight at the repository checkout with `dev_overrides`.
Skip `terraform init`: run `plan` or `apply` directly.
A configuration that uses modules needs `terraform get` first.

First, build the provider binary:

```sh
$ scripts/build-provider
```

Then edit (or create) your `~/.terraformrc` to look something like this:

```hcl
  provider_installation {
    dev_overrides {
      "anthropics/anthropic" = "/local/path/to/this/repo"
    }
    direct {}
  }
```

## How to contribute

### Reporting issues

Open an issue on GitHub. When reporting a bug, include steps to reproduce, expected behavior, actual behavior, environment details, and relevant logs or error messages.

### Submitting pull requests

1. Fork the repository and create a branch from main.
2. Make your changes, following the code style guidelines below.
3. Add or update tests as appropriate.
4. Update documentation if your change affects public APIs or user-facing behavior.
5. Run the test suite and confirm all tests pass.
6. Open a pull request with a clear description of the change and its motivation.

## Code style

This library uses the standard gofmt code formatter:

```sh
$ scripts/format
```

## Review process

All pull requests require review from at least one maintainer before merging.

## Questions

Open a discussion on GitHub.
