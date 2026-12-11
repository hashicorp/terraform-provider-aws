---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_image_block_public_access"
description: |-
  Provides a regional public access block for AMIs. This prevents AMIs from being made publicly accessible.
---

# Resource: aws_ec2_image_block_public_access

Provides a regional public access block for AMIs. This prevents AMIs from being made publicly accessible.
If you already have public AMIs, they will remain publicly available.

~> **NOTE:** Deleting this resource does not change the block public access value, the resource in simply removed from state instead.

## Example Usage

```terraform
# Prevent making AMIs publicly accessible in the region and account for which the provider is configured
resource "aws_ec2_image_block_public_access" "test" {
  state = "block-new-sharing"
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `state` - (Required) The state of block public access for AMIs at the account level in the configured AWS Region. Valid values: `unblocked` and `block-new-sharing`.

## Attribute Reference

This resource exports no additional attributes.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `update` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ec2_image_block_public_access.example
  identity = {
    region = "us-east-1"
  }
}

resource "aws_ec2_image_block_public_access" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:GetImageBlockPublicAccessState`

### Write (`apply`)

- `ec2:DisableImageBlockPublicAccess`
- `ec2:EnableImageBlockPublicAccess`
- `ec2:GetImageBlockPublicAccessState`
