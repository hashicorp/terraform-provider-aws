<!-- Copyright IBM Corp. 2014, 2026 -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# MapSDKCalls test fixture

Miniature provider root for `MapSDKCalls` tests. Its `mock*` service packages are test fixtures: they use AWS SDK V2 clients matching the directory name, need not compile, and omit irrelevant helpers. Mock resources and data sources are named `Foo`, `Bar`, `Baz`, `Qux`, `Quux`, and `Xyzzy`, in that order. Edge cases absent from the provider go in [invariants](invariants/README.md).

| Path | Fixture |
| --- | --- |
| `conns` | SDK client and non-client `AWSClient` methods |
| `service/mockbuildconstraints` | `!generate`, `generate`, and `ignore` files; internal/external tests |
| `service/mockcrossservice` | Exported finder used by another service |
| `service/mockcrud` | No Update; local/shared/cross-service finders, status/waiters, paginator, options, and retry closures; data source sharing a resource's finder |
| `service/mockcustomizediff` | References, literals, calls, variables, factories, and nested `customdiff` combinators |
| `service/mockdatasource` | Data sources only: multi-type factory, paginated finder, a function literal Read without SDK calls, and an `iter.Seq2` list helper |
| `service/mockframework` | Framework resources: unquoted type name, ModifyPlan, passthrough (single, double, and followed by another statement)/custom/embedded importers, value receiver, no Update, and methods promoted from embedded struct and interface; tagged data source sharing a resource's finder |
| `service/mockframeworkdatasource` | Framework data sources only: multi-type factory, paginated finder, value receiver Read without SDK calls, and Read promoted from an embedded struct |
| `service/mockfuncrefs` | Factory-local method values, call results, and a resource with a `schema.NoopContext` delete function |
| `service/mockimport` | Passthrough, named, literal, and absent importers |
| `service/mockinterface` | Interface dispatch and an SDK client wrapped by a package interface |
| `service/mockstructfield` | SDK clients in fields, including retry, direct/deferred orchestration, and a same-named foreign client |
| `service/mocktags` | Shared, branching tag handlers (direct/helper, grouped/default/missing cases), cross-service calls, multi-type factory, `@Tags` without an identifier, and tagged SDK V2 and Framework data sources |
| `service/mocktagsgen` | Unbranched generated-style tag handlers and exported cross-service variables |
| `service/mocktagsupdateonly` | Generated-style UpdateTags; test-only ListTags; Read sets tags |
| `service/mocktagsnohandlers` | Tagged and untagged resources without tag handlers |
| `service/mockunanalyzed` | Analyzed paginator and unanalyzed waiter/presign clients |
| `service/mocknogofiles` | Only a build-excluded Go file |
| `service/mocktestonly` | Only test files |

## Golden files

`golden/<package>.json` is the expected output for each fixture service, with its `resources` and `dataSources` arrays sorted by type. `TestMapPackages` requires a test case per service and golden file. After intentional changes, regenerate from the repository root and review the diff:

```bash
go test ./internal/generate/injectr -run TestMapPackages -update
```
