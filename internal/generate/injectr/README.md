# injectr
<!-- Copyright IBM Corp. 2014, 2026 -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

The library behind the [`injectr`](../../../tools/injectr/README.md) command. It maps each Terraform resource and data
source to the AWS SDK calls and IAM permissions its handlers need, and documents them. See the
[`injectr` README](../../../tools/injectr/README.md) for usage.

## Files

- `sdkmap.go` - `MapSDKCalls` analyzes the service packages and finds the AWS SDK calls made by each resource and data source. See [SDK call analysis](#sdk-call-analysis).
- `serviceref.go` - `SyncServiceRefs` downloads the AWS Service Reference files, and `LoadServiceRefs` parses them. See [Service reference sync](#service-reference-sync).
- `permissions.go` - `GeneratePermissionsMap` maps each SDK call to its IAM actions using the service reference data, and writes `permissions_map.json`. See [IAM permission mapping](#iam-permission-mapping).
- `docs.go` - `InsertIAMPermissions` adds the `## IAM Permissions` section to resource and data source docs. See [Documentation insertion](#documentation-insertion).
- `model.go` - The `permissions_map.json` types: built by `MapSDKCalls`, extended by `GeneratePermissionsMap`, and read by `InsertIAMPermissions`. See [Permissions map format](#permissions-map-format).

## SDK call analysis

`MapSDKCalls` is static analysis that finds the AWS SDK calls made by each resource's and data source's handlers:

- Identify `conns.AWSClient` methods that return AWS SDK service clients and index service packages.
- Find `@SDKResource`, `@SDKDataSource`, `@FrameworkResource`, and `@FrameworkDataSource` factory functions.
- Follow each resource's CRUD, import, and `CustomizeDiff` (SDKv2) or `ModifyPlan` (Framework) handlers to record AWS SDK calls. For data sources, follow only `Read`.
- Include tag-interceptor operations for tagged resources and data sources.
- Return the results as a [`PermissionsMap`](model.go).

It writes no files. Analysis warnings are logged.

### Limitations

- S3 calls made through the AWS SDK's [`feature/s3/manager`](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/feature/s3/manager) package aren't tracked. For example, the `aws_s3_object` and `aws_s3_bucket_object` uploads (`s3.PutObject` and the multipart upload operations) are missing from their `create` and `update` entries.
- Tag listers and updaters shared by several resource types, e.g. the IAM and S3 `ListTags` and `UpdateTags`, are narrowed to a resource's or data source's type only where they, or a function they pass it to, use `switch resourceType` with string literal cases. Any other branching on the resource type is analyzed as a whole, so the `tags` entry includes the SDK calls for every resource type that shares them.
- Only service packages are analyzed. When an AWS SDK client is passed to a function in any other package, e.g. an SDK waiter, an SDK presign client, or the S3 transfer manager, the operations it calls aren't tracked; a warning is logged.
- Calls through an interface, including one embedded in a Framework resource or data source type, include every implementation in the package. For example, `aws_vpc_security_group_ingress_rule` and `aws_vpc_security_group_egress_rule` include each other's SDK calls.
- Framework ephemeral resources, actions, list resources, attribute-level `PlanModifiers`, and resource and data source methods other than those described above (e.g. `ValidateConfig`) aren't analyzed.

## Service reference sync

`SyncServiceRefs` keeps a directory of [AWS Service Reference](https://docs.aws.amazon.com/service-authorization/latest/reference/service-reference.html) files up to date:

- Fetch the list of service reference files. An empty or invalid list fails the sync without changing anything.
- Download, as `<service>.json`, each service that is new, missing, or modified since the last sync. A file is replaced only by a valid service reference.
- Delete the files of services no longer listed.
- Write the index of fetched services, which records each service's modification time, for the next sync.

`LoadServiceRefs` parses every file's `Operations` and the IAM actions each requires.

## IAM permission mapping

`GeneratePermissionsMap` adds IAM permissions to a `PermissionsMap` from `MapSDKCalls` and writes it as JSON:

- Index each operation by its Boto3 client, ignoring dashes, and operation name.
- Map each SDK call's AWS SDK for Go v2 package to its Boto3 client, e.g. `elasticloadbalancingv2` to `elbv2`. Packages whose names differ are listed in `boto3ClientAliases`.
- Set each function reference's `iam_permissions` to the sorted, deduplicated IAM actions of its SDK calls.
- List calls that can't be mapped in `unresolved_sdk_calls` with the reason: `service-has-no-operations`, `operation-not-found`, or `no-iam-actions`.

Statistics, including unresolved calls by package, are logged.

## Documentation insertion

`InsertIAMPermissions` adds an `## IAM Permissions` section to the selected docs in `website/docs/r` and `website/docs/d`:

- List the permissions needed to plan (`read`, `customize_diff`, `modify_plan`, `import`, and tags list) under `` ### Read (`plan`) ``.
- For resources, list those plus `create`, `update`, `delete`, and tags update under `` ### Write (`apply`) ``.
- Replace an existing section in place, removing duplicates, or append one to the end of the doc. Remove the section if there are no permissions.
- Ignore headings in code blocks, and write a file only if it changes.

In a dry run, it writes a summary of the changes instead.

## Permissions map format

`permissions_map.json` is a JSON object with two keys:

| Field | Type | Description |
| --- | --- | --- |
| `resources` | array of objects (resource) | Resources annotated with `@SDKResource` or `@FrameworkResource`. Empty when none are found. |
| `dataSources` | array of objects (data source) | Data sources annotated with `@SDKDataSource` or `@FrameworkDataSource`. Empty when none are found. |

```json
{
  "resources": [],
  "dataSources": []
}
```

### Resource object

| Field | Type | Description |
| --- | --- | --- |
| `service` | string | Service package name. |
| `resource_type` | string | Terraform resource type. |
| `plugin_type` | string | Terraform plugin library: `SDKv2` or `Framework`. |
| `expr` | string | Annotated resource factory expression. |
| `location` | string | Factory declaration location, as a repository-relative `file:line`. |
| `create`, `read`, `update`, `delete` | object (function reference) | CRUD handler. Omitted when not set or not declared in a service package. |
| `customize_diff` | object (function reference) | SDKv2 CustomizeDiff handler. Omitted when not set. |
| `modify_plan` | object (function reference) | Framework `ModifyPlan` method, the CustomizeDiff equivalent. Omitted when not set. |
| `import` | object (function reference) | Custom importer. Omitted when absent or passthrough only. |
| `tags` | object (tags) | Tag handlers used by the tags interceptor. Omitted for resources without `@Tags(identifierAttribute=...)`. |

The following value-free JSON shows the shape of one resource object. Optional fields are omitted when they do not apply. Function references are abbreviated; see [Function reference](#function-reference) for their complete shape.

```json
{
  "service": "",
  "resource_type": "",
  "plugin_type": "",
  "expr": "",
  "location": "",
  "create": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": []
  },
  "read": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": []
  },
  "update": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": []
  },
  "delete": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": []
  },
  "customize_diff": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": [],
    "functions": [
      {
        "expr": "",
        "location": "",
        "sdk_calls": [],
        "iam_permissions": []
      }
    ]
  },
  "modify_plan": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": []
  },
  "import": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": []
  },
  "tags": {
    "list": {
      "expr": "",
      "location": "",
      "sdk_calls": [],
      "iam_permissions": []
    },
    "update": {
      "expr": "",
      "location": "",
      "sdk_calls": [],
      "iam_permissions": []
    }
  }
}
```

### Data source object

| Field | Type | Description |
| --- | --- | --- |
| `service` | string | Service package name. |
| `data_source_type` | string | Terraform data source type. |
| `plugin_type` | string | Terraform plugin library: `SDKv2` or `Framework`. |
| `expr` | string | Annotated data source factory expression. |
| `location` | string | Factory declaration location, as a repository-relative `file:line`. |
| `read` | object (function reference) | Read handler: the SDKv2 `Read` function or the Framework `Read` method. Omitted when not set or not declared in a service package. |
| `tags` | object (tags) | Tag handlers used by the tags interceptor. Only `list` is set. Omitted for data sources without `@Tags(identifierAttribute=...)`. |

The following value-free JSON shows the shape of one data source object, with function references abbreviated as above.

```json
{
  "service": "",
  "data_source_type": "",
  "plugin_type": "",
  "expr": "",
  "location": "",
  "read": {
    "expr": "",
    "location": "",
    "sdk_calls": [],
    "iam_permissions": []
  },
  "tags": {
    "list": {
      "expr": "",
      "location": "",
      "sdk_calls": [],
      "iam_permissions": []
    }
  }
}
```

### Function reference

Each handler field, and each field in a tags object, is a function reference. `MapSDKCalls` sets `sdk_calls`; `GeneratePermissionsMap` sets `iam_permissions` and `unresolved_sdk_calls`.

| Field | Type | Description |
| --- | --- | --- |
| `expr` | string | Function or method expression, e.g. `resourceFooCreate` or `(*fooResource).Create`. |
| `location` | string | Declaration or expression location, as a repository-relative `file:line`. Omitted when unavailable. |
| `sdk_calls` | array of strings | Sorted AWS SDK client methods reachable from the function, e.g. `s3.PutObjectAcl`. |
| `iam_permissions` | array of strings | Sorted, deduplicated IAM actions required by `sdk_calls`, e.g. `s3:PutObjectAcl`. |
| `unresolved_sdk_calls` | array of objects | SDK calls that could not be mapped to IAM actions, each with its `sdk_call` and `reason`: `service-has-no-operations`, `operation-not-found`, or `no-iam-actions`. Omitted when every call is resolved. |
| `functions` | array of objects (function reference) | Flattened functions combined by a CustomizeDiff combinator. Omitted otherwise. |

```json
{
  "expr": "",
  "location": "",
  "sdk_calls": [],
  "iam_permissions": [],
  "unresolved_sdk_calls": [
    {
      "sdk_call": "",
      "reason": ""
    }
  ],
  "functions": []
}
```

### Tags object

| Field | Type | Description |
| --- | --- | --- |
| `list` | object (function reference) | Service package `ListTags` method. Omitted when it is not defined. |
| `update` | object (function reference) | Service package `UpdateTags` method. Omitted when it is not defined, and always omitted for data sources. |

## Tests

From the repository root:

```bash
go test ./internal/generate/injectr
```

Test fixtures are in `testdata/<area>`, and golden files are regenerated with `-update`, e.g.
`go test ./internal/generate/injectr -run TestMapPackages -update`:

- `sdkmap`: two fixture roots, realistic [mocks](testdata/sdkmap/README.md) and [invariants](testdata/sdkmap/invariants/README.md), for `TestMapPackages`.
- `permissions`: the service references in `testdata/serviceref` and `testdata/permissions/sdkmap_input.json`, compared with `testdata/permissions/permissions_map.json` by `TestGeneratePermissionsMap`.
- `docs`: each `testdata/docs/input/<case>` root, with permissions from `testdata/permissions/permissions_map.json`, compared with `testdata/docs/golden/<case>` by `TestInsertIAMPermissions`. Regenerate these after `permissions_map.json`.

Some tests and benchmarks use the real `tools/injectr/service-data` and `permissions_map.json`, and are skipped until `injectr` has been run from the repository root.
