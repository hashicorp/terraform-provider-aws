---
subcategory: "Auto Scaling"
layout: "aws"
page_title: "AWS: aws_launch_configuration"
description: |-
  Provides a resource to create a new launch configuration, used for Auto Scaling groups.
---

# Resource: aws_launch_configuration

Provides a resource to create a new launch configuration, used for Auto Scaling groups.

!> **WARNING:** The use of launch configurations is discouraged in favor of launch templates. Read more in the [AWS EC2 Documentation](https://docs.aws.amazon.com/autoscaling/ec2/userguide/launch-configurations.html).

-> **Note** When using `aws_launch_configuration` with `aws_autoscaling_group`, it is recommended to use the `name_prefix` (Optional) instead of the `name` (Optional) attribute. This will allow Terraform lifecycles to detect changes to the launch configuration and update the Auto Scaling group correctly.

Each of the `*_block_device` attributes controls a portion of the AWS
Launch Configuration's "Block Device Mapping". It's a good idea to familiarize yourself with [AWS's Block Device
Mapping docs](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/block-device-mapping-concepts.html)
to understand the implications of using these attributes.

Each AWS Instance type has a different set of Instance Store block devices
available for attachment. AWS [publishes a
list](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html#StorageOnInstanceTypes)
of which ephemeral devices are available on each type. The devices are always
identified by the `virtual_name` in the format `ephemeral{0..N}`.

~> **NOTE:** Changes to `*_block_device` configuration of _existing_ resources
cannot currently be detected by Terraform. After updating to block device
configuration, resource recreation can be manually triggered by using the
[`taint` command](https://www.terraform.io/docs/commands/taint.html).

## Example Usage

```terraform
data "aws_ami" "ubuntu" {
  most_recent = true

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd/ubuntu-trusty-14.04-amd64-server-*"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }

  owners = ["099720109477"] # Canonical
}

resource "aws_launch_configuration" "as_conf" {
  name          = "web_config"
  image_id      = data.aws_ami.ubuntu.id
  instance_type = "t2.micro"
}
```

### Using with Auto Scaling groups

Launch Configurations cannot be updated after creation with the Amazon
Web Service API. In order to update a Launch Configuration, Terraform will
destroy the existing resource and create a replacement. In order to effectively
use a Launch Configuration resource with an [Auto Scaling group resource](/docs/providers/aws/r/autoscaling_group.html),
it's recommended to specify `create_before_destroy` in a [lifecycle](https://www.terraform.io/docs/configuration/meta-arguments/lifecycle.html) block.
Either omit the Launch Configuration `name` attribute, or specify a partial name
with `name_prefix`.  Example:

```terraform
data "aws_ami" "ubuntu" {
  most_recent = true

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd/ubuntu-trusty-14.04-amd64-server-*"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }

  owners = ["099720109477"] # Canonical
}

resource "aws_launch_configuration" "as_conf" {
  name_prefix   = "terraform-lc-example-"
  image_id      = data.aws_ami.ubuntu.id
  instance_type = "t2.micro"

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_autoscaling_group" "bar" {
  name                 = "terraform-asg-example"
  launch_configuration = aws_launch_configuration.as_conf.name
  min_size             = 1
  max_size             = 2

  lifecycle {
    create_before_destroy = true
  }
}
```

With this setup Terraform generates a unique name for your Launch
Configuration and can then update the Auto Scaling group without conflict before
destroying the previous Launch Configuration.

### Using with Spot Instances

Launch configurations can set the spot instance pricing to be used for the
Auto Scaling group to reserve instances. Simply specifying the `spot_price`
parameter will set the price on the Launch Configuration which will attempt to
reserve your instances at this price.  See the [AWS Spot Instance
documentation](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-spot-instances.html)
for more information or how to launch [Spot Instances](/docs/providers/aws/r/spot_instance_request.html) with Terraform.

```terraform
data "aws_ami" "ubuntu" {
  most_recent = true

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd/ubuntu-trusty-14.04-amd64-server-*"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }

  owners = ["099720109477"] # Canonical
}

resource "aws_launch_configuration" "as_conf" {
  image_id      = data.aws_ami.ubuntu.id
  instance_type = "m4.large"
  spot_price    = "0.001"

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_autoscaling_group" "bar" {
  name                 = "terraform-asg-example"
  launch_configuration = aws_launch_configuration.as_conf.name
}
```

## Argument Reference

The following arguments are required:

* `image_id` - (Required) EC2 image ID to launch.
* `instance_type` - (Required) Size of instance to launch.

The following arguments are optional:

* `associate_public_ip_address` - (Optional) Associate a public IP address with an instance in a VPC.
* `ebs_block_device` - (Optional) Additional EBS block devices to attach to the instance. See [`ebs_block_device`](#ebs_block_device-block) below for details.
* `ebs_optimized` - (Optional) If true, the launched EC2 instance will be EBS-optimized.
* `enable_monitoring` - (Optional) Enables/disables detailed monitoring. This is enabled by default.
* `ephemeral_block_device` - (Optional) Customize Ephemeral (also known as "Instance Store") volumes on the instance. See [`ephemeral_block_device`](#ephemeral_block_device-block) below for details.
* `iam_instance_profile` - (Optional) Name attribute of the IAM instance profile to associate with launched instances.
* `key_name` - (Optional) Key name that should be used for the instance.
* `metadata_options` - (Optional) Metadata options for the instance. See [`metadata_options`](#metadata_options-block) below for details.
* `name` - (Optional) Name of the launch configuration. If you leave this blank, Terraform will auto-generate a unique name. Conflicts with `name_prefix`.
* `name_prefix` - (Optional) Creates a unique name beginning with the specified prefix. Conflicts with `name`.
* `placement_tenancy` - (Optional) Tenancy of the instance. Valid values are `default` or `dedicated`, see [AWS's Create Launch Configuration](http://docs.aws.amazon.com/AutoScaling/latest/APIReference/API_CreateLaunchConfiguration.html) for more details.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `root_block_device` - (Optional) Customize details about the root block device of the instance. See [`root_block_device`](#root_block_device-block) below for details.
* `security_groups` - (Optional) List of associated security group IDs.
* `spot_price` - (Optional) Maximum price to use for reserving spot instances. Defaults to the on-demand price.
* `user_data` - (Optional) User data to provide when launching the instance. Do not pass gzip-compressed data via this argument; see `user_data_base64` instead.
* `user_data_base64` - (Optional) Can be used instead of `user_data` to pass base64-encoded binary data directly. Use this instead of `user_data` whenever the value is not a valid UTF-8 string. For example, gzip-encoded user data must be base64-encoded and passed via this argument to avoid corruption.

### `ebs_block_device` Block

Modifying any of the `ebs_block_device` settings requires resource replacement.

* `delete_on_termination` - (Optional) Whether the volume should be destroyed on instance termination (Default: `true`).
* `device_name` - (Required) Name of the device to mount.
* `encrypted` - (Optional) Whether the volume should be encrypted or not. Defaults to `false`.
* `iops` - (Optional) Amount of provisioned [IOPS](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ebs-io-characteristics.html). This must be set with a `volume_type` of `"io1"`.
* `no_device` - (Optional) Whether the device in the block device mapping of the AMI is suppressed.
* `snapshot_id` - (Optional) Snapshot ID to mount.
* `throughput` - (Optional) Throughput (MiBps) to provision for a `gp3` volume.
* `volume_size` - (Optional) Size of the volume in gigabytes.
* `volume_type` - (Optional) Type of volume. Can be `standard`, `gp2`, `gp3`, `st1`, `sc1` or `io1`.

### `ephemeral_block_device` Block

* `device_name` - (Required) Name of the block device to mount on the instance.
* `no_device` - (Optional) Whether the device in the block device mapping of the AMI is suppressed.
* `virtual_name` - (Optional) [Instance Store Device Name](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html#InstanceStoreDeviceNames).

### `metadata_options` Block

* `http_endpoint` - (Optional) State of the metadata service: `enabled`, `disabled`.
* `http_put_response_hop_limit` - (Optional) Desired HTTP PUT response hop limit for instance metadata requests.
* `http_tokens` - (Optional) If session tokens are required: `optional`, `required`.

### `root_block_device` Block

-> Modifying any of the `root_block_device` settings requires resource replacement.

* `delete_on_termination` - (Optional) Whether the volume should be destroyed on instance termination. Defaults to `true`.
* `encrypted` - (Optional) Whether the volume should be encrypted or not. Defaults to `false`.
* `iops` - (Optional) Amount of provisioned [IOPS](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ebs-io-characteristics.html). This must be set with a `volume_type` of `io1`.
* `throughput` - (Optional) Throughput (MiBps) to provision for a `gp3` volume.
* `volume_size` - (Optional) Size of the volume in gigabytes.
* `volume_type` - (Optional) Type of volume. Can be `standard`, `gp2`, `gp3`, `st1`, `sc1` or `io1`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the launch configuration.
* `id` - ID of the launch configuration.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_launch_configuration.example
  identity = {
    name = "example"
  }
}

resource "aws_launch_configuration" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `name` (String) name of the launch configuration.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import launch configurations using the `name`. For example:

```terraform
import {
  to = aws_launch_configuration.example
  id = "example"
}
```

Using `terraform import`, import launch configurations using the `name`. For example:

```console
% terraform import aws_launch_configuration.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `autoscaling:DescribeLaunchConfigurations`
- `ec2:DescribeImages`

### Write (`apply`)

- `autoscaling:CreateLaunchConfiguration`
- `autoscaling:DeleteLaunchConfiguration`
- `autoscaling:DescribeLaunchConfigurations`
- `ec2:DescribeImages`
- `iam:PassRole`
