---
subcategory: "EBS (EC2)"
layout: "aws"
page_title: "AWS: aws_ebs_volume"
description: |-
  Provides an elastic block storage resource.
---

# Resource: aws_ebs_volume

Manages a single EBS volume.

## Example Usage

```terraform
resource "aws_ebs_volume" "example" {
  availability_zone = "us-west-2a"
  size              = 40

  tags = {
    Name = "HelloWorld"
  }
}
```

### Multi-AZ volume

```terraform
resource "aws_ebs_volume" "example" {
  availability_zone = "us-west-2a"
  size              = 40
  type              = "gp3"

  multi_availability_zone_configuration {
    configuration_type        = "multi-az-1"
    standby_availability_zone = "us-west-2b"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `availability_zone` - (Required) Availability Zone where Terraform creates the volume. For a Multi-AZ volume, this argument takes effect only at creation. References to this attribute report the current active AZ after refresh.
* `encrypted` - (Optional) If true, the disk will be encrypted.
* `final_snapshot` - (Optional) If true, snapshot will be created before volume deletion. Any tags on the volume will be migrated to the snapshot. By default set to false
* `iops` - (Optional) Amount of IOPS to provision for the disk. Only valid for `type` of `io1`, `io2` or `gp3`.
* `kms_key_id` - (Optional) ARN for the KMS encryption key. When specifying `kms_key_id`, `encrypted` needs to be set to true. Note: Terraform must be running with credentials which have the `GenerateDataKeyWithoutPlaintext` permission on the specified KMS key as required by the [EBS KMS CMK volume provisioning process](https://docs.aws.amazon.com/kms/latest/developerguide/services-ebs.html#ebs-cmk) to prevent a volume from being created and almost immediately deleted.
* `multi_attach_enabled` - (Optional) Specifies whether to enable Amazon EBS Multi-Attach. Multi-Attach is supported on `io1` and `io2` volumes.
* `multi_availability_zone_configuration` - (Optional) EBS Multi-AZ configuration with one standby AZ. See [`multi_availability_zone_configuration` Block](#multi_availability_zone_configuration-block) below.
* `outpost_arn` - (Optional) ARN of the Outpost.
* `size` - (Optional) Size of the drive in GiBs.
* `snapshot_id` (Optional) A snapshot to base the EBS volume off of.
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `throughput` - (Optional) Throughput that the volume supports, in MiB/s. Only valid for `type` of `gp3`.
* `type` - (Optional) Type of EBS volume. Can be `standard`, `gp2`, `gp3`, `io1`, `io2`, `sc1` or `st1` (Default: `gp2`).
* `volume_initialization_rate` - (Optional) EBS provisioned rate for volume initialization, in MiB/s, at which to download the snapshot blocks from Amazon S3 to the volume. This argument can only be set if `snapshot_id` is specified.

### `multi_availability_zone_configuration` Block

The `multi_availability_zone_configuration` block supports:

* `configuration_type` - (Required) Multi-AZ configuration type. Valid value is `multi-az-1`.
* `standby_availability_zone` - (Optional) Name of the standby AZ. Configure exactly one of `standby_availability_zone` or `standby_availability_zone_id`.
* `standby_availability_zone_id` - (Optional) ID of the standby AZ. Configure exactly one of `standby_availability_zone` or `standby_availability_zone_id`.
* `active_availability_zone` - (Read-Only) Name of the active AZ.
* `active_availability_zone_id` - (Read-Only) ID of the active AZ.

Terraform uses this block to create a Multi-AZ volume. Adding or removing the block replaces the volume. For an existing Multi-AZ volume, changing the standby AZ updates the volume in place. Changes to `size`, `iops`, `throughput`, or `type` apply to both the active and standby copies.

Multi-AZ volumes support only `gp3` and `io2`. They cannot use `multi_attach_enabled` or `outpost_arn`.

If you configure `standby_availability_zone_id`, planning a new volume requires the `ec2:DescribeAvailabilityZones` permission to verify that the active and standby AZs differ.

After failover and refresh, `availability_zone` and `active_availability_zone` report the new active AZ. The standby attributes report the current standby AZ. Terraform accepts a role swap without replacing the volume or reversing the failover.

To relocate the standby after failover, set its name or ID to a different AZ. If the new standby is the AZ in the `availability_zone` argument, set that argument to the current active AZ in the same edit so the configuration remains valid for creation. To create a replacement volume in a different AZ, change `availability_zone` and explicitly plan a replacement.

Changing the standby AZ starts replication to the new standby. This process can take hours for large volumes. Failover is not available until replication is in sync. Increase the `update` timeout when a modification can take more than five minutes. See [Change the standby Availability Zone](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html#ebs-maz-change-standby).

~> **NOTE:** At least one of `size` or `snapshot_id` is required.

~> **NOTE:** When changing the `size`, `iops` or `type` of an instance, there are [considerations](http://docs.aws.amazon.com/AWSEC2/latest/UserGuide/considerations.html) to be aware of.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - Volume ARN (e.g., arn:aws:ec2:us-east-1:123456789012:volume/vol-59fcb34e).
* `create_time` - Timestamp when volume creation was initiated.
* `id` - Volume ID (e.g., vol-59fcb34e).
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `5m`)
- `update` - (Default `5m`)
- `delete` - (Default `10m`)

## Import

When you import a Multi-AZ volume, configure `availability_zone` and the standby selector with the current active and standby AZs. EC2 returns the current topology on import.

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ebs_volume.id
  identity = {
    id = "vol-049df61146c4d7901"
  }
}
```

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EBS Volumes using the `id`. For example:

```terraform
import {
  to = aws_ebs_volume.id
  id = "vol-049df61146c4d7901"
}
```

Using `terraform import`, import EBS Volumes using the `id`. For example:

```console
% terraform import aws_ebs_volume.id vol-049df61146c4d7901
```

### Identity Schema

#### Required

* `id` (String) Volume ID.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.
