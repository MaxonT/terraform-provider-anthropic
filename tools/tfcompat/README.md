# tfcompat

`tfcompat OLD NEW` reports every configuration or state that a provider built from checkout NEW treats worse than one built from OLD.
It hosts both providers offline and has Terraform validate and plan the same generated workspaces under each.
A finding is a workspace where NEW's outcome ranks worse (error > replace > update > no-op), or where the plans differ in a value that was known in OLD's plan.

## Run it

You need Go, Terraform 1.15.0 or later, and a second checkout of the provider. From the repository root, run:

```sh
git worktree add ../old origin/main
go run -C tools/tfcompat ./cmd/tfcompat -seeds "$PWD/tools/tfcompat/seeds.json" "$PWD/../old" "$PWD"
```

```
tfcompat [-json] [-terraform PATH] [-work DIR] [-seeds FILE] OLD NEW
tfcompat serve CHECKOUT
```

| Exit code | Meaning |
| --- | --- |
| 0 | Every settable path of OLD was tested, and NEW is no worse. |
| 1 | Findings. A path the tool could not test is a finding of kind `uncovered`. |
| 2 | The tool could not run. |

Keep the `-work` path short, because the Unix sockets in it must stay under about 100 bytes.

## Read a finding

```
✗ reference  anthropic_beta_agent  [validate] — parts/output.t0_49
      tools.agent_toolset_20260401.configs.name — Unsupported attribute: This object does not have an attribute named "name".
```

The first line shows the kind, the resource type, the stage, and the file. The indented lines are Terraform's message or the values that differ.

To reproduce one, go to the stage's workspace under `-work/new/` (a `parts/` file is in `<stage>-parts-new/`) and run `tfcompat serve NEW`.
In a second shell in that directory, run the `export` line it prints, then `terraform validate` or `terraform plan -refresh=false`, with `-destroy` for the `destroy` stage.

## How it works

1. **Host.** Each provider runs behind a relay that answers `ConfigureProvider` itself, so nothing reaches the network.
2. **Search.** The tool proposes configurations from OLD's schema and keeps those that OLD accepts, until every path is set in one and every optional path is absent from one. It takes values from attribute descriptions (quoted literals, numbers, `Available values`, file paths), from OLD's error messages, and from edge-case probes. Removing such a value from a description can leave a path `uncovered` in the next pull request, so run the changed checkout against itself to check.
3. **Seeds.** Provider settings that are valid only together, such as the AWS and Google Cloud ones, come from `seeds.json`. Add a seed with each new setting of that kind.
4. **Stages.** Both providers run `validate` (configurations and a reference to every path), `fresh` (plans from no state), `live` (plans over existing state, unchanged and edited), and `destroy`.
5. **Narrow.** A workspace that changes several values is split until the finding covers one value.

## What it cannot detect

- Anything that calls the API: `Configure`, read, create, update, delete, and import.
- The contents of files that the provider reads.
- A value rule whose limit OLD never states in an error: regular expressions, silent custom checks, and semantic equality.
- A length limit added to an attribute whose description lists its values.
- A plan-time rule that depends on a value other than the first two tried, on two fields being present together, or on one field changing alone. At create, only the first value is planned.
- A rule between two fields that OLD never allows together.
- How NEW plans a configuration that OLD validates but refuses to plan, such as one for an imported resource.
- A destroy that OLD refuses.
- Type changes on computed data source attributes, and on resource attributes that OLD holds only as null.
- That an attribute became sensitive. The finding is a planned update instead.
- The location of a failure tied to no file or resource. It is one finding for the whole workspace.
- Behavior of Terraform versions other than the one it ran with.

## Tests

`go test ./...` runs the mutation table in `tfcompattest/toy_test.go` against the small provider in `internal/toy`. Each row is one change and the findings it must produce.
Add a row for each new class of break that the tool catches. The tests take about a minute. They need Terraform 1.15.0 or later, and skip if `terraform` is not on your `PATH`.

`tfcompattest` can run the same cases against any plugin-framework provider from its own Go tests. Add a `require` and a `replace` for this module, then follow the example in `tfcompattest/kit.go`.
