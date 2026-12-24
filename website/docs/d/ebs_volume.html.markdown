---
subcategory: "EBS (EC2)"
layout: "aws"
page_title: "AWS: aws_ebs_volume"
description: |-
  Get information on an EBS volume.
---

# Data Source: aws_ebs_volume

Use this data source to get information about an EBS volume for use in other
resources.

## Example Usage

```terraform
data "aws_ebs_volume" "ebs_volume" {
  most_recent = true

  filter {
    name   = "volume-type"
    values = ["gp2"]
  }

  filter {
    name   = "tag:Name"
    values = ["Example"]
  }
}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `filter` - (Optional) One or more name/value pairs to filter off of. There are
several valid keys, for a full reference, check out
[describe-volumes in the AWS CLI reference](http://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html).
* `most_recent` - (Optional) If more than one result is returned, use the most
recent volume.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - Volume ARN (e.g., arn:aws:ec2:us-east-1:123456789012:volume/vol-59fcb34e).
* `availability_zone` - Current active Availability Zone for the EBS volume.
* `create_time` - Timestamp when volume creation was initiated.
* `encrypted` - Whether the disk is encrypted.
* `id` - Volume ID (e.g., vol-59fcb34e).
* `iops` - Amount of IOPS for the disk.
* `kms_key_id` - ARN for the KMS encryption key.
* `multi_attach_enabled` - (Optional) Specifies whether Amazon EBS Multi-Attach is enabled.
* `multi_availability_zone_configuration` - EBS Multi-AZ configuration with one standby AZ. See [`multi_availability_zone_configuration` Block](#multi_availability_zone_configuration-block) below.
* `outpost_arn` - ARN of the Outpost.
* `size` - Size of the drive in GiBs.
* `snapshot_id` - Snapshot_id the EBS volume is based off.
* `tags` - Map of tags for the resource.
* `throughput` - Throughput that the volume supports, in MiB/s.
* `volume_id` - Volume ID (e.g., vol-59fcb34e).
* `volume_type` - Type of EBS volume.
* `volume_initialization_rate` - EBS provisioned rate for volume initialization, in MiB/s, at which to download the snapshot blocks from Amazon S3 to the volume.

### `multi_availability_zone_configuration` Block

The `multi_availability_zone_configuration` block supports:

* `active_availability_zone` - Name of the active AZ.
* `active_availability_zone_id` - ID of the active AZ.
* `configuration_type` - Multi-AZ configuration type.
* `standby_availability_zone` - Name of the standby AZ.
* `standby_availability_zone_id` - ID of the standby AZ.

For a Multi-AZ volume, `availability_zone` and `active_availability_zone` report the current active AZ. The standby AZ attributes report the current standby AZ. After failover, the active and standby AZ values exchange roles. Both AZ names and IDs are present in the data source output.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `read` - (Default `20m`)
