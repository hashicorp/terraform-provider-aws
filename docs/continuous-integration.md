<!-- Copyright IBM Corp. 2014, 2026 -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Continuous Integration

Continuous integration (CI) includes processes that run when you submit a pull request (PR). These processes can be divided into two broad categories: enrichment and testing.

## CI: Enrichment

The focus of this guide is on CI _testing_, but for completeness, we also mention enrichment processes. These include generating the [changelog](changelog-process.md) when a PR is merged, releasing new versions, labeling a PR based on its size and the AWS service it relates to, and adding automated comments to the PR.

These processes will not usually produce the dreaded red X signifying that a PR has failed CI. For this reason, we shift our focus to CI testing.

## CI: Testing Overview

To help place testing performed as part of CI in context, here is an overview of the Terraform AWS Provider's three types of tests.

1. [**Acceptance tests**](running-and-writing-acceptance-tests.md) are end-to-end evaluations of interactions with AWS. They validate functionalities like creating, reading, and destroying resources within AWS.
2. [**Unit tests**](unit-tests.md) focus on testing isolated units of code within the software, typically at the function level. They assess functionalities solely within the provider itself.
3. **Continuous integration tests** (_You are here!_) encompass a suite of automated tests that are executed on every pull request and include linting, compiling code, running unit tests, and performing static analysis.

## Rationale

Continuous integration (CI) plays a pivotal role in maintaining the health and quality of a large project like the Terraform AWS Provider. CI tests are crucial for automatically assessing code changes for compliance with project standards and functionality expectations, greatly reducing the review burden on maintainers. By executing a battery of tests upon each pull request submission, CI ensures that new contributions integrate seamlessly with the existing codebase, minimizing the risk of regressions and enhancing overall stability.

Additionally, these tests provide rapid feedback to contributors, enabling them to identify and rectify issues early in the development cycle. In essence, CI tests serve as a safeguard, bolstering the reliability and maintainability of the project while fostering a collaborative and iterative development environment.

!!! note "GitHub Actions Caching"
    The provider uses a specialized caching strategy to handle the unique challenges of a massive codebase with 500+ active PRs. If you're working on GitHub Actions workflows or experiencing slow CI builds, see [GitHub Actions Caching Strategy](github-actions-caching.md) for details.

## Triggering Acceptance Tests from a Pull Request Comment

!!! note "Maintainers only"
    This feature is restricted to project maintainers. When a comment is posted, a community check runs against the maintainers list. If the commenter is not a maintainer, nothing happens and no feedback is posted. Contributors should continue to run tests [locally](#using-make-to-run-specific-tests-locally) and include the output in the pull request.

Maintainers can trigger the acceptance test suite for a pull request by adding a comment that begins with `/test`. This runs the affected service package's acceptance tests on the internal TeamCity server and posts the results back to the pull request when the run completes. It is implemented by the [`pr-test-trigger.yml`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.github/workflows/pr-test-trigger.yml) workflow.

The comment must _start_ with `/test`. A `/test` that appears later in a comment is ignored.

### Single Service Package Requirement

The trigger inspects the files changed in the pull request and derives the affected service package from paths under `internal/service/<package>`. It only runs when the pull request touches a **single** service package. If the pull request changes more than one service package, the workflow declines to run and instead comments asking that the tests be run manually.

### Options

Options are supplied as `KEY=VALUE` tokens after `/test`, separated by whitespace. Keys are case-insensitive, order does not matter, and values cannot contain spaces.

| Option | Description |
|---|---|
| `PATTERN=<regex>` | Restricts which tests run. The value is passed through to the acceptance test runner as a Go test-name regular expression (equivalent to `go test -run`). Only the following characters are allowed: letters, digits, and `_ . ^ $ / \| \ ( ) -`. Any other character (including spaces) causes the command to be rejected. Combine multiple tests with the `\|` alternation operator, and use `^`/`$` anchors for exact matches. |
| `PARALLELISM=<n>` | Sets the number of concurrent acceptance tests (`ACCTEST_PARALLELISM`). The value must be digits only and cannot exceed `20`; a larger value is rejected. Lower it (for example, `PARALLELISM=1`) to serialize tests that cannot run concurrently, such as those that contend for a shared, account-wide resource. |

Both options can be combined in a single comment.

### Examples

Run all acceptance tests for the pull request's service package:

```text
/test
```

Run only the tests matching a pattern:

```text
/test PATTERN=TestAccRDSInstance_basic
```

Run several specific tests using alternation:

```text
/test PATTERN=TestAccRDSInstance_basic$|TestAccRDSCluster_basic$
```

Serialize the run to avoid contention on a shared resource:

```text
/test PARALLELISM=1
```

Combine a pattern with reduced parallelism:

```text
/test PATTERN=TestAccRDSInstance_ PARALLELISM=5
```

## Using `make` to Run Specific Tests Locally

!!! note
    We've made a great effort to ensure that tests running on GitHub have a close-as-possible equivalent in the Makefile. If you notice a difference, please [open an issue](https://github.com/hashicorp/terraform-provider-aws/issues/new/choose) to let us know.

The Makefile included with the Terraform AWS Provider allows you to run many of the CI tests locally before submitting your PR. The file is located in the provider's root directory and is called `GNUmakefile`. You should be able to use `make` with a variety of Linux-type shells that support `bash`, such as a macOS terminal.

!!! tip
    With the `t` target you can omit `PKG`/`K`: set `T` to the test name and the package is auto-detected, including non-service packages like `internal/conns`. So `make t T=TestAccIAMRole_basic` equals `make t T=TestAccIAMRole_basic PKG=iam`. No match stops with an error; the legacy `TESTS` variable does not auto-detect. See the [Makefile Cheat Sheet](makefile-cheat-sheet.md) for details.

!!! note
    See the [Makefile Cheat Sheet](makefile-cheat-sheet.md) for detailed information about the Makefile.

There are many different tests, and they change often. This guide doesn't cover everything CI does because, as noted above, many of the CI processes enrich the pull request, such as adding labels. If you notice something important that isn't reflected in this documentation, let us know!

!!! note
    Many tests simply exit without error if passing. "No news is good news."

### Before Running Tests

CI tests run on GitHub when you submit a pull request. However, these tests can take a while to complete. If you prefer, you can run most tests locally. Before running tests locally, you need to clone the repository, which you've likely already done if you're working on a PR, and install the necessary tools.

Use the `tools` target to install a variety of tools used by different CI tests:

```console
make tools
```

### Container Engine: Docker or Podman

Some checks, such as `docs-markdown-lint` and `website-link-check-md`, run in containers. They use Docker if it's installed and Podman otherwise. To choose one, set `CONTAINER_ENGINE`:

```console
CONTAINER_ENGINE=podman make ci
```

#### Setting Up Podman on macOS

On macOS, both Docker Desktop and Podman run containers in a Linux virtual machine. A container can only mount a host folder that the virtual machine shares. They share different folders by default:

* [Docker Desktop](https://docs.docker.com/desktop/settings-and-maintenance/settings/#file-sharing): `/Users`, `/Volumes`, `/private`, `/tmp`, and `/var/folders`
* Podman: `/Users`, `/private`, and `/var/folders`. Podman 6 and later also share `$HOME/.config/containers` as `/etc/containers`.

If your clone is outside those folders, such as on an external or secondary volume under `/Volumes`, the checks work with Docker Desktop but fail with Podman:

```console
Error: statfs /Volumes/develop/terraform-provider-aws: no such file or directory
```

To fix this, share the folder that contains your clone. Podman only sets shared folders when it creates a machine, so you need a new one. Using `--volume` replaces the default list, so include the defaults too. The defaults depend on your Podman version; `podman machine init --help` lists them. The examples below use the Podman 6 defaults. For Podman 5, leave out the `/etc/containers` line.

If you don't have a Podman machine yet, [install Podman](https://podman.io/docs/installation), then create and start one:

```console
podman machine init \
  --volume /Users:/Users \
  --volume /private:/private \
  --volume /var/folders:/var/folders \
  --volume "$HOME/.config/containers:/etc/containers" \
  --volume /Volumes:/Volumes
podman machine start
```

If you already have a machine, remove it and create a new one.

!!! warning
    Removing a Podman machine deletes all of its containers, images, and volumes. The checks pull the images they need again on their next run.

To keep the same settings, check them first with `podman machine inspect`. For example, if your machine is rootful, add `--rootful` to `podman machine init`.

```console
podman machine stop
podman machine rm
podman machine init \
  --volume /Users:/Users \
  --volume /private:/private \
  --volume /var/folders:/var/folders \
  --volume "$HOME/.config/containers:/etc/containers" \
  --volume /Volumes:/Volumes
podman machine start
```

To check the setup, run this from the root of your clone. It should print `GNUmakefile`:

```console
podman run --rm -v "$PWD:/repo" docker.io/library/alpine:3 ls /repo/GNUmakefile
```

If every shared folder fails, including those under `/Users`, with an error such as `statfs ...: connection refused`, your Podman installation may be older than the machine image that `podman machine init` downloaded. Update Podman, then create the machine again.

### Running All Available CI Tests

Use the `ci` target to run all the tests listed below:

```console
make ci
```

!!! note
    Depending on your machine, running all the tests can take a long time!

To run most of the tests but exclude the longer-running ones, use the `ci-quick` target. "Quick" may not be _quick_ precisely, but relative to the full `ci` target, it is _quicker_:

```console
make ci-quick
```

Use the `clean-make-tests` target to clean up artifacts left behind by `make` tests, although they should be ignored by Git:

```console
make clean-make-tests
```

### Quick Fixes

Before running CI tests, you can automatically fix many common issues that would cause CI failures.

Use the `quick-fix` target to run multiple fix targets in sequence (copyright headers, formatting, acceptance test linting, import ordering, modern Go patterns, Semgrep auto-fixes, Terraform formatting, and website Terraform formatting):

```console
make quick-fix
```

You can limit fixes to a specific service package with the `PKG` environment variable:

```console
PKG=rds make quick-fix
```

This is particularly useful before committing changes or submitting a pull request to catch and fix issues early.

Use the `quick-fix-core` target to run fixes only on core directories (non-service packages):

```console
make quick-fix-core
```

### Acceptance Test Linting

Acceptance test linting involves thoroughly testing the Terraform configuration associated with acceptance tests. Currently, this process extracts configuration embedded as strings in Go files. However, as we move testing configurations to `.tf` files, linting will involve testing those files for correctness.

Acceptance test linting has two components: `terrafmt` and `tflint`. The `make` tool provides several targets to help with this.

#### Running All Acceptance Test Linting Checks

Use the `acctest-lint` target to run all the acceptance test linting checks using both `terrafmt` and `tflint`:

```console
make acctest-lint
```

#### Limiting Linting to a Specific Service Package

You can limit the test to a service package by using the `PKG` environment variable:

```console
PKG=rds make acctest-lint
```

The command above is equivalent to using `SVC_DIR` with the full relative path:

```console
SVC_DIR=./internal/service/rds make acctest-lint
```

#### `terrafmt`

Use the `testacc-lint` target to run only the `terrafmt` test. This is useful if you want to skip `tflint`, which takes a long time to run:

```console
make testacc-lint
```

Use the `testacc-lint-fix` target to automatically fix issues found by `terrafmt`:

```console
make testacc-lint-fix
```

#### Validate Acceptance Tests with `tflint`

Use the `testacc-tflint` target to run only the `tflint` test. This is useful if you want to skip `terrafmt`:

```console
make testacc-tflint
```

To run `tflint` only against acceptance test configurations in `.tf` files, use the `testacc-tflint-dir` target:

```console
make testacc-tflint-dir
```

To run `tflint` only against embedded configurations, use the `testacc-tflint-embedded` target:

```console
make testacc-tflint-embedded
```

### CHANGELOG Misspell / misspell

Use the `changelog-misspell` target to spellcheck the CHANGELOG:

```console
make changelog-misspell
```

!!! note
    Install [tools](#before-running-tests) before running this check.

### Copyright Checks / headers check

This CI check simply checks to make sure after running the tool, no files have been modified. No modifications signifies that everything already has the proper header.

Use the `copyright` target to add the appropriate copyright headers to all files:

```console
make copyright
```

!!! note
    Install [tools](#before-running-tests) before running this check.

### Dependency Checks / go_mod

Dependency checks include a variety of tests including who should edit certain types of files. The test that generally trips people up is `go_mod`.

Use the `deps-check` target to make sure that the Go mods files are tidy. This will also install the version of Go defined in the `.go-version` file in the root of the repository.

```console
make deps-check
```

### Documentation Checks

"Documentation" is the context of these checks is the documentation found in the `docs/` directory of the provider. This include contributor and related guides. This is developer-facing unlike the [Website](#website-checks) checks.

#### markdown-link-check

Use the target `docs-link-check` to check links found in the contributor documentation:

```console
make docs-link-check
```

!!! note
    Install [Docker](https://docs.docker.com/desktop/install/mac-install/) or [Podman](https://podman.io/docs/installation) to run this check.

#### markdown-lint

Use the target `docs-markdown-lint` to lint the contributor documentation:

```console
make docs-markdown-lint
```

!!! note
    Install [Docker](https://docs.docker.com/desktop/install/mac-install/) or [Podman](https://podman.io/docs/installation) to run this check.

#### misspell

Use the target `docs-misspell` to spellcheck the contributor documentation:

```console
make docs-misspell
```

!!! note
    Install [tools](#before-running-tests) before running this check.

### golangci-lint Checks

golangci-lint checks runs a variety of linters on the provider's code. This is done in two stages with the first stage acting as a gatekeeper since subsequent stages takes considerably longer to run.

Before running these checks locally, you need to install golangci-lint locally. This can be done in [several ways](https://golangci-lint.run/welcome/install/#local-installation) including using Homebrew on macOS:

```console
brew install golangci-lint
```

Use the target `golangci-lint` to run all checks sequentially:

```console
make golangci-lint
```

You can limit the checks to a specific service package. For example:

```console
PKG=rds make golangci-lint
```

#### 1 of 5

Use the `golangci-lint1` target to run only the first step of these checks:

```console
make golangci-lint1
```

#### 2 through 5 of 5

Use the `golangci-lint2`, `golangci-lint3`, `golangci-lint4`, or `golangci-lint5` targets to run subsequent steps of these checks:

```console
make golangci-lint2
make golangci-lint3
make golangci-lint4
make golangci-lint5
```

!!! tip
    Running the second step against the entire codebase often takes the longest of all CI tests. If you're only working in one service package, you can save a lot of time limiting the scan to that service:

```console
PKG=rds make golangci-lint2
```

#### govulncheck

Use the target `govulncheck` to report known vulnerabilities that affect Go code:

```console
make govulncheck
```

!!! note
    Install [tools](#before-running-tests) before running this check.

### GoReleaser CI / build-32-bit

GoReleaser CI build-32-bit ensures that GoReleaser can build a 32-bit binary. This check catches rare but important edge cases. Currently, we do not offer a `make` target to run this check locally.

### Makefile and Documentation Alignment

This check validates that the `GNUmakefile`, its `.PHONY` list, the [Makefile Cheat Sheet](makefile-cheat-sheet.md), and this Continuous Integration document stay in sync. It is implemented by the [`makelign`](https://github.com/hashicorp/terraform-provider-aws/tree/main/tools/makelign) tool.

It catches issues such as a target rule that was added without being included in `.PHONY`, a `.PHONY` entry that no longer matches any rule (often a typo), and cheat-sheet rows that reference targets that were renamed or removed.

Use the `makefile-lint` target to run the check:

```console
make makefile-lint
```

### Go Fix Check

This check ensures that code uses current idiomatic Go. It runs `go fix -diff ./...`, which uses the fixers built into the Go toolchain (`go tool fix help` lists them) and fails if any fixes apply.

Use the `fix-check` target to run the check on all packages, or limit it to a service package with `PKG`:

```console
make fix-check
make fix-check PKG=ec2
```

In CI, the check is split across parallel jobs using round-robin sharding by package. To reproduce a specific shard locally, use the `go-fix-check-shard` target:

```console
make go-fix-check-shard SHARD=0 TOTAL_SHARDS=4
```

Use the `fix` target to automatically apply fixes to all packages, or limit it to a service package with `PKG`:

```console
make fix
make fix PKG=ec2
```

The legacy `modern-check`, `modern-fix`, and `modern-fix-core` targets are aliases for `fix-check`, `fix`, and `fix-core`.

Temporarily, CI also runs the standalone [`modernize`](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/modernize) command for analyzers that the current Go release's `go fix` doesn't include yet (`importcomment`, `reflecttypeassert`, `slicesclip`). The step only runs analyzers that `go tool fix help` doesn't list, and it skips itself once `go fix` includes all of them. If it fails, the error message shows the command to apply the fixes.

### PR Target Check

This check ensures that the `pull_request_target` event is only used in approved workflows. Unlike `pull_request`, which runs workflows against the pull request’s changes, `pull_request_target` runs against the base branch. This can cause issues to go undetected if the workflow is intended to validate the pull request itself. Restricting its use helps ensure that CI checks reflect the actual content of proposed changes.

Use the `pr-target-check` target to run the check:

```console
make pr-target-check
```

### Provider Checks

Provider checks are a suite of tests that ensure Go code functions and markdown is correct.

#### go-build

This check determines if the code compiles correctly, there are syntax errors, or there are any unresolved references.

There are two ways to run this check that are basically equivalent.

Use the `go-build` target to build the provider using `go build`, installing the provider in the `terraform-plugin-dir` directory:

```console
make go-build
```

Similarly, use the `build` target to install the provider binary locally using `go install`:

```console
make build
```

#### go_generate

`go_generate` checks to make sure nothing changes after you run the code generators. In other words, generated code and committed code should be in sync or we'll say, "bye bye bye."

Use the `gen-check` target to run the check:

```console
make gen-check
```

Use the `gen` target to run all the generators associated with the provider. Unless you're working on the generators or have inadvertently edited generated code, there should be no changes to the codebase after the generators finish:

```console
make gen
```

The full run covers every package plus the provider-level and sweeper generators, and can take several minutes. When your change is confined to a single service (for example, editing annotations or registering a new resource in an existing service), scope generation to that package with `PKG`/`K`:

```console
make gen PKG=<service>
```

Scoped generation runs only that service's generators (equivalent to `go generate ./internal/service/<service>/...`). It does not run the provider-level (`./internal/provider/...`) or sweeper generators, so changes that affect provider-level registration — such as adding a new service — still require the full `make gen`.

If you changed anything under `internal/generate/` (templates or generator code), scoped `make gen PKG=<service>` is insufficient — run the full `make gen`, since generator changes affect every service.

!!! note
    While running the generators, you may see hundreds or thousands of code changes as `make` and the generators delete and recreate files.

#### go_test

`go_test` compiles the code and runs all tests except the [acceptance tests](running-and-writing-acceptance-tests.md). This check may also find higher level code errors than building alone finds.

Use the `test` target to run unit tests. The target automatically detects whether you're testing a single service or the full codebase and optimizes accordingly (including macOS/CrowdStrike optimizations):

```console
make test
```

You can limit `test` to a single service package with the `PKG` environment variable:

```console
PKG=rds make test
```

!!! note
    `test` and `golangci-lint2` are generally the longest running checks and, depending on your computer, may take considerable time to finish.

#### test-shard (CI only)

In CI, unit tests are distributed across multiple parallel jobs using round-robin sharding. This is handled automatically by GitHub Actions and is not typically needed for local development.

If you need to test a specific shard locally (e.g., for debugging CI failures), use the `test-shard` target:

```console
make test-shard SHARD=0 TOTAL_SHARDS=4
```

#### import-lint

`import-lint` uses [impi](https://github.com/pavius/impi) to make sure that imports in Go files follow the order of _standard_, _third party_, and then _local_. Besides neatness, enforcing the order helps avoid meaningless Git differences. In earlier days of Go, it was possible to order imports more freely. This check may no longer be needed but we need additional verification.

To run this check locally, you will need to install `impi`, which is done as part of `make tools`.

Use the `import-lint` target to run `impi` with the appropriate parameters:

```console
make import-lint
```

#### markdown-lint

`markdown-lint` can be a little confusing since it shows up in CI in three different contexts, each performing slightly different checks:

1. Provider Check / markdown-lint (this check)
2. Documentation Checks / markdown-lint
3. Website Checks / markdown-lint

This particular check uses [markdownlint](https://github.com/DavidAnson/markdownlint) to check all Markdown files in the provider except those in `docs` and `website/docs`, the CHANGELOG, and an example.

Use the `provider-markdown-lint` target to run this test:

```console
make provider-markdown-lint
```

!!! note
    Install [Docker](https://docs.docker.com/desktop/install/mac-install/) or [Podman](https://podman.io/docs/installation) to run this check.

#### Swiss Shepherd

Swiss Shepherd checks provider documentation for quality and consistency against the provider's schema.

The provider keeps two Swiss Shepherd configurations side by side under `.ci/`:

- `.ci/swissshepherd-weak.hcl` is the working configuration. It carries the AWS-specific type definitions and bylines plus per-resource exceptions (`ignore_*` lists) so a run against today's documentation is clean. The `swissshepherd` and `swissshepherd-refresh` targets, and CI, all use this file. New work should not grow these exception lists; fixing the underlying documentation is the goal.
- `.ci/swissshepherd-full.hcl` carries the same type definitions but omits the per-resource exceptions, so a run reports every finding the linter can produce. The `swissshepherd-count` target uses this file. The resulting count gives a sense of how much documentation work remains before every rule can run unconditionally.

!!! note
    Install [tools](#before-running-tests) before running this check.

Use the `swissshepherd` target to run the standard checks:

```console
make swissshepherd
```

Use the `swissshepherd-count` target to count all findings:

```console
make swissshepherd-count
```

Use the `swissshepherd-refresh` target to run checks and refresh the cached provider schema. This takes a few minutes, but only needs to be run when:

- You do not yet have a cached JSON schema locally.
- The provider's schema has changed (for example, after pulling new commits or merging `origin/main`).

If a local Swiss Shepherd run reports errors that don't seem right, the cached schema is most likely stale; refreshing it usually resolves the issue. CI always builds a fresh schema, so this only affects local runs.

```console
make swissshepherd-refresh
```

#### Sweeper Functions Not Linked

This check builds the Terraform AWS Provider in two different configurations, with sweepers and without, to make sure sweepers are properly included or excluded from the builds. The normal build you would receive from the Terraform Registry does not include sweepers and this ensures they aren't accidentally included.

Use the `sweeper-check` target to run both tests:

```console
make sweeper-check
```

You can also run the checks separately.

Use the `sweeper-linked` target to ensure sweeper are included in a sweeper build:

```console
make sweeper-linked
```

Use the `sweeper-unlinked` target to ensure sweeper are not included in a normal build:

```console
make sweeper-unlinked
```

### ProviderLint Checks / providerlint

ProviderLint checks for a variety of best practices. For more details on specific checks and errors, see [providerlint](https://github.com/hashicorp/terraform-provider-aws/tree/main/.ci/providerlint).

Use the `provider-lint` target to run the check just as it runs in CI:

```console
make provider-lint
```

### Semgrep Checks

We use [Semgrep](https://github.com/semgrep/semgrep) for many types of checks and cannot describe all of them here. They are broken into rough groupings for parallel CI processing, as described below.

To locally run Semgrep checks using `make`, you'll need to install Semgrep locally. On macOS, you can do this easily using Homebrew:

```console
brew install semgrep
```

#### Code Quality Scan

This scan looks for a hodgepodge of issues, best practices, and problems we've found over the years.

Use the `semgrep-code-quality` target to run the same check CI runs:

```console
make semgrep-code-quality
```

You can limit the scan to a service package by using the `PKG` environment variable:

```console
PKG=rds make semgrep-code-quality
```

#### Constants Check

This scan flags string literals in service code that should use a constant from the `names` package (for example, `"arn"` should be `names.AttrARN`). The rules are generated from `names/data/names_data.hcl` and similar sources, so they grow as the codebase evolves.

Use the `semgrep-constants` target to run the same check CI runs:

```console
make semgrep-constants
```

You can limit the scan to a service package by using the `PKG` environment variable:

```console
PKG=rds make semgrep-constants
```

To apply the recommended fixes automatically, use `semgrep-fix-constants`:

```console
make semgrep-fix-constants
```

#### Naming Scan Caps/AWS/EC2

Idiomatic Go uses [_mixed caps_](naming.md#mixed-caps) for multiword names, not camel case. In camel case, a name with the words "SMTP thing" would be `SmtpThing`. This is wrong in Go. In mixed caps, and therefore idiomatic Go, `SMTPThing` is correct. This scan ensures that many acronyms and initialisms are capitalized correctly in code.

Use the `semgrep-naming-cae` target to run the same check CI runs:

```console
make semgrep-naming-cae
```

You can limit the scan to a service package by using the `PKG` environment variable:

```console
PKG=rds make semgrep-naming-cae
```

#### Service Name Scan A-Z

This scan ensures that AWS service names are used fairly consistently from one service package to the next.

Use the `semgrep-service-naming` target to run the same check CI runs:

```console
make semgrep-service-naming
```

You can limit the scan to a service package by using the `PKG` environment variable:

```console
PKG=rds make semgrep-service-naming
```

#### Test Configs Scan

This scan checks for consistency in naming of test-related functions.

Use the `semgrep-naming` target to run the same check CI runs:

```console
make semgrep-naming
```

You can limit the scan to a service package by using the `PKG` environment variable:

```console
PKG=rds make semgrep-naming
```

### Shell Linting / shellcheck

Use the `shellcheck` target to lint shell scripts with ShellCheck:

```console
make shellcheck
```

### Skaff Checks / Compile skaff

Use the `skaff-check-compile` target to test building Skaff:

```console
make skaff-check-compile
```

### Swiss Shepherd Checks

Swiss Shepherd checks provider documentation for quality and consistency.

Use the `swissshepherd` target to run the standard checks:

```console
make swissshepherd
```

Use the `swissshepherd-count` target to count all findings:

```console
make swissshepherd-count
```

Use the `swissshepherd-refresh` target to run checks and refresh cached schemas:

```console
make swissshepherd-refresh
```

### Website Checks

These checks help ensure that user-facing documentation on the website is correct.

#### markdown-link-check-a-h-markdown

Use the target `website-link-check-markdown` to check links found in the website:

```console
make website-link-check-markdown
```

!!! note
    Install [Docker](https://docs.docker.com/desktop/install/mac-install/) or [Podman](https://podman.io/docs/installation) to run this check.

#### markdown-link-check-i-z-markdown

This range is also checked as part of the "a-h" check above.

#### markdown-link-check-md

Use the target `website-link-check-md` to check links found in the website:

```console
make website-link-check-md
```

!!! note
    Install [Docker](https://docs.docker.com/desktop/install/mac-install/) or [Podman](https://podman.io/docs/installation) to run this check.

#### markdown-lint

Use the target `website-markdown-lint` to lint the website documentation:

```console
make website-markdown-lint
```

!!! note
    Install [Docker](https://docs.docker.com/desktop/install/mac-install/) or [Podman](https://podman.io/docs/installation) to run this check.

#### misspell

Use the target `website-misspell` to spellcheck the documentation:

```console
make website-misspell
```

!!! note
    Install [tools](#before-running-tests) before running this check.

#### terrafmt

Use the target `website-terrafmt` to check formatting of Terraform configuration in documentation:

```console
make website-terrafmt
```

!!! note
    Install [tools](#before-running-tests) before running this check.

#### tflint

Use the target `website-tflint` to check formatting of Terraform configuration in documentation:

```console
make website-tflint
```

!!! note
    Install [tools](#before-running-tests) before running this check.

### Workflow Linting / actionlint

This check uses ShellCheck at all severity levels in GitHub Actions workflow scripts.

Use the `gh-workflow-lint` target to perform the check:

```console
make gh-workflow-lint
```

!!! note
    Install [tools](#before-running-tests) before running this check.
    ShellCheck must be available on `PATH`.

## Naming Checks

The Naming Checks workflow validates that test function names follow Go naming conventions.

### Test Naming

Test functions should follow the pattern `TestAccResource_MiddleSegment_finalSegment` where:

- Middle segments use UpperCase (e.g., `List`, `DefaultTags`)
- The final segment uses lowerCamelCase (e.g., `basic`, `emptyMap`, `regionOverride`)

This check currently validates:

- Generated test files (`*_gen_test.go`)
- List resource test files (`*_list_test.go`)

Use the `test-naming` target to run the same check CI runs:

```console
make test-naming
```

### YAML Linting / yamllint

YAMLlint checks the validity of YAML files.

To run YAMLlint locally using `make`, you'll need to install it locally. On macOS, you can install it using Homebrew:

```console
brew install yamllint
```

Use the `yamllint` target to perform the check:

```console
make yamllint
```

### Terraform Formatting / terraform fmt

This check ensures that all `.tf`, `.tfvars`, `.tftest.hcl`, and `.tfquery.hcl` files in the repository are properly formatted using `terraform fmt`.

Use the `terraform-fmt` target to format all Terraform files:

```console
make terraform-fmt
```

!!! note
    Install [Terraform](https://developer.hashicorp.com/terraform/install) to run this check. On macOS, you can use Homebrew:

```console
brew tap hashicorp/tap
brew install hashicorp/tap/terraform
```
