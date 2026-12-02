# Review instructions

Compatibility is the thing this repository can least afford to get wrong:
people apply configurations and state they wrote months ago, unattended, gated
on `terraform plan -detailed-exitcode`. So every pull request is reviewed for
breaking changes first and everything else second.

## The rule

Treat the base branch as released. A provider has three things to stay
compatible with: the configurations people wrote, the state Terraform recorded
for them under the old provider, and what an apply did. A breaking change is
anything that makes one of those work worse with a provider built from the head
than with one built from the base. Report each one as a blocking finding at the
highest severity you have (Important, fix before merge), never as a nit, one
finding per break, whatever the version number says and however intentional
the change looks. A `!` in the title or a `BREAKING CHANGE:` note does not
lower that: a declared break costs Terraform users just as much, so it gets the
same finding, with the compatible alternative spelled out. Shipping one anyway
is the maintainers' call; review makes sure it is never the easy path. The
only exceptions are the [two allowed cases](#two-allowed-cases) below.

## What counts

Examples, not a closed list: if an existing user is worse off, it counts.

- **The configuration is no longer valid.** A resource type, data source,
  argument or attribute removed or renamed rather than deprecated; optional
  made required, or a required one added; a type or shape changed (string to
  number, list to set, one object to a list, attribute `x = {}` to block
  `x {}`); validation narrowed (a value dropped from an enum, matching made
  case-sensitive, a new length, range, pattern or cross-attribute rule,
  `ValidateConfig` or `ModifyPlan` rejecting a value); a value newly required
  to be known at plan time; a referenced computed or data source attribute
  removed, retyped or made unreadable; an attribute made sensitive (outputs
  that expose it fail; mild, but say so).
- **The same configuration plans differently.** Replacement forced
  (`RequiresReplace` added or its condition widened, `ModifyPlan` requiring
  it); an update, or a diff that never converges (a default added, changed or
  removed, `Computed` dropped, normalization changed); `Read` turning the same
  API response into different state.
- **Existing state no longer reads, or reads as something else.** Terraform
  keeps every value the old provider returned in the state file and hands it
  to the new provider on the next plan, decoded against the new schema. An
  attribute retyped or reshaped without a schema `Version` bump and a
  `StateUpgrader` can fail that decode for every existing resource, or decode
  into something else; a `Version` raised without an upgrader from every
  earlier version fails it outright; an upgrader that drops or reinterprets a
  value corrupts state quietly. A changed `id` format makes `Read` miss the
  resource, so it falls out of state and is created a second time; a changed
  import ID format breaks `import` blocks and runbooks. Root outputs, and the `terraform_remote_state`
  consumers behind them, read these stored values too, so a renamed or retyped
  attribute breaks configurations that never mention the resource.
- **The same plan applies differently.** Nothing in CI sees this class; users
  meet it in production. A value sent to a different API field or endpoint, or
  a request body that changed shape; credential and endpoint resolution changed
  (the precedence among `api_key`, `auth_token`, `profile` and the
  `ANTHROPIC_*` variables, a variable no longer read, a check on which
  organization or workspace the credentials act in added or dropped, base URL
  handling); `Delete` no longer treating a 404 as done, or `Read` no longer
  dropping a resource that is gone.
- **Requirements rise.** The minimum Terraform version or plugin protocol
  (`terraform-registry-manifest.json`), the registry address, the platforms in
  the release build, a dependency bump that changes behaviour on the wire.

Not breaking: additions (a resource, data source, optional argument, computed
attribute, accepted value), widened validation, required made optional,
replacement relaxed to an update, a deprecation that keeps the behaviour,
behaviour reachable only through something new, a fix for what failed for
everyone (one that only moves the error earlier is the first allowed case
below), and changes confined to `docs/` (rendered from the schema
descriptions by `scripts/generate-docs`), `examples/`, tests, CI, `tools/`,
`scripts/`, message wording or debug logs. Mild cases get a nit rather than
silence: a new default that makes every resource plan one update, or
`UseStateForUnknown` dropped from a computed attribute.

## Two allowed cases

Two kinds of change match the list above and are still not blocking. Each has
conditions, and the pull request has to show that they hold. Where a condition
is not met or not shown, the change is a break like any other, and so is any
part of it that goes further than its case covers.

**An error moved from apply to plan.** A new plan-time error (a validator,
`ValidateConfig`, `ModifyPlan`) is allowed when every plan it rejects is one
whose apply already fails on the base. Nobody had that configuration working;
they now hear about it earlier. A `terraform plan` gate that passed now fails,
and the error holds up the rest of the workspace until the configuration is
fixed; that cost is accepted, because the apply behind it never succeeded.
Check that:

- The apply fails for everyone. A limit that differs by organization, platform
  or enabled feature does not qualify.
- The pull request shows the failure on the base: the configuration and the
  API's error, or a test that pins it.
- The error is raised only on a plan that would send the failing request.
  Terraform also validates the configuration of an imported resource whose
  block leaves the argument or nested block out, and validates under
  `plan -generate-config-out` and `plan -destroy`, and a value can be unknown
  at plan time. All of those must go on working as they do on the base, which
  can mean raising the error from `ModifyPlan`, where the planned action is
  known, rather than from a validator.

**A break that comes with a state migration.** A resource type may be renamed,
or one of its attributes may change type, shape or name, when the same pull
request migrates existing state, so that a resource created under the base
still plans, applies and destroys under the head: a schema `Version` bump and a
`StateUpgrader` for a changed attribute, `MoveState` for a renamed resource
type. Data sources and the provider block have no state to migrate, so this
case never covers them. Users may still have to edit their configuration, and
every `Version` bump has two side effects: `terraform state show` fails until
the first apply, and an older provider cannot read state the new one has
written. All of that is allowed too. Review the migration rather than blocking
the change. Check that:

- There is an upgrader from every earlier `Version`, not only the latest.
- Every stored value arrives with the same meaning; none is dropped or
  reinterpreted.
- A checked-in test runs the migration on state as the base writes it, and the
  pull request shows, by a test or by Terraform runs it describes, that such
  state reaches an empty plan once the configuration is updated, and a destroy
  that works.
- The pull request says what is left for the user to do, such as the edit to
  their configuration or a `moved` block, in words that can go in the release
  notes.

This covers the migrated type or attribute and the configuration edit that goes
with it, and nothing else in the pull request. No migration helps with narrowed
validation, a forced replacement or a different request at apply, so those stay
blocking.

## Secrets

A credential must not reach the state file or a saved plan. `Sensitive` alone
only hides a value in plan output: Terraform still stores it. So hand-written
code that adds an attribute carrying a credential must make it write-only: a
`<name>_wo` attribute with `WriteOnly` set, and a `<name>_wo_version` sibling
that says when to send it again. Report a stored credential as a blocking
finding, Important like a breaking change, unless the pull request says why it
cannot be write-only. A finding here names this section instead of a break
class and needs no `tools/tfcompat` case.

## Where to look

CI's `breaking-changes` job (`tools/tfcompat`; see `tools/README.md`) has
Terraform validate, plan and plan to destroy the same configurations and state
under the base and the head, and fails on anything the head treats worse.
Report a break even when the job should catch it too, and spend most of your
effort where it is blind: everything that happens while talking to the API
(`Configure`, `Create`, `Read`, `Update`, `Delete`, `ImportState`; read the
models' `json` tags and marshalling, not only the schema), value rules whose
limits never show in an error message (regular expressions, custom validators,
semantic equality), `RequiresReplaceIf` and `ModifyPlan` conditions that depend
on particular values or on one field changing alone, the contents of files the
provider reads, state upgraders, import parsing, sensitivity, and version
gates.

The job knows nothing of the two allowed cases and has no allowlist, so it is
often red on them. Read its findings rather than taking a red run to mean a
break, or a green one to mean the conditions hold. It never applies, so it
cannot tell that the base's apply failed, and it reports a moved error as
`rejected`. It plans the base's state under the head, so a missing upgrader
shows as `rejected` at the `live` stage, with an error about reading or
upgrading state; but it also gives the head the base's configurations, so a
changed type, shape or name is reported however good the migration is. Match
every finding to the declared change by resource type and path, and report any
that is left over. The evidence that a migration works is what the pull request
shows, not this job.

## What to write

Name the resource type and attribute path, the class above, and what an
existing user sees in Terraform's terms: the validate or plan error, the state
decode error, `# forces replacement`, a plan that is never clean, or a silent
change at apply. Add the smallest
configuration written against the base that shows it when that is not
obvious, and the compatible alternative when there is one: deprecate first,
accept both spellings for a release, add a state upgrader, narrow the
condition, keep the old default.

Then say whether the `breaking-changes` job caught it. If it did not, the fix
is not complete until `tools/tfcompat` catches it too: ask for the check to be
added there, with a row in its mutation table (`tfcompattest/toy_test.go`)
showing the class is now caught, in the same pull request or a follow-up.
Where the job cannot see the class at all, because it happens while talking
to the API, ask for a provider test instead. A break that review finds and
the tooling never learns is one a user finds next time.

For an allowed case, file no finding for the change itself. Leave a note that
does not block, saying which case it is, what the pull request shows for each
condition, and which of the job's findings it accounts for. A condition that is
not met or not shown gets the usual blocking finding, naming the condition.
Neither case needs a new `tools/tfcompat` row.
