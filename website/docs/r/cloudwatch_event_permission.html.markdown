---
subcategory: "EventBridge"
layout: "aws"
page_title: "AWS: aws_cloudwatch_event_permission"
description: |-
  Provides a resource to create an EventBridge permission to support cross-account events in the current account default event bus.
---

# Resource: aws_cloudwatch_event_permission

Provides a resource to create an EventBridge permission to support cross-account events in the current account default event bus.

~> **Note:** EventBridge was formerly known as CloudWatch Events. The functionality is identical.

~> **Note:** The EventBridge bus policy resource  (`aws_cloudwatch_event_bus_policy`) is incompatible with the EventBridge permission resource (`aws_cloudwatch_event_permission`) and will overwrite permissions.

## Example Usage

### Account Access

```terraform
resource "aws_cloudwatch_event_permission" "DevAccountAccess" {
  principal    = "123456789012"
  statement_id = "DevAccountAccess"
}
```

### Organization Access

```terraform
resource "aws_cloudwatch_event_permission" "OrganizationAccess" {
  principal    = "*"
  statement_id = "OrganizationAccess"

  condition {
    key   = "aws:PrincipalOrgID"
    type  = "StringEquals"
    value = aws_organizations_organization.example.id
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `principal` - (Required) The 12-digit AWS account ID that you are permitting to put events to your default event bus. Specify `*` to permit any account to put events to your default event bus, optionally limited by `condition`.
* `statement_id` - (Required) An identifier string for the external account that you are granting permissions to.
* `action` - (Optional) The action that you are enabling the other account to perform. Defaults to `events:PutEvents`.
* `condition` - (Optional) Configuration block to limit the event bus permissions you are granting to only accounts that fulfill the condition. Specified below.
* `event_bus_name` - (Optional) The name of the event bus to set the permissions on.
  If you omit this, the permissions are set on the `default` event bus.

### condition

* `key` - (Required) Key for the condition. Valid values: `aws:PrincipalOrgID`.
* `type` - (Required) Type of condition. Value values: `StringEquals`.
* `value` - (Required) Value for the key.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - The statement ID of the EventBridge permission.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_cloudwatch_event_permission.example
  identity = {
    statement_id = "DevAccountAccess"
  }
}

resource "aws_cloudwatch_event_permission" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `statement_id` (String) Statement ID of the EventBridge permission.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Permissions `event_bus_name` and `statement_id` separated by a forward slash (`/`) (if you omit `event_bus_name`, the `default` event bus will be used). For example:

```terraform
import {
  to = aws_cloudwatch_event_permission.example
  id = "example-event-bus/DevAccountAccess"
}
```

Using `terraform import`, import Permissions `event_bus_name` and `statement_id` separated by a forward slash (`/`) (if you omit `event_bus_name`, the `default` event bus will be used). For example:

```console
% terraform import aws_cloudwatch_event_permission.example example-event-bus/DevAccountAccess
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `events:DescribeEventBus`

### Write (`apply`)

- `events:DescribeEventBus`
- `events:PutPermission`
- `events:RemovePermission`
