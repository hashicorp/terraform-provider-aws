---
subcategory: "S3 (Simple Storage)"
layout: "aws"
page_title: "AWS: aws_s3_bucket_default_storage_class"
description: |-
  Manages the default storage class for an S3 general purpose bucket.
---

# Resource: aws_s3_bucket_default_storage_class

Manages the [default storage class](https://docs.aws.amazon.com/AmazonS3/latest/API/API_PutBucketDefaultStorageClass.html) for an S3 general purpose bucket. S3 applies this setting to new objects when the write request omits the storage class. Existing objects retain their storage class.

~> **Note:** Destroying this resource resets the bucket default to `STANDARD`.

## Example Usage

```terraform
resource "aws_s3_bucket" "example" {
  bucket = "example-bucket"
}

resource "aws_s3_bucket_default_storage_class" "example" {
  bucket                = aws_s3_bucket.example.bucket
  default_storage_class = "INTELLIGENT_TIERING"
}
```

## Argument Reference

This resource supports the following arguments:

* `bucket` - (Required, Forces new resource) Name of the general purpose S3 bucket.
* `default_storage_class` - (Required) Storage class for new objects. Valid values are `STANDARD` and `INTELLIGENT_TIERING`.
* `region` - (Optional) Region where this resource will be [managed](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-region). Defaults to the Region set in the provider configuration.

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.12.0 and later, use the `identity` attribute to import the default storage class by bucket name.

```terraform
import {
  to = aws_s3_bucket_default_storage_class.example
  identity = {
    bucket = "example-bucket"
  }
}
```

### Identity Schema

#### Required

* `bucket` (String) S3 bucket name.

#### Optional

* `account_id` (String) AWS account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an `import` block with the bucket name as the ID.

```terraform
import {
  to = aws_s3_bucket_default_storage_class.example
  id = "example-bucket"
}
```

To import the default storage class using the CLI, specify the bucket name.

```console
% terraform import aws_s3_bucket_default_storage_class.example example-bucket
```
