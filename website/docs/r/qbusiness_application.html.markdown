---
subcategory: "Amazon Q Business"
layout: "aws"
page_title: "AWS: aws_qbusiness_application"
description: |-
  Provides a Q Business Application resource.
---

# Resource: aws_qbusiness_application

Provides a Q Business Application resource.

## Example Usage

```terraform
resource "aws_qbusiness_application" "example" {
  display_name                 = "example-app"
  iam_service_role_arn         = aws_iam_role.example.arn
  identity_center_instance_arn = tolist(data.aws_ssoadmin_instances.example.arns)[0]

  attachments_configuration {
    attachments_control_mode = "ENABLED"
  }
}
```

## Argument Reference

The following arguments are required:

* `attachments_configuration` - (Required) Information about whether file upload functionality is activated or deactivated for your end user. See [`attachments_configuration`](#attachments_configuration-block) below.
* `display_name` - (Required) Name of the Amazon Q application.
* `iam_service_role_arn` - (Required) ARN of an IAM role with permissions to access your Amazon CloudWatch logs and metrics.
* `identity_center_instance_arn` - (Required) ARN of the IAM Identity Center instance you are either creating for — or connecting to — your Amazon Q Business application.

The following arguments are optional:

* `description` - (Optional) Description of the Amazon Q application.
* `encryption_configuration` - (Optional) Information about encryption configuration. See [`encryption_configuration`](#encryption_configuration-block) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `attachments_configuration` Block

* `attachments_control_mode` - (Required) Status information about whether file upload functionality is activated or deactivated for your end user. Valid values are `ENABLED` and `DISABLED`.

### `encryption_configuration` Block

* `kms_key_id` - (Required) Identifier of the AWS KMS key that is used to encrypt your data. Amazon Q doesn't support asymmetric keys.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Q Business application.
* `id` - ID of the Q Business application.
* `identity_center_application_arn` - ARN of the AWS IAM Identity Center application attached to your Amazon Q Business application.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import a Q Business Application using the `id`. For example:

```terraform
import {
  to = aws_qbusiness_application.example
  id = "id-12345678"
}
```

Using `terraform import`, import a Q Business Application using the `id`. For example:

```console
% terraform import aws_qbusiness_application.example id-12345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `qbusiness:GetApplication`
- `qbusiness:ListTagsForResource`

### Write (`apply`)

- `iam:PassRole`
- `qbusiness:CreateApplication`
- `qbusiness:DeleteApplication`
- `qbusiness:GetApplication`
- `qbusiness:ListTagsForResource`
- `qbusiness:TagResource`
- `qbusiness:UntagResource`
- `qbusiness:UpdateApplication`
