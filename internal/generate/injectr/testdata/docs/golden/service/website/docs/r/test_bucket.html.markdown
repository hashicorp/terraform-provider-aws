---
subcategory: "S3 (Simple Storage)"
layout: "aws"
page_title: "AWS: aws_test_bucket"
description: |-
  Manages a test bucket.
---

# Resource: aws_test_bucket

Manages a test bucket.

## Import

Text.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `s3:PutBucketTagging`

### Write (`apply`)

- `s3-object-lambda:PutObject`
- `s3:GetObject`
- `s3:PutBucketTagging`
