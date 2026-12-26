---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_serial_console_access"
description: |-
  Manages whether serial console access is enabled for your AWS account in the current AWS region.
---

# Resource: aws_ec2_serial_console_access

Provides a resource to manage whether serial console access is enabled for your AWS account in the current AWS region.

~> **NOTE:** Removing this Terraform resource disables serial console access.

## Example Usage

```terraform
resource "aws_ec2_serial_console_access" "example" {
  enabled = true
}
```

## Argument Reference

This resource supports the following arguments:

* `enabled` - (Optional) Whether or not serial console access is enabled. Valid values are `true` or `false`. Defaults to `true`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ec2_serial_console_access.example
  identity = {
    region = "us-east-1"
  }
}

resource "aws_ec2_serial_console_access" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import serial console access state. For example:

```terraform
import {
  to = aws_ec2_serial_console_access.example
  id = "default"
}
```

Using `terraform import`, import serial console access state. For example:

```console
% terraform import aws_ec2_serial_console_access.example default
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:GetSerialConsoleAccessStatus`

### Write (`apply`)

- `ec2:DisableSerialConsoleAccess`
- `ec2:EnableSerialConsoleAccess`
- `ec2:GetSerialConsoleAccessStatus`
