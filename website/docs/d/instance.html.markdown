---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_instance"
description: |-
  Get information on an Amazon EC2 Instance.
---

# Data Source: aws_instance

Use this data source to get the ID of an Amazon EC2 Instance for use in other resources.

## Example Usage

```terraform
data "aws_instance" "foo" {
  instance_id = "i-instanceid"

  filter {
    name   = "image-id"
    values = ["ami-xxxxxxxx"]
  }

  filter {
    name   = "tag:Name"
    values = ["instance-name-tag"]
  }
}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `instance_id` - (Optional) Specify the exact Instance ID with which to populate the data source.
* `instance_tags` - (Optional) Map of tags, each pair of which must
exactly match a pair on the desired Instance.
* `filter` - (Optional) One or more filters to apply to the search.
  If multiple `filter` blocks are provided, they all must be true.
  For a full reference of filter names, see [describe-instances in the AWS CLI reference](http://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html).
  See [`filter` Block](#filter-block) below.
* `get_password_data` - (Optional) If true, wait for password data to become available and retrieve it. Useful for getting the administrator password for instances running Microsoft Windows. The password data is exported to the `password_data` attribute. See [GetPasswordData](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_GetPasswordData.html) for more information.
* `get_user_data` - (Optional) Retrieve Base64 encoded User Data contents into the `user_data_base64` attribute. A SHA-1 hash of the User Data contents will always be present in the `user_data` attribute. Defaults to `false`.

~> **NOTE:** At least one of `filter`, `instance_tags`, or `instance_id` must be specified.

~> **NOTE:** If anything other than a single match is returned by the search,
Terraform will fail. Ensure that your search is specific enough to return
a single Instance ID only.

### `filter` Block

The `filter` block supports the following arguments:

* `name` - (Required) Name of the filter.
  For a full reference of filter names, see [describe-instances in the AWS CLI reference](http://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html).
* `values` - (Required) One or more values to match.

## Attribute Reference

`id` is set to the ID of the found Instance. In addition, the following attributes
are exported:

~> **NOTE:** Some values are not always set and may not be available for
interpolation.

* `ami` - ID of the AMI used to launch the instance.
* `arn` - ARN of the instance.
* `associate_public_ip_address` - Whether or not the Instance is associated with a public IP address or not (Boolean).
* `availability_zone` - Availability zone of the Instance.
* `credit_specification` - Credit specification of the Instance.
* `disable_api_stop` - Whether or not EC2 Instance Stop Protection](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Stop_Start.html#Using_StopProtection) is enabled (Boolean).
* `disable_api_termination` - Whether or not [EC2 Instance Termination Protection](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/terminating-instances.html#Using_ChangingDisableAPITermination) is enabled (Boolean).
* `ebs_block_device` - EBS block device mappings of the Instance.
    * `delete_on_termination` - If the EBS volume will be deleted on termination.
    * `device_name` - Physical name of the device.
    * `encrypted` - If the EBS volume is encrypted.
    * `iops` - `0` If the EBS volume is not a provisioned IOPS image, otherwise the supported IOPS count.
    * `kms_key_arn` - ARN of KMS Key, if EBS volume is encrypted.
    * `multi_availability_zone_configuration` - EBS Multi-AZ configuration with one standby AZ. See [`multi_availability_zone_configuration`](#multi_availability_zone_configuration-block) below.
    * `snapshot_id` - ID of the snapshot.
    * `throughput` - Throughput of the volume, in MiB/s.
    * `volume_size` - Size of the volume, in GiB.
    * `volume_type` - Volume type.
* `ebs_optimized` - Whether the Instance is EBS optimized or not (Boolean).
* `enclave_options` - Enclave options of the instance.
    * `enabled` - Whether Nitro Enclaves are enabled.
* `ephemeral_block_device` - Ephemeral block device mappings of the Instance.
    * `device_name` - Physical name of the device.
    * `no_device` - Whether the specified device included in the device mapping was suppressed or not (Boolean).
    * `virtual_name` - Virtual device name.
* `host_id` - ID of the dedicated host the instance will be assigned to.
* `host_resource_group_arn` - ARN of the host resource group the instance is associated with.
* `iam_instance_profile` - Name of the instance profile associated with the Instance.
* `instance_state` - State of the instance. One of: `pending`, `running`, `shutting-down`, `terminated`, `stopping`, `stopped`. See [Instance Lifecycle](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html) for more information.
* `instance_type` - Type of the Instance.
* `ipv6_addresses` - IPv6 addresses associated to the Instance, if applicable. **NOTE**: Unlike the IPv4 address, this doesn't change if you attach an EIP to the instance.
* `key_name` - Key name of the Instance.
* `launch_time` - Time the instance was launched.
* `maintenance_options` - Maintenance and recovery options for the instance.
    * `auto_recovery` - Automatic recovery behavior of the instance.
* `metadata_options` - Metadata options of the Instance.
    * `http_endpoint` - State of the metadata service: `enabled`, `disabled`.
    * `http_protocol_ipv6` - Whether the IPv6 endpoint for the instance metadata service is `enabled` or `disabled`
    * `http_tokens` - If session tokens are required: `optional`, `required`.
    * `http_put_response_hop_limit` - Desired HTTP PUT response hop limit for instance metadata requests.
    * `instance_metadata_tags` - If access to instance tags is allowed from the metadata service: `enabled`, `disabled`.
* `monitoring` - Whether detailed monitoring is enabled or disabled for the Instance (Boolean).
* `network_interface_id` - ID of the network interface that was created with the Instance.
* `outpost_arn` - ARN of the Outpost.
* `password_data` - Base-64 encoded encrypted password data for the instance. Useful for getting the administrator password for instances running Microsoft Windows. This attribute is only exported if `get_password_data` is true. See [GetPasswordData](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_GetPasswordData.html) for more information.
* `placement_group` - Placement group of the Instance.
* `placement_group_id` - Placement group ID of the Instance.
* `placement_partition_number` - Number of the partition the instance is in.
* `private_dns` - Private DNS name assigned to the Instance. Can only be used inside the Amazon EC2, and only available if you've enabled DNS hostnames for your VPC.
* `private_dns_name_options` - Options for the instance hostname.
    * `enable_resource_name_dns_aaaa_record` - Indicates whether to respond to DNS queries for instance hostnames with DNS AAAA records.
    * `enable_resource_name_dns_a_record` - Indicates whether to respond to DNS queries for instance hostnames with DNS A records.
    * `hostname_type` - Type of hostname for EC2 instances.
* `private_ip` - Private IP address assigned to the Instance.
* `public_dns` - Public DNS name assigned to the Instance. For EC2-VPC, this is only available if you've enabled DNS hostnames for your VPC.
* `public_ip` - Public IP address assigned to the Instance, if applicable. **NOTE**: If you are using an [`aws_eip`](/docs/providers/aws/r/eip.html) with your instance, you should refer to the EIP's address directly and not use `public_ip`, as this field will change after the EIP is attached.
* `root_block_device` - Root block device mappings of the Instance
    * `device_name` - Physical name of the device.
    * `delete_on_termination` - If the root block device will be deleted on termination.
    * `encrypted` - If the EBS volume is encrypted.
    * `iops` - `0` If the volume is not a provisioned IOPS image, otherwise the supported IOPS count.
    * `kms_key_arn` - ARN of KMS Key, if EBS volume is encrypted.
    * `multi_availability_zone_configuration` - EBS Multi-AZ configuration with one standby AZ. See [`multi_availability_zone_configuration`](#multi_availability_zone_configuration-block) below.
    * `throughput` - Throughput of the volume, in MiB/s.
    * `volume_size` - Size of the volume, in GiB.
    * `volume_type` - Type of the volume.
* `secondary_private_ips` - Secondary private IPv4 addresses assigned to the instance's primary network interface (eth0) in a VPC.
* `security_groups` - Associated security groups.
* `source_dest_check` - Whether the network interface performs source/destination checking (Boolean).
* `subnet_id` - VPC subnet ID.
* `tags` - Map of tags assigned to the Instance.
* `tenancy` - Tenancy of the instance: `dedicated`, `default`, `host`.
* `user_data` - SHA-1 hash of User Data supplied to the Instance.
* `user_data_base64` - Base64 encoded contents of User Data supplied to the Instance. Valid UTF-8 contents can be decoded with the [`base64decode` function](https://www.terraform.io/docs/configuration/functions/base64decode.html). This attribute is only exported if `get_user_data` is true.
* `vpc_security_group_ids` - Associated security groups in a non-default VPC.

### `multi_availability_zone_configuration` Block

For Multi-AZ block devices, the active and standby AZ attributes report the current volume roles. After volume failover, these attributes exchange roles. The `availability_zone` attribute continues to report the instance location.

The `multi_availability_zone_configuration` objects in `ebs_block_device` and `root_block_device` export:

* `active_availability_zone` - Name of the active AZ.
* `active_availability_zone_id` - ID of the active AZ.
* `configuration_type` - Multi-AZ configuration type.
* `standby_availability_zone` - Name of the standby AZ.
* `standby_availability_zone_id` - ID of the standby AZ.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `read` - (Default `20m`)
