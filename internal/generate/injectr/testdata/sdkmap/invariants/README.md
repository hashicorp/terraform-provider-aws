<!-- Copyright IBM Corp. 2014, 2026 -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# MapSDKCalls invariants fixture

A second miniature provider root for `MapSDKCalls` tests. **Its service packages don't represent real provider code.** They hold edge cases absent from `internal/service`, so that `MapSDKCalls`'s edge cases and error paths stay covered by golden files. Cases that occur in the provider belong in the [mock fixture](../README.md).

Like the mocks, these packages need not compile. They are `gofmt`-clean, so annotation variants that `gofmt` rewrites are excluded. All use the `invariants` SDK client.

| Path | Invariants |
| --- | --- |
| `conns` | Only `InvariantsClient` |
| `service/annotations` | Recognized and ignored annotation formats |
| `service/customizediff` | Empty, uncalled, foreign, unqualified, and deeply nested combinators |
| `service/embedding` | Promotion through pointers, several levels, and generics; an embedding cycle; methods an embedded interface doesn't declare |
| `service/factories` | Framework factories with undeterminable or value return types; empty and foreign passthrough `ImportState`; SDK factories without a `schema.Resource` literal |
| `service/tagsannotations` | `@Tags` argument order, `resourceType` only, a replaced `resourceType`, and a bare `@Tags` |
| `service/tagsswitch` | Tag handler switches that resolve to one clause or none |
| `service/tagsswitchunresolved` | Tag handler switches that can't be resolved, so every clause is walked |

## Golden files

`golden/<package>.json` is each package's expected output. Regenerate from the repository root and review the diff:

```bash
go test ./internal/generate/injectr -run TestMapPackages -update
```
