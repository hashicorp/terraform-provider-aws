---
subcategory: "CloudFront"
layout: "aws"
page_title: "AWS: aws_cloudfront_function"
description: |-
  Provides a CloudFront Function resource. With CloudFront Functions in Amazon CloudFront, you can write lightweight functions in JavaScript for high-scale, latency-sensitive CDN customizations.
---

# Resource: aws_cloudfront_function

Provides a CloudFront Function resource. With CloudFront Functions in Amazon CloudFront, you can write lightweight functions in JavaScript for high-scale, latency-sensitive CDN customizations.

See [CloudFront Functions](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cloudfront-functions.html)

~> **NOTE:** You cannot delete a function if it’s associated with a cache behavior. First, update your distributions to remove the function association from all cache behaviors, then delete the function.

## Example Usage

### Basic Example

```terraform
resource "aws_cloudfront_function" "test" {
  name    = "test"
  runtime = "cloudfront-js-2.0"
  comment = "my function"
  publish = true
  code    = file("${path.module}/function.js")
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Unique name for your CloudFront Function. Valid names contain only alphanumeric characters, hyphens, and underscores, and must be between 1 and 64 characters.
* `code` - (Required) Source code of the function. Must be between 1 and 40960 bytes.
* `runtime` - (Required) Identifier of the function's runtime. Valid values are `cloudfront-js-1.0` and `cloudfront-js-2.0`.

The following arguments are optional:

* `comment` - (Optional) Comment. Must not exceed 128 characters.
* `publish` - (Optional) Whether to publish creation/change as Live CloudFront Function Version. Defaults to `true`.
* `key_value_store_associations` - (Optional) List of `aws_cloudfront_key_value_store` ARNs to be associated to the function. AWS limits associations to one key value store per function.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN identifying your CloudFront Function.
* `etag` - ETag hash of the function. This is the value for the `DEVELOPMENT` stage of the function.
* `live_stage_etag` - ETag hash of any `LIVE` stage of the function.
* `status` - Status of the function. Can be `UNPUBLISHED`, `UNASSOCIATED` or `ASSOCIATED`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import CloudFront Functions using the `name`. For example:

```terraform
import {
  to = aws_cloudfront_function.test
  id = "my_test_function"
}
```

Using `terraform import`, import CloudFront Functions using the `name`. For example:

```console
% terraform import aws_cloudfront_function.test my_test_function
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `cloudfront:DescribeFunction`
- `cloudfront:GetFunction`
- `cloudfront:ListTagsForResource`

### Write (`apply`)

- `cloudfront:CreateFunction`
- `cloudfront:DeleteFunction`
- `cloudfront:DescribeFunction`
- `cloudfront:GetFunction`
- `cloudfront:ListTagsForResource`
- `cloudfront:PublishFunction`
- `cloudfront:TagResource`
- `cloudfront:UntagResource`
- `cloudfront:UpdateFunction`
