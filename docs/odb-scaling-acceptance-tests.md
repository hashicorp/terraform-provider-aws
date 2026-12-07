<!-- Copyright IBM Corp. 2014, 2026 -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Oracle Database@AWS Scaling Acceptance Tests

The scaling acceptance tests exercise real AWS APIs. They create disposable VM clusters on existing Exadata infrastructure and an existing ODB network, scale the clusters in place, and delete the clusters during test cleanup. They do not create or delete the supplied infrastructure or network.

These tests allocate billable Oracle Database@AWS resources. Use infrastructure reserved for testing with sufficient unused CPU, memory, and storage for every test step. Run the tests serially to avoid competing for the same capacity. If a test is interrupted or cleanup fails, inspect and delete the test cluster through AWS before releasing the test infrastructure.

## Prerequisites

Follow [Running and Writing Acceptance Tests](running-and-writing-acceptance-tests.md) for the general test environment. Install the Go version required by `go.mod` and make Terraform available on `PATH`.

Configure AWS credentials for an account onboarded to Oracle Database@AWS and select the region containing the test infrastructure. The tests need permission to read the supplied infrastructure, network, and database servers, and to create, read, update, tag, and delete the test clusters. The Exadata VM cluster membership test also needs permission to associate and disassociate virtual machines.

```sh
export AWS_PROFILE="odb-test"
export AWS_DEFAULT_REGION="us-east-1"
export TF_ACC_ODB_EXA_INFRA_ID="<existing-test-infrastructure-id>"
export TF_ACC_ODB_NETWORK_ID="<existing-test-network-id>"
```

Replace the profile, region, and IDs with values for the test environment. The infrastructure and network must be compatible and have sufficient capacity for the selected database servers. The tests do not attach to or resize an existing VM cluster.

## Autonomous VM Cluster Scaling

`TestAccODBCloudAutonomousVmCluster_scalingLive` creates a dedicated Autonomous VM cluster with `memory_per_oracle_compute_unit_in_gbs = 2` and `license_model = "LICENSE_INCLUDED"`. Supply values supported by the test infrastructure for the following required environment variables in addition to the infrastructure and network IDs above.

| Environment variable | Value |
| --- | --- |
| `TF_ACC_ODB_AVMC_DB_SERVER_IDS` | Comma-separated database server IDs; at least two distinct IDs. |
| `TF_ACC_ODB_AVMC_CPU_BASE` | Initial CPU cores per node, as a positive integer. |
| `TF_ACC_ODB_AVMC_CPU_SCALED` | Target CPU cores per node, greater than the initial value. |
| `TF_ACC_ODB_AVMC_STORAGE_TBS_BASE` | Initial Autonomous Database storage in TB, as a positive finite number. |
| `TF_ACC_ODB_AVMC_STORAGE_TBS_SCALED` | Target storage in TB, greater than the initial value. |
| `TF_ACC_ODB_AVMC_CONTAINERS_BASE` | Initial Autonomous Container Database capacity, as a positive integer. |
| `TF_ACC_ODB_AVMC_CONTAINERS_SCALED` | Target container capacity, greater than the initial value. |

There are no default capacity values. Each dimension is scaled up and back down independently, then all three are scaled together and restored. The initial, target, and intermediate combinations must satisfy the service's capacity constraints on the selected servers. Keep the test cluster free of databases so that service scale-down limits do not prevent the return to its initial allocations.

From the repository root, run:

```sh
make testacc PKG=odb TESTS='^TestAccODBCloudAutonomousVmCluster_scalingLive$' P=1 ACCTEST_TIMEOUT=48h
```

## Exadata VM Cluster Scaling

Both Exadata VM cluster tests create a dedicated cluster with `license_model = "LICENSE_INCLUDED"` and a generated SSH key. Supply the following required environment variables in addition to the infrastructure and network IDs above. There are no default capacity values.

| Environment variable | Value |
| --- | --- |
| `TF_ACC_ODB_GI_VERSION` | Oracle Grid Infrastructure version supported by the test infrastructure. |
| `TF_ACC_ODB_EXA_CPU` | Initial cluster CPU core count, as a positive integer. |
| `TF_ACC_ODB_EXA_MEMORY` | Initial memory allocation in GB, as a positive integer. |
| `TF_ACC_ODB_EXA_DATA_STORAGE` | Initial data storage allocation in TB, as a positive finite number. |
| `TF_ACC_ODB_EXA_DB_NODE_STORAGE` | Initial local node storage allocation in GB, as a positive integer. |

The tests discover database servers from the supplied infrastructure and sort their IDs. Both tests create the cluster using the first two IDs. The membership test adds the third ID and removes it again. Reserve the selected servers for testing and ensure all selected servers have the capacity needed for the test; discovery does not filter out servers with insufficient capacity.

### Capacity Changes

`TestAccODBCloudVmCluster_scaling` additionally requires these target values, each greater than its corresponding initial value:

| Environment variable | Value |
| --- | --- |
| `TF_ACC_ODB_EXA_CPU_SCALED` | Target cluster CPU core count. |
| `TF_ACC_ODB_EXA_MEMORY_SCALED` | Target memory allocation in GB. |
| `TF_ACC_ODB_EXA_DATA_STORAGE_SCALED` | Target data storage allocation in TB. |
| `TF_ACC_ODB_EXA_DB_NODE_STORAGE_SCALED` | Target local node storage allocation in GB. |

This test increases all four allocations, then restores CPU and memory to their initial values while retaining the increased storage allocations. It does not exercise storage scale-down. The supplied infrastructure must contain at least two database servers.

```sh
make testacc PKG=odb TESTS='^TestAccODBCloudVmCluster_scaling$' P=1 ACCTEST_TIMEOUT=48h
```

### Database Server Membership

`TestAccODBCloudVmCluster_scalingDBServers` requires at least three database servers. It changes membership from two servers to three, then back to the original two. The initial capacity variables are required and must be valid for both cluster sizes; the `_SCALED` variables are not used.

```sh
make testacc PKG=odb TESTS='^TestAccODBCloudVmCluster_scalingDBServers$' P=1 ACCTEST_TIMEOUT=48h
```

## Results and Cleanup

The tests check that scaling plans update the resource in place, its ID remains unchanged, AWS readback matches the requested allocations, and a subsequent refreshed plan has no changes. They also verify import. The acceptance-test harness deletes the test clusters and checks that they no longer exist. The infrastructure, network, and database servers remain available for later tests.

`make testacc` sets `TF_ACC=1`. Each test skips when its required environment variables are absent, so confirm the selected test reports `PASS` rather than `SKIP`. The commands in this guide increase the overall test timeout from the Makefile default because creating, scaling, and deleting these clusters can take many hours. The overall timeout includes every test step; it is separate from the provider's create, update, and delete operation timeouts.

Record the test command, provider revision, region, result, and cleanup outcome when reporting a live run. Do not include AWS credentials in test reports or enable trace logging unless needed for a specific investigation.
