---
subcategory: "Neptune"
layout: "aws"
page_title: "AWS: aws_neptune_cluster_instance"
description: |-
  Provides an Neptune Cluster Resource Instance
---

# Resource: aws_neptune_cluster_instance

A Cluster Instance Resource defines attributes that are specific to a single instance in a Neptune Cluster.

You can simply add neptune instances and Neptune manages the replication. You can use the [count](https://www.terraform.io/docs/configuration/meta-arguments/count.html)
meta-parameter to make multiple instances and join them all to the same Neptune Cluster, or you may specify different Cluster Instance resources with various `instance_class` sizes.

## Example Usage

The following example will create a neptune cluster with two neptune instances(one writer and one reader).

```terraform
resource "aws_neptune_cluster" "default" {
  cluster_identifier                  = "neptune-cluster-demo"
  engine                              = "neptune"
  backup_retention_period             = 5
  preferred_backup_window             = "07:00-09:00"
  skip_final_snapshot                 = true
  iam_database_authentication_enabled = true
  apply_immediately                   = true
}

resource "aws_neptune_cluster_instance" "example" {
  count              = 2
  cluster_identifier = aws_neptune_cluster.default.id
  engine             = "neptune"
  instance_class     = "db.r4.large"
  apply_immediately  = true
}
```

## Argument Reference

This resource supports the following arguments:

* `apply_immediately` - (Optional) Whether any instance modifications are applied immediately, or during the next maintenance window. Default is `false`.
* `auto_minor_version_upgrade` - (Optional) Whether minor engine upgrades will be applied automatically to the instance during the maintenance window. Default is `true`.
* `availability_zone` - (Optional) EC2 Availability Zone that the neptune instance is created in.
* `cluster_identifier` - (Required) Identifier of the [`aws_neptune_cluster`](/docs/providers/aws/r/neptune_cluster.html) in which to launch this instance.
* `engine` - (Optional) Name of the database engine to be used for the neptune instance. Defaults to `neptune`. Valid Values: `neptune`.
* `engine_version` - (Optional) Neptune engine version. Currently configuring this argument has no effect.
* `identifier` - (Optional, Forces new resource) Identifier for the neptune instance, if omitted, Terraform will assign a random, unique identifier.
* `identifier_prefix` - (Optional, Forces new resource) Creates a unique identifier beginning with the specified prefix. Conflicts with `identifier`.
* `instance_class` - (Required) Instance class to use.
* `neptune_parameter_group_name` - (Optional) Name of the neptune parameter group to associate with this instance.
* `neptune_subnet_group_name` - (Optional) Subnet group to associate with this neptune instance. Required if `publicly_accessible = false`. **NOTE:** This must match the `neptune_subnet_group_name` of the attached [`aws_neptune_cluster`](/docs/providers/aws/r/neptune_cluster.html).
* `port` - (Optional) Port on which the DB accepts connections. Defaults to `8182`.
* `preferred_backup_window` - (Optional) Daily time range during which automated backups are created if automated backups are enabled. Eg: "04:00-09:00"
* `preferred_maintenance_window` - (Optional) Window to perform maintenance in. Syntax: "ddd:hh24:mi-ddd:hh24:mi". Eg: "Mon:00:00-Mon:03:00".
* `promotion_tier` - (Optional) Default 0. Failover Priority setting on instance level. The reader who has lower tier has higher priority to get promoter to writer.
* `publicly_accessible` - (Optional) Bool to control if instance is publicly accessible. Default is `false`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `skip_final_snapshot` - (Optional) Whether a final DB snapshot is created before the DB instance is deleted.
* `tags` - (Optional) Map of tags to assign to the instance. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `address` - Hostname of the instance. See also `endpoint` and `port`.
* `arn` - ARN of neptune instance
* `dbi_resource_id` - Region-unique, immutable identifier for the neptune instance.
* `endpoint` - Connection endpoint in `address:port` format.
* `id` - Instance identifier.
* `kms_key_arn` - ARN for the KMS encryption key if one is set to the neptune cluster.
* `storage_encrypted` - Whether the neptune cluster is encrypted.
* `storage_type` - Storage type associated with the cluster `standard/iopt1`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `writer` - Boolean indicating if this instance is writable. `False` indicates this instance is a read replica.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `90m`)
- `update` - (Default `90m`)
- `delete` - (Default `90m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_neptune_cluster_instance` using the instance identifier. For example:

```terraform
import {
  to = aws_neptune_cluster_instance.example
  id = "my-instance"
}
```

Using `terraform import`, import `aws_neptune_cluster_instance` using the instance identifier. For example:

```console
% terraform import aws_neptune_cluster_instance.example my-instance
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rds:DescribeDBClusters`
- `rds:DescribeDBInstances`
- `rds:ListTagsForResource`

### Write (`apply`)

- `iam:PassRole`
- `rds:AddTagsToResource`
- `rds:CreateDBInstance`
- `rds:CreateDBSnapshot`
- `rds:CreateTenantDatabase`
- `rds:DeleteDBInstance`
- `rds:DeleteTenantDatabase`
- `rds:DescribeDBClusters`
- `rds:DescribeDBInstances`
- `rds:ListTagsForResource`
- `rds:ModifyDBInstance`
- `rds:RemoveTagsFromResource`
