---
subcategory: "CloudFront"
layout: "aws"
page_title: "AWS: aws_cloudfront_origin_access_identity"
description: |-
  Provides a CloudFront origin access identity.
---

# Resource: aws_cloudfront_origin_access_identity

Creates an Amazon CloudFront origin access identity.

For information about CloudFront distributions, see the
[Amazon CloudFront Developer Guide](http://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html). For more information on generating
origin access identities, see
[Using an Origin Access Identity to Restrict Access to Your Amazon S3 Content](http://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-restricting-access-to-s3.html).

## Example Usage

The following example below creates a CloudFront origin access identity.

```terraform
resource "aws_cloudfront_origin_access_identity" "example" {
  comment = "Some comment"
}
```

### Using With CloudFront

Normally, when referencing an origin access identity in CloudFront, you need to
prefix the ID with the `origin-access-identity/cloudfront/` special path.
The `cloudfront_access_identity_path` allows this to be circumvented.
The below snippet demonstrates use with the `s3_origin_config` structure for the
[`aws_cloudfront_distribution`](/docs/providers/aws/r/cloudfront_distribution.html) resource:

```terraform
resource "aws_cloudfront_distribution" "example" {
  # ... other configuration ...

  origin {
    s3_origin_config {
      origin_access_identity = aws_cloudfront_origin_access_identity.example.cloudfront_access_identity_path
    }
  }
}
```

#### Updating your bucket policy

Note that the AWS API may translate the `s3_canonical_user_id` `CanonicalUser`
principal into an `AWS` IAM ARN principal when supplied in an
[`aws_s3_bucket`](/docs/providers/aws/r/s3_bucket.html) bucket policy, causing spurious diffs in Terraform. If
you see this behavior, use the `iam_arn` instead:

```terraform
data "aws_iam_policy_document" "s3_policy" {
  statement {
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.example.arn}/*"]

    principals {
      type        = "AWS"
      identifiers = [aws_cloudfront_origin_access_identity.example.iam_arn]
    }
  }
}

resource "aws_s3_bucket_policy" "example" {
  bucket = aws_s3_bucket.example.id
  policy = data.aws_iam_policy_document.s3_policy.json
}
```

## Argument Reference

This resource supports the following arguments:

* `comment` (Optional) - An optional comment for the origin access identity.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - The origin access identity ARN.
* `caller_reference` - Internal value used by CloudFront to allow future
   updates to the origin access identity.
* `cloudfront_access_identity_path` - A shortcut to the full path for the
   origin access identity to use in CloudFront, see below.
* `etag` - The current version of the origin access identity's information.
   For example: `E2QWRUHAPOMQZL`.
* `iam_arn` - A pre-generated ARN for use in S3 bucket policies (see below).
   Example: `arn:aws:iam::cloudfront:user/CloudFront Origin Access Identity
   E2QWRUHAPOMQZL`.
* `id` - The identifier for the origin access identity.
* `s3_canonical_user_id` - The Amazon S3 canonical user ID for the origin
   access identity, which you use when giving the origin access identity read
   permission to an object in Amazon S3.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import CloudFront Origin Access Identities using the `id`. For example:

```terraform
import {
  to = aws_cloudfront_origin_access_identity.origin_access
  id = "E74FTE3AEXAMPLE"
}
```

Using `terraform import`, import CloudFront Origin Access Identities using the `id`. For example:

```console
% terraform import aws_cloudfront_origin_access_identity.origin_access E74FTE3AEXAMPLE
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `cloudfront:GetCloudFrontOriginAccessIdentity`

### Write (`apply`)

- `cloudfront:CreateCloudFrontOriginAccessIdentity`
- `cloudfront:DeleteCloudFrontOriginAccessIdentity`
- `cloudfront:GetCloudFrontOriginAccessIdentity`
- `cloudfront:UpdateCloudFrontOriginAccessIdentity`
