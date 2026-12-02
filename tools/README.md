# tools

`tfcompat/` is the breaking-change check that the `breaking-changes` CI job runs on every pull request.
It builds the provider from the base and from the head, then runs Terraform's validate and plan on the same configurations under both. It fails if the head rejects, replaces, or changes something that the base did not.
It runs offline and applies nothing.

To run it, you need Go and Terraform 1.15 or later. From the repository root, run:

```sh
git worktree add ../base origin/main # or the branch your change targets
go run -C tools/tfcompat ./cmd/tfcompat -seeds "$PWD/tools/tfcompat/seeds.json" "$PWD/../base" "$PWD"
```

Exit code 0 means compatible, 1 means it found a breaking change or a path it could not test, and 2 means the tool could not run.
When you add a provider setting for AWS or Google Cloud, add an entry to `tfcompat/seeds.json`.
[`tfcompat/README.md`](tfcompat/README.md) explains how the check works and what it cannot detect.
