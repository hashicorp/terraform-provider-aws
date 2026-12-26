---
subcategory: "AppConfig"
layout: "aws"
page_title: "AWS: aws_appconfig_extension"
description: |-
  Provides an AppConfig Extension resource.
---

# Resource: aws_appconfig_extension

Provides an AppConfig Extension resource.

## Example Usage

```terraform
resource "aws_sns_topic" "test" {
  name = "test"
}

data "aws_iam_policy_document" "test" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["appconfig.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "test" {
  name               = "test"
  assume_role_policy = data.aws_iam_policy_document.test.json
}

resource "aws_appconfig_extension" "test" {
  name        = "test"
  description = "test description"
  action_point {
    point = "ON_DEPLOYMENT_COMPLETE"
    action {
      name     = "test"
      role_arn = aws_iam_role.test.arn
      uri      = aws_sns_topic.test.arn
    }
  }
  tags = {
    Type = "AppConfig Extension"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `action_point` - (Required) Action points defined in the extension. [Detailed below](#action_point-block).
* `description` - (Optional) Information about the extension.
* `name` - (Required) Name for the extension. Each extension name in your account must be unique. Extension versions use the same name.
* `parameter` - (Optional) Parameters accepted by the extension. You specify parameter values when you associate the extension to an AppConfig resource by using the CreateExtensionAssociation API action. For Lambda extension actions, these parameters are included in the Lambda request object. [Detailed below](#parameter-block).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `action_point` Block

Defines the actions the extension performs during the AppConfig workflow and at which point those actions are performed. The `action_point` configuration block supports the following arguments:

* `action` - (Required) Action the extension performs during the AppConfig workflow. [Detailed below](#action-block).
* `point` - (Required) Point at which to perform the defined actions. Valid points are `PRE_CREATE_HOSTED_CONFIGURATION_VERSION`, `PRE_START_DEPLOYMENT`, `ON_DEPLOYMENT_START`, `ON_DEPLOYMENT_STEP`, `ON_DEPLOYMENT_BAKING`, `ON_DEPLOYMENT_COMPLETE`, `ON_DEPLOYMENT_ROLLED_BACK`.

#### `action` Block

The `action` configuration block supports configuring any number of the following arguments:

* `description` - (Optional) Information about the action.
* `name` - (Required) Action name.
* `role_arn` - (Optional) ARN for an Identity and Access Management assume role.
* `uri` - (Required) Extension URI associated to the action point in the extension definition. The URI can be an ARN for one of the following: an Lambda function, an Amazon Simple Queue Service queue, an Amazon Simple Notification Service topic, or the Amazon EventBridge default event bus.

#### `parameter` Block

The `parameter` configuration block supports configuring any number of the following arguments:

* `description` - (Optional) Information about the parameter.
* `name` - (Required) Parameter name.
* `required` - (Optional) Whether a parameter value must be specified in the extension association.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the AppConfig Extension.
* `id` - AppConfig Extension ID.
* `version` - Version number for the extension.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import AppConfig Extensions using their extension ID. For example:

```terraform
import {
  to = aws_appconfig_extension.example
  id = "71rxuzt"
}
```

Using `terraform import`, import AppConfig Extensions using their extension ID. For example:

```console
% terraform import aws_appconfig_extension.example 71rxuzt
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `appconfig:GetExtension`
- `appconfig:ListTagsForResource`

### Write (`apply`)

- `appconfig:CreateExtension`
- `appconfig:DeleteExtension`
- `appconfig:GetExtension`
- `appconfig:ListTagsForResource`
- `appconfig:TagResource`
- `appconfig:UntagResource`
- `appconfig:UpdateExtension`
- `iam:PassRole`
