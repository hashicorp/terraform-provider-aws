---
subcategory: "End User Messaging SMS"
layout: "aws"
page_title: "AWS: aws_pinpointsmsvoicev2_configuration_set"
description: |-
  Manages an AWS End User Messaging SMS Configuration Set.
---

# Resource: aws_pinpointsmsvoicev2_configuration_set

Manages an AWS End User Messaging SMS Configuration Set.

## Example Usage

```terraform
resource "aws_pinpointsmsvoicev2_configuration_set" "example" {
  name                 = "example-configuration-set"
  default_sender_id    = "example"
  default_message_type = "TRANSACTIONAL"
}
```

## Argument Reference

This resource supports the following arguments:

* `default_message_type` - (Optional) Default message type. Must either be "TRANSACTIONAL" or "PROMOTIONAL".
* `default_sender_id` - (Optional) Default sender ID to use for this configuration set.
* `name` - (Required) Name of the configuration set.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the configuration set.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import -out lists using the `name`. For example:

```terraform
import {
  to = aws_pinpointsmsvoicev2_configuration_set.example
  id = "example-configuration-set"
}
```

Using `terraform import`, import configuration sets using the `name`. For example:

```console
% terraform import aws_pinpointsmsvoicev2_configuration_set.example example-configuration-set
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `sms-voice:DescribeConfigurationSets`
- `sms-voice:ListTagsForResource`

### Write (`apply`)

- `sms-voice:CreateConfigurationSet`
- `sms-voice:DeleteConfigurationSet`
- `sms-voice:DeleteDefaultMessageType`
- `sms-voice:DeleteDefaultSenderId`
- `sms-voice:DescribeConfigurationSets`
- `sms-voice:ListTagsForResource`
- `sms-voice:SetDefaultMessageType`
- `sms-voice:SetDefaultSenderId`
- `sms-voice:TagResource`
- `sms-voice:UntagResource`
