---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_failover_volumes"
description: |-
  Fails over eligible EC2 volumes to their target topology.
---

# Action: aws_ec2_failover_volumes

~> **Note:** This action requires Terraform 1.14 or later.

!> **Note:** This action changes the active Availability Zone for one or more EC2 volumes. The failover can interrupt or affect I/O for workloads that use the volumes. Terraform does not plan or reconcile this operational change. Confirm that the volumes, attached instances, and applications can tolerate the failover before you run this action.

Fails over one EC2 volume or all eligible EC2 volumes attached to an instance from a specified source active Availability Zone. Amazon EC2 selects the target topology. The action waits until each volume reports the returned active and standby Availability Zones and enters the `available` or `in-use` state.

If the target topology and usable volume state do not appear before the invoke timeout, the action returns a timeout error. The EC2 operation might continue.

The action does not verify failover readiness, replication health, or application I/O. A successful action means that every returned volume reports its complete target topology in a usable volume state.

Set the source Availability Zone to the AZ you intend to fail over from. Use a fixed value. References to a Multi-AZ volume's `availability_zone` follow the active replica and can cause a later invocation to reverse the failover. If the specified source Availability Zone already reports as a standby, the action returns successfully without starting another failover.

Amazon EC2 rejects simultaneous failover operations that select the same volume. Run actions with overlapping selections in sequence.

The action requires `ec2:DescribeVolumes` and `ec2:FailoverVolumes` permissions. Instance selection also requires `ec2:DescribeInstances` to verify the instance's Availability Zone for a repeated request. If the IAM policy restricts `ec2:FailoverVolumes` by resource or AZ, allow the affected volumes and instances in both AZs. See [Control access with IAM](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html#ebs-maz-iam).

## Example Usage

### Basic Usage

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

action "aws_ec2_failover_volumes" "example" {
  config {
    volume_id                       = aws_ebs_volume.example.id
    source_active_availability_zone = "us-west-2a"
  }
}
```

### Fail Over Volumes Attached to an Instance

```terraform
data "aws_ssm_parameter" "example" {
  name = "/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64"
}

resource "aws_instance" "example" {
  ami               = data.aws_ssm_parameter.example.value
  availability_zone = "us-west-2a"
  instance_type     = "m7i.large"

  root_block_device {
    volume_type = "gp3"

    multi_availability_zone_configuration {
      configuration_type        = "multi-az-1"
      standby_availability_zone = "us-west-2b"
    }
  }
}

action "aws_ec2_failover_volumes" "example" {
  config {
    instance_id                     = aws_instance.example.id
    source_active_availability_zone = aws_instance.example.availability_zone

    timeouts {
      invoke = "10m"
    }
  }
}
```

### Use an Action Trigger

Before you create or update the trigger, confirm that the standby replica is ready for failover.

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

action "aws_ec2_failover_volumes" "example" {
  config {
    volume_id                       = aws_ebs_volume.example.id
    source_active_availability_zone = "us-west-2a"
  }
}

resource "terraform_data" "failover" {
  input = "request-1"

  lifecycle {
    action_trigger {
      events  = [before_create, before_update]
      actions = [action.aws_ec2_failover_volumes.example]
    }
  }
}
```

## Argument Reference

This action supports the following arguments:

Amazon EC2 selects the target AZ. To fail back, set the source selector to the current active AZ and invoke the action again. For `instance_id`, select an instance in that AZ. For `volume_id`, if the volume is attached, make sure it has an attachment in the active AZ before you invoke the action.

* `instance_id` - (Optional) ID of the EC2 instance whose eligible volumes will fail over. Specify exactly one of `instance_id` or `volume_id`.
* `region` - (Optional) Region where this action will run. Defaults to the Region in the provider configuration.
* `source_active_availability_zone` - (Optional) Name of the source active Availability Zone. Specify exactly one of `source_active_availability_zone` or `source_active_availability_zone_id`.
* `source_active_availability_zone_id` - (Optional) ID of the source active Availability Zone. Specify exactly one of `source_active_availability_zone_id` or `source_active_availability_zone`.
* `volume_id` - (Optional) ID of the EC2 volume to fail over. Specify exactly one of `volume_id` or `instance_id`.

## Timeouts

Configuration options:

* `invoke` - (Default `10m`) Maximum time for the failover request and target topology verification.
