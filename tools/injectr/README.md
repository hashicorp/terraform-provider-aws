# injectr
<!-- Copyright IBM Corp. 2014, 2026 -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

A utility that maps each Terraform resource and data source to the AWS SDK calls and IAM permissions its handlers need,
and documents them. It combines the AWS SDK calls found by static analysis of the provider with the operations
listed in the [AWS Service Reference](https://docs.aws.amazon.com/service-authorization/latest/reference/service-reference.html).

Each run:

- Analyzes the service packages under `-root` to find every resource and data source and the AWS SDK calls its handlers make.
- Syncs the AWS Service Reference files to `tools/injectr/service-data/`, unless `-skip-sync` is set.
- Maps each SDK call to the IAM actions it requires and writes `permissions_map.json`.
- With `-file`, `-service`, or `-all`, adds an `## IAM Permissions` section to the selected resource and data source docs.

The logic, including each step's details and limitations, is in [`internal/generate/injectr`](../../internal/generate/injectr/README.md).

## Usage

Install `injectr` with `make tools`, and ensure the Go binary directory is on your `PATH`. From the repository root, generate the permissions map with:

```bash
make injectr
```

Pass options with `INJECTR_ARGS`. To inject IAM permissions into all resource and data source docs:

```bash
make injectr INJECTR_ARGS="-all"
```

To summarize documentation changes without writing them, show individual changes, or select a specific service:

```bash
make injectr INJECTR_ARGS="-all -dry-run"
make injectr INJECTR_ARGS="-all -dry-run -verbose"
make injectr INJECTR_ARGS="-service sns"
```

To skip checking for updated service reference files, e.g. when re-running after a recent sync:

```bash
make injectr INJECTR_ARGS="-skip-sync -service sqs,sns"
make injectr INJECTR_ARGS="-skip-sync -file website/docs/r/sqs_queue.html.markdown,website/docs/d/sqs_queue.html.markdown"
```

## Options

By default, only errors are logged. Use `-verbose` to show warnings, progress, statistics (including unresolved SDK call counts by reason for every affected package), and individual documentation changes. A `-dry-run` always reports a documentation summary to standard output, even without `-verbose`; if no docs are selected, the summary says so. Logs are written to standard error. Some analysis warnings describe SDK calls that could not be followed and are not recorded in `permissions_map.json`; use `-verbose` to see them.

- `-verbose` - Show warnings, progress, statistics, and individual documentation changes (default: `false`)

### Paths

Relative paths are relative to the current working directory. The defaults assume the repository root.

- `-root DIR` - Path to the root of the repository, whose service packages are analyzed and whose docs are updated (default: `.`)
- `-permissions-file FILE` - Path of the permissions map JSON file to write (default: `permissions_map.json`)
- `-serviceref-dir DIR` - Directory to download service reference files to (default: `tools/injectr/service-data`)
- `-serviceref-index-file FILE` - Path of the service reference cache file (default: `tools/injectr/service-urls-cache.json`)

### Service reference sync

- `-skip-sync` - Use the existing service reference files without checking for updates (default: `false`)

### Doc insertion

Docs are only changed when at least one of `-file`, `-service`, or `-all` is set.

- `-file FILES` - Comma-separated docs to add IAM permissions to, relative to `-root`
- `-service NAMES` - Comma-separated service packages to add IAM permissions to, e.g. `s3,sqs`
- `-all` - Add IAM permissions to every resource and data source doc (default: `false`)
- `-dry-run` - Summarize doc changes without writing them; use `-verbose` to see individual changes. The permissions map is still written and service references are still synced unless `-skip-sync` is set (default: `false`)

## Output

- `permissions_map.json` (`-permissions-file`) - Every resource and data source, with each handler's AWS SDK calls (`sdk_calls`), IAM permissions (`iam_permissions`), and any SDK calls that couldn't be mapped (`unresolved_sdk_calls`). Written on every run, including dry runs. See [Permissions map format](../../internal/generate/injectr/README.md#permissions-map-format).
- `tools/injectr/service-data/` (`-serviceref-dir`) and `tools/injectr/service-urls-cache.json` (`-serviceref-index-file`) - The downloaded service reference files, and the index of what was fetched. Updated unless `-skip-sync` is set.
- `website/docs/r/*.html.markdown` and `website/docs/d/*.html.markdown` - The selected docs, with an `## IAM Permissions` section at the end. Re-running updates the section in place. For example:

```markdown
## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `s3:GetBucketTagging`

### Write (`apply`)

- `s3:CreateBucket`
- `s3:GetBucketTagging`
```

A dry run writes a summary of the documentation changes to standard output, e.g. `Docs (dry run): inserted: 6, no doc file: 1, no permissions: 1`. Logs are written to standard error.
