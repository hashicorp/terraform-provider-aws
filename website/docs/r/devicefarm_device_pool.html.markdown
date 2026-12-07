---
subcategory: "Device Farm"
layout: "aws"
page_title: "AWS: aws_devicefarm_device_pool"
description: |-
  Provides a Devicefarm device_pool
---

# Resource: aws_devicefarm_device_pool

Provides a resource to manage AWS Device Farm Device Pools.

## Example Usage

```terraform
resource "aws_devicefarm_device_pool" "example" {
  name        = "example"
  project_arn = aws_devicefarm_project.example.arn
  rule {
    attribute = "OS_VERSION"
    operator  = "EQUALS"
    value     = "\"AVAILABLE\""
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Required) The name of the Device Pool
* `project_arn` - (Required) The ARN of the project for the device pool.
* `rule` - (Required) The device pool's rules. See [Rule](#rule).
* `description` - (Optional) The device pool's description.
* `max_devices` - (Optional) The number of devices that Device Farm can add to your device pool.
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### Rule

* `attribute` - (Optional) The rule's stringified attribute. Valid values are: `APPIUM_VERSION`, `ARN`, `AVAILABILITY`, `FLEET_TYPE`, `FORM_FACTOR`, `INSTANCE_ARN`, `INSTANCE_LABELS`, `MANUFACTURER`, `MODEL`, `OS_VERSION`, `PLATFORM`, `REMOTE_ACCESS_ENABLED`, `REMOTE_DEBUG_ENABLED`.
* `operator` - (Optional) Specifies how Device Farm compares the rule's attribute to the value. For the operators that are supported by each attribute. Valid values are: `EQUALS`, `NOT_IN`, `IN`, `GREATER_THAN`, `GREATER_THAN_OR_EQUALS`, `LESS_THAN`, `LESS_THAN_OR_EQUALS`, `CONTAINS`.
* `value` - (Optional) The rule's value.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of this Device Pool
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_devicefarm_device_pool.example
  identity = {
    "arn" = "arn:aws:devicefarm:us-west-2:123456789012:devicepool:4e7e7e7e-7e7e-7e7e-7e7e-7e7e7e7e7e7e/a1b2c3d4-5678-90ab-cdef-EXAMPLE11111"
  }
}

resource "aws_devicefarm_device_pool" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Device Farm device pool.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import DeviceFarm Device Pools using their ARN. For example:

```terraform
import {
  to = aws_devicefarm_device_pool.example
  id = "arn:aws:devicefarm:us-west-2:123456789012:devicepool:4fa784c7-ccb4-4dbf-ba4f-02198320daa1/4fa784c7-ccb4-4dbf-ba4f-02198320daa1"
}
```

Using `terraform import`, import DeviceFarm Device Pools using their ARN. For example:

```console
% terraform import aws_devicefarm_device_pool.example arn:aws:devicefarm:us-west-2:123456789012:devicepool:4fa784c7-ccb4-4dbf-ba4f-02198320daa1/4fa784c7-ccb4-4dbf-ba4f-02198320daa1
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `devicefarm:GetDevicePool`
- `devicefarm:ListTagsForResource`

### Write (`apply`)

- `devicefarm:CreateDevicePool`
- `devicefarm:DeleteDevicePool`
- `devicefarm:GetDevicePool`
- `devicefarm:ListTagsForResource`
- `devicefarm:TagResource`
- `devicefarm:UntagResource`
- `devicefarm:UpdateDevicePool`
