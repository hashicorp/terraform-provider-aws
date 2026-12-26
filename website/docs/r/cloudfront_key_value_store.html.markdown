---
subcategory: "CloudFront"
layout: "aws"
page_title: "AWS: aws_cloudfront_key_value_store"
description: |-
  Terraform resource for managing an AWS CloudFront Key Value Store.
---

# Resource: aws_cloudfront_key_value_store

Terraform resource for managing an AWS CloudFront Key Value Store.

## Example Usage

### Basic Usage

```terraform
resource "aws_cloudfront_key_value_store" "example" {
  name    = "ExampleKeyValueStore"
  comment = "This is an example key value store"
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Unique name for your CloudFront KeyValueStore.

The following arguments are optional:

* `comment` - (Optional) Comment.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN identifying your CloudFront KeyValueStore.
* `etag` - ETag hash of the KeyValueStore.
* `id` - A unique identifier for the KeyValueStore.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_cloudfront_key_value_store.example
  identity = {
    name = "example_store"
  }
}

resource "aws_cloudfront_key_value_store" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `name` (String) Name of the CloudFront Key Value Store.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import CloudFront Key Value Store using the `name`. For example:

```terraform
import {
  to = aws_cloudfront_key_value_store.example
  id = "example_store"
}
```

Using `terraform import`, import CloudFront Key Value Store using the `name`. For example:

```console
% terraform import aws_cloudfront_key_value_store.example example_store
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `cloudfront:DescribeKeyValueStore`
- `cloudfront:ListTagsForResource`

### Write (`apply`)

- `cloudfront:CreateKeyValueStore`
- `cloudfront:DeleteKeyValueStore`
- `cloudfront:DescribeKeyValueStore`
- `cloudfront:ListTagsForResource`
- `cloudfront:TagResource`
- `cloudfront:UntagResource`
- `cloudfront:UpdateKeyValueStore`
