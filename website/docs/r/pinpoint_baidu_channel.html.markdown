---
subcategory: "End User Messaging"
layout: "aws"
page_title: "AWS: aws_pinpoint_baidu_channel"
description: |-
  Provides an End User Messaging Baidu Channel resource.
---

# Resource: aws_pinpoint_baidu_channel

Provides an End User Messaging Baidu Channel resource.

~> **Note:** All arguments including the API Key and Secret Key will be stored in the raw state as plain-text.
[Read more about sensitive data in state](https://www.terraform.io/docs/state/sensitive-data.html).

## Example Usage

```terraform
resource "aws_pinpoint_app" "app" {}

resource "aws_pinpoint_baidu_channel" "channel" {
  application_id = aws_pinpoint_app.app.application_id
  api_key        = ""
  secret_key     = ""
}
```

## Argument Reference

This resource supports the following arguments:

* `api_key` - (Required) Platform credential API key from Baidu.
* `application_id` - (Required) Application ID.
* `enabled` - (Optional) Whether to enable the channel. Defaults to `true`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `secret_key` - (Required) Platform credential Secret key from Baidu.

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import End User Messaging Baidu Channel using the `application-id`. For example:

```terraform
import {
  to = aws_pinpoint_baidu_channel.channel
  id = "application-id"
}
```

Using `terraform import`, import End User Messaging Baidu Channel using the `application-id`. For example:

```console
% terraform import aws_pinpoint_baidu_channel.channel application-id
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `mobiletargeting:GetBaiduChannel`

### Write (`apply`)

- `mobiletargeting:DeleteBaiduChannel`
- `mobiletargeting:GetBaiduChannel`
- `mobiletargeting:UpdateBaiduChannel`
