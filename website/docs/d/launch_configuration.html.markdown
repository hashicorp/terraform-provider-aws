---
subcategory: "Auto Scaling"
layout: "aws"
page_title: "AWS: aws_launch_configuration"
description: |-
  Provides a Launch Configuration data source.
---

# Data Source: aws_launch_configuration

Provides information about a Launch Configuration.

## Example Usage

```terraform
data "aws_launch_configuration" "ubuntu" {
  name = "test-launch-config"
}
```

## Argument Reference

This data source supports the following arguments:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `name` - (Required) Name of the launch configuration.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the launch configuration.
* `associate_public_ip_address` - Whether a Public IP address is associated with the instance.
* `ebs_block_device` - EBS Block Devices attached to the instance.
* `ebs_optimized` - Whether the launched EC2 instance will be EBS-optimized.
* `enable_monitoring` - Whether Detailed Monitoring is Enabled.
* `ephemeral_block_device` - Ephemeral volumes on the instance.
* `iam_instance_profile` - IAM Instance Profile to associate with launched instances.
* `id` - ID of the launch configuration.
* `image_id` - EC2 Image ID of the instance.
* `instance_type` - Instance Type of the instance to launch.
* `key_name` - Key Name that should be used for the instance.
* `metadata_options` - Metadata options for the instance.
    * `http_endpoint` - State of the metadata service: `enabled`, `disabled`.
    * `http_put_response_hop_limit` - Desired HTTP PUT response hop limit for instance metadata requests.
    * `http_tokens` - If session tokens are required: `optional`, `required`.
* `placement_tenancy` - Tenancy of the instance.
* `root_block_device` - Root Block Device of the instance.
* `security_groups` - List of associated Security Group IDs.
* `spot_price` - Price to use for reserving Spot instances.
* `user_data` - User Data of the instance.

### `root_block_device` Block

* `delete_on_termination` - Whether the EBS Volume will be deleted on instance termination.
* `encrypted` - Whether the volume is Encrypted.
* `iops` - Provisioned IOPs of the volume.
* `throughput` - Throughput of the volume.
* `volume_size` - Size of the volume.
* `volume_type` - Type of the volume.

### `ebs_block_device` Block

* `delete_on_termination` - Whether the EBS Volume will be deleted on instance termination.
* `device_name` - Name of the device.
* `encrypted` - Whether the volume is Encrypted.
* `iops` - Provisioned IOPs of the volume.
* `no_device` - Whether the device in the block device mapping of the AMI is suppressed.
* `snapshot_id` - Snapshot ID of the mount.
* `throughput` - Throughput of the volume.
* `volume_size` - Size of the volume.
* `volume_type` - Type of the volume.

### `ephemeral_block_device` Block

* `device_name` - Name of the device.
* `virtual_name` - Virtual Name of the device.
