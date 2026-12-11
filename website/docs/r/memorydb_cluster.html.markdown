---
subcategory: "MemoryDB"
layout: "aws"
page_title: "AWS: aws_memorydb_cluster"
description: |-
  Provides a MemoryDB Cluster.
---

# Resource: aws_memorydb_cluster

Provides a MemoryDB Cluster.

More information about MemoryDB can be found in the [Developer Guide](https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb-for-redis.html).

## Example Usage

```terraform
resource "aws_memorydb_cluster" "example" {
  acl_name                 = "open-access"
  name                     = "my-cluster"
  node_type                = "db.t4g.small"
  engine                   = "redis"
  engine_version           = "7.1"
  num_shards               = 2
  security_group_ids       = [aws_security_group.example.id]
  snapshot_retention_limit = 7
  subnet_group_name        = aws_memorydb_subnet_group.example.id
}
```

## Argument Reference

The following arguments are required:

* `acl_name` - (Required) Name of the Access Control List to associate with the cluster.
* `node_type` - (Required) Compute and memory capacity of the nodes in the cluster. See AWS documentation on [supported node types](https://docs.aws.amazon.com/memorydb/latest/devguide/nodes.supportedtypes.html) as well as [vertical scaling](https://docs.aws.amazon.com/memorydb/latest/devguide/cluster-vertical-scaling.html).

The following arguments are optional:

* `auto_minor_version_upgrade` - (Optional, Forces new resource) When set to `true`, the cluster will automatically receive minor engine version upgrades after launch. Defaults to `true`.
* `data_tiering` - (Optional, Forces new resource) Enables data tiering. This option is not supported by all instance types. For more information, see [Data tiering](https://docs.aws.amazon.com/memorydb/latest/devguide/data-tiering.html).
* `description` - (Optional) Description for the cluster. Defaults to `"Managed by Terraform"`.
* `engine` - (Optional) Engine that will run on your nodes. Supported values are `redis` and `valkey`.
* `engine_version` - (Optional) Version number of the engine to be used for the cluster. Downgrades are not supported.
* `final_snapshot_name` - (Optional) Name of the final cluster snapshot to be created when this resource is deleted. If omitted, no final snapshot will be made.
* `ip_discovery` - (Optional) Mechanism that the cluster uses to discover IP addresses. Valid values are `ipv4` and `ipv6`. Defaults to `ipv4`. To specify `ipv6`, `network_type` must be `ipv6` or `dual_stack`.
* `kms_key_arn` - (Optional, Forces new resource) ARN of the KMS key used to encrypt the cluster at rest.
* `maintenance_window` - (Optional) Weekly time range during which maintenance on the cluster is performed. Specify as a range in the format `ddd:hh24:mi-ddd:hh24:mi` (24H Clock UTC). The minimum maintenance window is a 60 minute period. Example: `sun:23:00-mon:01:30`.
* `multi_region_cluster_name` - (Optional) Multi region cluster identifier specified on `aws_memorydb_multi_region_cluster`.
* `name` - (Optional, Forces new resource) Name of the cluster. If omitted, Terraform will assign a random, unique name. Conflicts with `name_prefix`.
* `name_prefix` - (Optional, Forces new resource) Creates a unique name beginning with the specified prefix. Conflicts with `name`.
* `network_type` - (Optional, Force new resource) IP address type for the cluster. Valid values are `ipv4`, `ipv6` and `dual_stack`. Defaults to `ipv4`.
* `num_replicas_per_shard` - (Optional) Number of replicas to apply to each shard, up to a maximum of 5. Defaults to `1` (i.e. 2 nodes per shard).
* `num_shards` - (Optional) Number of shards in the cluster. Defaults to `1`.
* `parameter_group_name` - (Optional) Name of the parameter group associated with the cluster.
* `port` - (Optional, Forces new resource) Port number on which each of the nodes accepts connections. Defaults to `6379`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `security_group_ids` - (Optional) Set of VPC Security Group ID-s to associate with this cluster.
* `snapshot_arns` - (Optional, Forces new resource) List of ARN-s that uniquely identify RDB snapshot files stored in S3. The snapshot files will be used to populate the new cluster. Object names in the ARN-s cannot contain any commas.
* `snapshot_name` - (Optional, Forces new resource) Name of a snapshot from which to restore data into the new cluster.
* `snapshot_retention_limit` - (Optional) Number of days for which MemoryDB retains automatic snapshots before deleting them. When set to `0`, automatic backups are disabled. Defaults to `0`.
* `snapshot_window` - (Optional) Daily time range (in UTC) during which MemoryDB begins taking a daily snapshot of your shard. Example: `05:00-09:00`.
* `sns_topic_arn` - (Optional) ARN of the SNS topic to which cluster notifications are sent.
* `subnet_group_name` - (Optional, Forces new resource) Name of the subnet group to be used for the cluster. Defaults to a subnet group consisting of default VPC subnets.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `tls_enabled` - (Optional, Forces new resource) Whether to enable in-transit encryption on the cluster. When set to `false`, the `acl_name` must be `open-access`. Defaults to `true`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the cluster.
* `cluster_endpoint`
    * `address` - DNS hostname of the cluster configuration endpoint.
    * `port` - Port number that the cluster configuration endpoint is listening on.
* `engine_patch_version` - Patch version number of the engine used by the cluster.
* `id` - Same as `name`.
* `shards` - Set of shards in this cluster.
    * `name` - Name of this shard.
    * `nodes` - Set of nodes in this shard.
        * `availability_zone` - Availability Zone in which the node resides.
        * `create_time` - Date and time when the node was created. Example: `2022-01-01T21:00:00Z`.
        * `endpoint`
            * `address` - DNS hostname of the node.
            * `port` - Port number that this node is listening on.
        * `name` - Name of this node.
    * `num_nodes` - Number of individual nodes in this shard.
    * `slots` - Keyspace for this shard. Example: `0-16383`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `120m`)
- `update` - (Default `120m`)
- `delete` - (Default `120m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import a cluster using the `name`. For example:

```terraform
import {
  to = aws_memorydb_cluster.example
  id = "my-cluster"
}
```

Using `terraform import`, import a cluster using the `name`. For example:

```console
% terraform import aws_memorydb_cluster.example my-cluster
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `memorydb:DescribeClusters`
- `memorydb:ListTags`

### Write (`apply`)

- `memorydb:CreateCluster`
- `memorydb:CreateSnapshot`
- `memorydb:DeleteCluster`
- `memorydb:DescribeClusters`
- `memorydb:DescribeMultiRegionClusters`
- `memorydb:ListTags`
- `memorydb:TagResource`
- `memorydb:UntagResource`
- `memorydb:UpdateCluster`
