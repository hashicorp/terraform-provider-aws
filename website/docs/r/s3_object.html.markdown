---
subcategory: "S3 (Simple Storage)"
layout: "aws"
page_title: "AWS: aws_s3_object"
description: |-
  Provides an S3 object resource.
---

# Resource: aws_s3_object

Provides an S3 object resource.

## Example Usage

### Uploading a file to a bucket

```terraform
resource "aws_s3_object" "object" {
  bucket = "your_bucket_name"
  key    = "new_object_key"
  source = "path/to/file"

  # The filemd5() function is available in Terraform 0.11.12 and later
  # For Terraform 0.11.11 and earlier, use the md5() function and the file() function:
  # etag = "${md5(file("path/to/file"))}"
  etag = filemd5("path/to/file")
}
```

### Encrypting with KMS Key

```terraform
resource "aws_kms_key" "examplekms" {
  description             = "KMS key 1"
  deletion_window_in_days = 7
}

resource "aws_s3_bucket" "examplebucket" {
  bucket = "examplebuckettftest"
}

resource "aws_s3_bucket_acl" "example" {
  bucket = aws_s3_bucket.examplebucket.id
  acl    = "private"
}

resource "aws_s3_object" "example" {
  key        = "someobject"
  bucket     = aws_s3_bucket.examplebucket.id
  source     = "index.html"
  kms_key_id = aws_kms_key.examplekms.arn
}
```

### Server Side Encryption with S3 Default Master Key

```terraform
resource "aws_s3_bucket" "examplebucket" {
  bucket = "examplebuckettftest"
}

resource "aws_s3_bucket_acl" "example" {
  bucket = aws_s3_bucket.examplebucket.id
  acl    = "private"
}

resource "aws_s3_object" "example" {
  key                    = "someobject"
  bucket                 = aws_s3_bucket.examplebucket.id
  source                 = "index.html"
  server_side_encryption = "aws:kms"
}
```

### Server Side Encryption with AWS-Managed Key

```terraform
resource "aws_s3_bucket" "examplebucket" {
  bucket = "examplebuckettftest"
}

resource "aws_s3_bucket_acl" "example" {
  bucket = aws_s3_bucket.examplebucket.id
  acl    = "private"
}

resource "aws_s3_object" "example" {
  key                    = "someobject"
  bucket                 = aws_s3_bucket.examplebucket.id
  source                 = "index.html"
  server_side_encryption = "AES256"
}
```

### S3 Object Lock

```terraform
resource "aws_s3_bucket" "examplebucket" {
  bucket = "examplebuckettftest"

  object_lock_enabled = true
}

resource "aws_s3_bucket_acl" "example" {
  bucket = aws_s3_bucket.examplebucket.id
  acl    = "private"
}

resource "aws_s3_bucket_versioning" "example" {
  bucket = aws_s3_bucket.examplebucket.id
  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_object" "examplebucket_object" {
  # Must have bucket versioning enabled first
  depends_on = [aws_s3_bucket_versioning.example]

  key    = "someobject"
  bucket = aws_s3_bucket.examplebucket.id
  source = "important.txt"

  object_lock_legal_hold_status = "ON"
  object_lock_mode              = "GOVERNANCE"
  object_lock_retain_until_date = "2021-12-31T23:59:60Z"

  force_destroy = true
}
```

### Ignoring Provider `default_tags`

S3 objects support a [maximum of 10 tags](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-tagging.html).
If the resource's own `tags` and the provider-level `default_tags` would together lead to more than 10 tags on an S3 object, use the `override_provider` configuration block to suppress any provider-level `default_tags`.

-> S3 objects stored in Amazon S3 Express directory buckets do not support tags, so any provider-level `default_tags` must be suppressed.

```terraform
resource "aws_s3_bucket" "examplebucket" {
  bucket = "examplebuckettftest"
}

resource "aws_s3_object" "examplebucket_object" {
  key    = "someobject"
  bucket = aws_s3_bucket.examplebucket.id
  source = "important.txt"

  tags = {
    Env = "test"
  }

  override_provider {
    default_tags {
      tags = {}
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `bucket` - (Required) Name of the bucket to put the file in. Alternatively, an [S3 access point](https://docs.aws.amazon.com/AmazonS3/latest/dev/using-access-points.html) ARN can be specified.
* `key` - (Required) Name of the object once it is in the bucket.

The following arguments are optional:

* `acl` - (Optional) [Canned ACL](https://docs.aws.amazon.com/AmazonS3/latest/dev/acl-overview.html#canned-acl) to apply. Valid values are `private`, `public-read`, `public-read-write`, `aws-exec-read`, `authenticated-read`, `bucket-owner-read`, and `bucket-owner-full-control`.
* `bucket_key_enabled` - (Optional) Whether or not to use [Amazon S3 Bucket Keys](https://docs.aws.amazon.com/AmazonS3/latest/dev/bucket-key.html) for SSE-KMS.
* `cache_control` - (Optional) Caching behavior along the request/reply chain Read [w3c cache_control](http://www.w3.org/Protocols/rfc2616/rfc2616-sec14.html#sec14.9) for further details.
* `checksum_algorithm` - (Optional) Algorithm used to create the checksum for the object. If a value is specified and the object is encrypted with KMS, you must have permission to use the `kms:Decrypt` action. Valid values: `CRC32`, `CRC32C`, `CRC64NVME`, `SHA1`, `SHA256`, `SHA512`. Validation also accepts `MD5`, `XXHASH64`, `XXHASH3`, and `XXHASH128`, but the AWS SDK for Go does not currently calculate these checksums for uploads.
* `content` - (Optional, conflicts with `source` and `content_base64`) Literal string value to use as the object content, which will be uploaded as UTF-8-encoded text.
* `content_base64` - (Optional, conflicts with `source` and `content`) Base64-encoded data that will be decoded and uploaded as raw bytes for the object content. This allows safely uploading non-UTF8 binary data, but is recommended only for small content such as the result of the `gzipbase64` function with small text strings. For larger objects, use `source` to stream the content from a disk file.
* `content_disposition` - (Optional) Presentational information for the object. Read [w3c content_disposition](http://www.w3.org/Protocols/rfc2616/rfc2616-sec19.html#sec19.5.1) for further information.
* `content_encoding` - (Optional) Content encodings that have been applied to the object and thus what decoding mechanisms must be applied to obtain the media-type referenced by the Content-Type header field. Read [w3c content encoding](http://www.w3.org/Protocols/rfc2616/rfc2616-sec14.html#sec14.11) for further information.
* `content_language` - (Optional) Language the content is in e.g., en-US or en-GB.
* `content_type` - (Optional) Standard MIME type describing the format of the object data, e.g., application/octet-stream. All Valid MIME Types are valid for this input.
* `etag` - (Optional) Triggers updates when the value changes. The only meaningful value is `filemd5("path/to/file")` (Terraform 0.11.12 or later) or `${md5(file("path/to/file"))}` (Terraform 0.11.11 or earlier). This attribute is not compatible with KMS encryption, `kms_key_id` or `server_side_encryption = "aws:kms"`, also if an object is larger than 16 MB, the AWS Management Console will upload or copy that object as a Multipart Upload, and therefore the ETag will not be an MD5 digest (see `source_hash` instead). The exported value is the ETag generated for the object: an MD5 sum of the object content for plaintext objects or objects encrypted with an AWS-managed key; for objects encrypted with a KMS key or created by the Multipart Upload or Part Copy operations, it is not an MD5 digest. See [Common Response Headers](https://docs.aws.amazon.com/AmazonS3/latest/API/RESTCommonResponseHeaders.html) for possible values.
* `force_destroy` - (Optional) Whether to allow the object to be deleted by removing any legal hold on any object version. Default is `false`. This value should be set to `true` only if the bucket has S3 object lock enabled.
* `kms_key_id` - (Optional) ARN of the KMS Key to use for object encryption. If the S3 Bucket has server-side encryption enabled, that value will automatically be used. If referencing the `aws_kms_key` resource, use the `arn` attribute. If referencing the `aws_kms_alias` data source or resource, use the `target_key_arn` attribute. Terraform will only perform drift detection if a configuration value is provided.
* `metadata` - (Optional) Map of keys/values to provision metadata (will be automatically prefixed by `x-amz-meta-`, note that only lowercase label are currently supported by the AWS Go API).
* `object_lock_event_hold` - (Optional) Event hold status to apply to this object. Valid values are `ON` and `OFF`. Requires `object_lock_mode`.
* `object_lock_event_hold_duration_days` - (Optional) Number of days the object remains protected after its event hold is released. Valid values are between `1` and `36500`. Conflicts with `object_lock_event_hold_duration_years`.
* `object_lock_event_hold_duration_years` - (Optional) Number of years the object remains protected after its event hold is released. Valid values are between `1` and `100`. Conflicts with `object_lock_event_hold_duration_days`.
* `object_lock_legal_hold_status` - (Optional) [Legal hold](https://docs.aws.amazon.com/AmazonS3/latest/dev/object-lock-overview.html#object-lock-legal-holds) status that you want to apply to the specified object. Valid values are `ON` and `OFF`.
* `object_lock_mode` - (Optional) Object lock [retention mode](https://docs.aws.amazon.com/AmazonS3/latest/dev/object-lock-overview.html#object-lock-retention-modes) that you want to apply to this object. Valid values are `GOVERNANCE` and `COMPLIANCE`.
* `object_lock_retain_until_date` - (Optional) Date and time, in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8), when this object's object lock will [expire](https://docs.aws.amazon.com/AmazonS3/latest/dev/object-lock-overview.html#object-lock-retention-periods).
* `override_provider` - (Optional) Override provider-level configuration options. See [`override_provider` Block](#override_provider-block) below for more details.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `server_side_encryption` - (Optional) Server-side encryption of the object in S3. Valid values are `"AES256"`, `"aws:kms"`, `"aws:kms:dsse"`, and `"aws:fsx"`.
* `source` - (Optional, conflicts with `content` and `content_base64`) Path to a file that will be read and uploaded as raw bytes for the object content.
* `source_hash` - (Optional) Triggers updates like `etag` but useful to address `etag` encryption limitations. Set using `filemd5("path/to/source")` (Terraform 0.11.12 or later). (The value is only stored in state and not saved by AWS.)
* `storage_class` - (Optional) [Storage Class](https://docs.aws.amazon.com/AmazonS3/latest/API/API_PutObject.html#AmazonS3-PutObject-request-header-StorageClass) for the object. Defaults to "`STANDARD`".
* `tags` - (Optional) Map of tags to assign to the object. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `website_redirect` - (Optional) Target URL for [website redirect](http://docs.aws.amazon.com/AmazonS3/latest/dev/how-to-page-redirect.html).

~> **NOTE:** While an event hold is active, S3 reports `object_lock_retain_until_date` as the later of the configured date and the current time plus the event hold duration, advancing it as time passes, and freezes it when the hold is released. A configured date is therefore a minimum rather than an exact value, and is optional. Once an event hold is in effect, whether configured or inherited from the bucket's `default_event_hold`, a configured date that the reported date has already passed is ignored — including after release — so the date can be raised but not lowered through this resource. Omit the duration arguments when setting `object_lock_event_hold` to `OFF`. Objects created in a bucket with a [`default_event_hold`](s3_bucket_object_lock_configuration.html.markdown) inherit an active event hold even when these arguments are not configured.

-> **Note:** If no content is provided through `source`, `content` or `content_base64`, then the object will be empty.

-> **Note:** If you specify `content_encoding` you are responsible for encoding the body appropriately. `source`, `content`, and `content_base64` all expect already encoded/compressed bytes.

-> **Note:** Terraform ignores all leading `/`s in the object's `key` and treats multiple `/`s in the rest of the object's `key` as a single `/`, so values of `/index.html` and `index.html` correspond to the same S3 object as do `first//second///third//` and `first/second/third/`.

### `override_provider` Block

The `override_provider` block supports the following:

* `default_tags` - (Optional) Override the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block). See [`default_tags` Block](#default_tags-block) below for more details.

### `default_tags` Block

The `default_tags` block supports the following:

* `tags` - (Optional) Map of tags to override the provider-level `default_tags`. Must be an empty map to suppress all provider-level `default_tags`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the object.
* `checksum_crc32` - Base64-encoded, 32-bit CRC32 checksum of the object.
* `checksum_crc32c` - Base64-encoded, 32-bit CRC32C checksum of the object.
* `checksum_crc64nvme` - Base64-encoded, 64-bit CRC64NVME checksum of the object.
* `checksum_sha1` - Base64-encoded, 160-bit SHA-1 digest of the object.
* `checksum_sha256` - Base64-encoded, 256-bit SHA-256 digest of the object.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `version_id` - Unique version ID value for the object, if bucket versioning is enabled.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_s3_object.example
  identity = {
    bucket = "some-bucket-name"
    key    = "some/key.txt"
  }
}

resource "aws_s3_object" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `bucket` (String) S3 bucket name.
* `key` (String) Object key.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import objects using the `id` or S3 URL. For example:

Import using the `id`, which is the bucket name and the key together:

```terraform
import {
  to = aws_s3_object.example
  id = "some-bucket-name/some/key.txt"
}
```

Import using S3 URL syntax:

```terraform
import {
  to = aws_s3_object.example
  id = "s3://some-bucket-name/some/key.txt"
}
```

**Using `terraform import` to import** objects using the `id` or S3 URL. For example:

Import using the `id`, which is the bucket name and the key together:

```console
% terraform import aws_s3_object.example some-bucket-name/some/key.txt
```

Import using S3 URL syntax:

```console
% terraform import aws_s3_object.example s3://some-bucket-name/some/key.txt
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `s3-object-lambda:GetObject`
- `s3-object-lambda:GetObjectTagging`
- `s3:GetObject`
- `s3:GetObjectLegalHold`
- `s3:GetObjectRetention`
- `s3:GetObjectTagging`
- `s3:GetObjectVersionTagging`

### Write (`apply`)

- `s3-object-lambda:DeleteObject`
- `s3-object-lambda:DeleteObjectTagging`
- `s3-object-lambda:GetObject`
- `s3-object-lambda:GetObjectTagging`
- `s3-object-lambda:PutObjectAcl`
- `s3-object-lambda:PutObjectLegalHold`
- `s3-object-lambda:PutObjectRetention`
- `s3-object-lambda:PutObjectTagging`
- `s3:BypassGovernanceRetention`
- `s3:DeleteObject`
- `s3:DeleteObjectTagging`
- `s3:DeleteObjectVersion`
- `s3:DeleteObjectVersionTagging`
- `s3:GetObject`
- `s3:GetObjectLegalHold`
- `s3:GetObjectRetention`
- `s3:GetObjectTagging`
- `s3:GetObjectVersionTagging`
- `s3:ListBucketVersions`
- `s3:PutObjectAcl`
- `s3:PutObjectLegalHold`
- `s3:PutObjectRetention`
- `s3:PutObjectTagging`
- `s3:PutObjectVersionAcl`
- `s3:PutObjectVersionTagging`
