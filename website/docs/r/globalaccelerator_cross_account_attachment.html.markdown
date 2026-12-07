---
subcategory: "Global Accelerator"
layout: "aws"
page_title: "AWS: aws_globalaccelerator_cross_account_attachment"
description: |-
  Terraform resource for managing an AWS Global Accelerator Cross Account Attachment.
---

# Resource: aws_globalaccelerator_cross_account_attachment

Terraform resource for managing an AWS Global Accelerator Cross Account Attachment.

## Example Usage

### Basic Usage

```terraform
resource "aws_globalaccelerator_cross_account_attachment" "example" {
  name = "example-cross-account-attachment"
}
```

### Usage with Optional Arguments

```terraform
resource "aws_globalaccelerator_cross_account_attachment" "example" {
  name       = "example-cross-account-attachment"
  principals = ["123456789012"]

  resource {
    endpoint_id = "arn:aws:elasticloadbalancing:us-west-2:123456789012:loadbalancer/app/my-load-balancer/50dc6c495c0c9188"
    region      = "us-west-2"
  }
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the Cross Account Attachment.

The following arguments are optional:

* `principals` - (Optional) List of AWS account IDs that are allowed to associate resources with the accelerator.
* `resource` - (Optional) List of resources to be associated with the accelerator. See [`resource`](#resource-block) below.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `resource` Block

* `cidr_block` - (Optional) IP address range, in CIDR format, that is specified as resource.
* `endpoint_id` - (Optional) Endpoint ID for the endpoint that is specified as a AWS resource.
* `region` - (Optional) AWS Region where a shared endpoint resource is located.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Cross Account Attachment.
* `created_time` - Creation Time when the Cross Account Attachment.
* `id` - ID of the Cross Account Attachment.
* `last_modified_time` - Last modified time of the Cross Account Attachment.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_globalaccelerator_cross_account_attachment.example
  identity = {
    "arn" = "arn:aws:globalaccelerator::123456789012:attachment/1234abcd-abcd-1234-abcd-1234abcdefgh"
  }
}

resource "aws_globalaccelerator_cross_account_attachment" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Global Accelerator cross-account attachment.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Global Accelerator Cross Account Attachment using the `arn`. For example:

```terraform
import {
  to = aws_globalaccelerator_cross_account_attachment.example
  id = "arn:aws:globalaccelerator::012345678910:attachment/01234567-abcd-8910-efgh-123456789012"
}
```

Using `terraform import`, import Global Accelerator Cross Account Attachment using the `arn`. For example:

```console
% terraform import aws_globalaccelerator_cross_account_attachment.example arn:aws:globalaccelerator::012345678910:attachment/01234567-abcd-8910-efgh-123456789012
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `globalaccelerator:DescribeCrossAccountAttachment`
- `globalaccelerator:ListTagsForResource`

### Write (`apply`)

- `globalaccelerator:CreateCrossAccountAttachment`
- `globalaccelerator:DeleteCrossAccountAttachment`
- `globalaccelerator:DescribeCrossAccountAttachment`
- `globalaccelerator:ListTagsForResource`
- `globalaccelerator:TagResource`
- `globalaccelerator:UntagResource`
- `globalaccelerator:UpdateCrossAccountAttachment`
