---
subcategory: "DSQL"
layout: "aws"
page_title: "AWS: aws_dsql_cluster"
description: |-
  Terraform resource for managing an Amazon Aurora DSQL Cluster.
---

# Resource: aws_dsql_cluster

Terraform resource for managing an Amazon Aurora DSQL Cluster.

## Example Usage

### Basic Usage

```terraform
resource "aws_dsql_cluster" "example" {
  deletion_protection_enabled = true

  tags = {
    Name = "TestCluster"
  }
}
```

### Point-in-Time Recovery

```terraform
resource "aws_dsql_cluster" "example" {
  recovery_period_in_days = 7
}
```

### Restore to a Point in Time

Restoring always creates a new cluster. The source cluster doesn't change.

```terraform
resource "aws_dsql_cluster" "restored" {
  source {
    point_in_time {
      source_cluster_identifier = aws_dsql_cluster.example.identifier
      timestamp                 = "2026-12-20T10:30:00.000Z"
    }
  }

  timeouts {
    create = "2h"
  }
}
```

### Restore a Multi-Region Cluster

Create a cluster in each Region from that Region's peer of the source cluster, with the same `timestamp` and the same witness Region, then peer the new clusters. The data is restored after peering, so set the `create` timeout of [`aws_dsql_cluster_peering`](dsql_cluster_peering.html) to allow for it.

```terraform
locals {
  restore_time = "2026-12-20T10:30:00.000Z"
}

resource "aws_dsql_cluster" "restored_1" {
  multi_region_properties {
    witness_region = "us-west-2"
  }

  source {
    point_in_time {
      source_cluster_identifier = aws_dsql_cluster.example_1.identifier
      timestamp                 = local.restore_time
    }
  }
}

resource "aws_dsql_cluster" "restored_2" {
  provider = aws.alternate

  multi_region_properties {
    witness_region = "us-west-2"
  }

  source {
    point_in_time {
      source_cluster_identifier = aws_dsql_cluster.example_2.identifier
      timestamp                 = local.restore_time
    }
  }
}

resource "aws_dsql_cluster_peering" "restored_1" {
  identifier     = aws_dsql_cluster.restored_1.identifier
  clusters       = [aws_dsql_cluster.restored_2.arn]
  witness_region = "us-west-2"

  timeouts {
    create = "2h"
  }
}

resource "aws_dsql_cluster_peering" "restored_2" {
  provider = aws.alternate

  identifier     = aws_dsql_cluster.restored_2.identifier
  clusters       = [aws_dsql_cluster.restored_1.arn]
  witness_region = "us-west-2"

  timeouts {
    create = "2h"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `deletion_protection_enabled` - (Optional) Whether deletion protection is enabled in this cluster.
  Default value is `false`.
* `force_destroy` - (Optional) Destroys cluster even if `deletion_protection_enabled` is set to `true`.
  Default value is `false`.
* `kms_encryption_key` - (Optional) The ARN of the AWS KMS key that encrypts data in the DSQL Cluster, or `"AWS_OWNED_KMS_KEY"`.
* `multi_region_properties` - (Optional) Multi-region properties of the DSQL Cluster.
    * `witness_region` - (Required) Witness region for the multi-region clusters. Setting this makes this cluster a multi-region cluster. Changing it recreates the resource.
* `recovery_period_in_days` - (Optional) Number of days, from `0` to `35`, that the cluster can be restored back to. `0` turns point-in-time recovery off. If omitted, a new cluster has point-in-time recovery off, and a cluster created from a `source` uses the source cluster's recovery period. For a multi-Region cluster, set it on each cluster: each Region has its own recovery period.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `source` - (Optional) Source to create the cluster from. Changing it recreates the resource. See [`source` Block](#source-block) below.
* `tags` - (Optional) Set of tags to be associated with the AWS DSQL Cluster resource.

-> **Note:** Setting `recovery_period_in_days` requires the `dsql:UpdateClusterRecoveryConfiguration` permission. Creating a cluster from a `source` requires the `dsql:CreateClusterFromSource` permission on the source cluster.

### `source` Block

The `source` block supports:

* `point_in_time` - (Required) Creates the cluster from a source cluster's data at a point in time. See [`point_in_time` Block](#point_in_time-block) below.

A cluster created from a `source` uses the source cluster's encryption key, recovery period and resource-based policy unless they're set. Terraform removes tags copied from the source cluster that aren't in the configuration.

-> **Note:** The `source` block can't be imported.

### `point_in_time` Block

The `point_in_time` block supports:

* `source_cluster_identifier` - (Required) ID or ARN of the source cluster, in the same account and Region. A deleted cluster can be used until the end of its recovery period.
* `timestamp` - (Required) Point in time to restore to, in [RFC3339 format](https://datatracker.ietf.org/doc/html/rfc3339#section-5.8), to millisecond precision. It must be within the source cluster's recovery window.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Cluster.
* `earliest_recoverable_time` - Earliest point in time that the cluster can be restored to. Not set when point-in-time recovery is off, or until the cluster first becomes active.
* `encryption_details` - Encryption configuration details for the DSQL Cluster.
    * `encryption_status` - The status of encryption for the DSQL Cluster.
    * `encryption_type` - The type of encryption that protects the data on the DSQL Cluster.
* `identifier` - Cluster Identifier.
* `multi_region_properties` - Multi-region properties of the DSQL Cluster.
    * `clusters` - List of DSQL Cluster ARNs peered to this cluster.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block).
* `vpc_endpoint_service_name` - The DSQL Cluster's VPC endpoint service name.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_dsql_cluster.example
  identity = {
    identifier = "abcde1f234ghijklmnop5qr6st"
  }
}

resource "aws_dsql_cluster" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `identifier` (String) Cluster Identifier.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import DSQL Cluster using the `identifier`. For example:

```terraform
import {
  to = aws_dsql_cluster.example
  id = "abcde1f234ghijklmnop5qr6st"
}
```

Using `terraform import`, import DSQL Cluster using the `identifier`. For example:

```console
% terraform import aws_dsql_cluster.example abcde1f234ghijklmnop5qr6st
```
