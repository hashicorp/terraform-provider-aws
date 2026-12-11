---
subcategory: "S3 (Simple Storage)"
layout: "aws"
page_title: "AWS: aws_s3_object"
description: |-
    Provides metadata and optionally content of an S3 object
---

# Data Source: aws_s3_object

The S3 object data source allows access to the metadata and
_optionally_ (see below) content of an object stored inside S3 bucket.

~> **Note:** The content of an object (`body` field) is available only for objects which have a human-readable `Content-Type`:

* `text/*`
* `application/json`
* `application/ld+json`
* `application/x-httpd-php`
* `application/xhtml+xml`
* `application/x-csh`
* `application/x-sh`
* `application/xml`
* `application/atom+xml`
* `application/x-sql`
* `application/yaml`

This is to prevent printing unsafe characters and potentially downloading large amount of data which would be thrown away in favor of metadata.

## Example Usage

The following example retrieves a text object (which must have a `Content-Type`
value starting with `text/`) and uses it as the `user_data` for an EC2 instance:

```terraform
data "aws_s3_object" "bootstrap_script" {
  bucket = "ourcorp-deploy-config"
  key    = "ec2-bootstrap-script.sh"
}

resource "aws_instance" "example" {
  instance_type = "t2.micro"
  ami           = "ami-2757f631"
  user_data     = data.aws_s3_object.bootstrap_script.body
}
```

The following, more-complex example retrieves only the metadata for a zip
file stored in S3, which is then used to pass the most recent `version_id`
to AWS Lambda for use as a function implementation. More information about
Lambda functions is available in the documentation for
[`aws_lambda_function`](/docs/providers/aws/r/lambda_function.html).

```terraform
data "aws_s3_object" "lambda" {
  bucket = "ourcorp-lambda-functions"
  key    = "hello-world.zip"
}

resource "aws_lambda_function" "test_lambda" {
  s3_bucket         = data.aws_s3_object.lambda.bucket
  s3_key            = data.aws_s3_object.lambda.key
  s3_object_version = data.aws_s3_object.lambda.version_id
  function_name     = "lambda_function_name"
  role              = aws_iam_role.iam_for_lambda.arn # (not shown)
  handler           = "exports.test"
}
```

## Argument Reference

This data source supports the following arguments:

* `bucket` - (Required) Name of the bucket to read the object from. Alternatively, an [S3 access point](https://docs.aws.amazon.com/AmazonS3/latest/dev/using-access-points.html) ARN can be specified
* `checksum_mode` - (Optional) To retrieve the object's checksum, this argument must be `ENABLED`. If you enable `checksum_mode` and the object is encrypted with KMS, you must have permission to use the `kms:Decrypt` action. Valid values: `ENABLED`
* `download_body` - (Optional) Set to `true` to always download object data to `body_base64` attribute. If unset and [conditions described above](#data-source-aws_s3_object) are met, `body` will be available but `body_base64` will not be. If set to `false`, the body is not downloaded and neither `body` nor `body_base64` is available, which may improve performance.
* `key` - (Required) Full path to the object inside the bucket
* `range` - (Optional) Byte range of the object to retrieve, in the format expected by the [HTTP `Range` header](https://www.rfc-editor.org/rfc/rfc9110.html#name-range).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `version_id` - (Optional) Specific version ID of the object returned (defaults to latest version)

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the object.
* `body` - Object data (see [**limitations above**](#data-source-aws_s3_object) to understand cases in which this field is actually available). If `download_body` is set to `false`, `body` is not available.
* `body_base64` - Object data as base64 encoded string. **This is only available if `download_body` is set to `true`.**
* `bucket_key_enabled` - Whether or not to use [Amazon S3 Bucket Keys](https://docs.aws.amazon.com/AmazonS3/latest/dev/bucket-key.html) for SSE-KMS.
* `cache_control` - Caching behavior along the request/reply chain.
* `checksum_crc32` - Base64-encoded, 32-bit CRC32 checksum of the object.
* `checksum_crc32c` - Base64-encoded, 32-bit CRC32C checksum of the object.
* `checksum_crc64nvme` - Base64-encoded, 64-bit CRC64NVME checksum of the object.
* `checksum_sha1` - Base64-encoded, 160-bit SHA-1 digest of the object.
* `checksum_sha256` - Base64-encoded, 256-bit SHA-256 digest of the object.
* `content_disposition` - Presentational information for the object.
* `content_encoding` - What content encodings have been applied to the object and thus what decoding mechanisms must be applied to obtain the media-type referenced by the Content-Type header field.
* `content_language` - Language the content is in.
* `content_length` - Size of the body in bytes.
* `content_type` - Standard MIME type describing the format of the object data.
* `etag` - [ETag](https://en.wikipedia.org/wiki/HTTP_ETag) generated for the object (an MD5 sum of the object content in case it's not encrypted)
* `expiration` - If the object expiration is configured (see [object lifecycle management](http://docs.aws.amazon.com/AmazonS3/latest/dev/object-lifecycle-mgmt.html)), the field includes this header. It includes the expiry-date and rule-id key value pairs providing object expiration information. The value of the rule-id is URL encoded.
* `expires` - Date and time at which the object is no longer cacheable.
* `last_modified` - Last modified date of the object in RFC1123 format (e.g., `Mon, 02 Jan 2006 15:04:05 MST`)
* `metadata` - Map of metadata stored with the object in S3. [Keys](https://developer.hashicorp.com/terraform/language/expressions/types#maps-objects) are always returned in lowercase.
* `object_lock_event_hold` - Whether this object has an active event hold. Valid values are `ON` and `OFF`.
* `object_lock_event_hold_duration_days` - Number of days the object remains protected after its event hold is released.
* `object_lock_event_hold_duration_years` - Number of years the object remains protected after its event hold is released.
* `object_lock_legal_hold_status` - Whether this object has an active [legal hold](https://docs.aws.amazon.com/AmazonS3/latest/dev/object-lock-overview.html#object-lock-legal-holds). This field is only returned if you have permission to view an object's legal hold status.
* `object_lock_mode` - Object lock [retention mode](https://docs.aws.amazon.com/AmazonS3/latest/dev/object-lock-overview.html#object-lock-retention-modes) currently in place for this object.
* `object_lock_retain_until_date` - Date and time when this object's object lock will expire.
* `server_side_encryption` - If the object is stored using server-side encryption (KMS or Amazon S3-managed encryption key), this field includes the chosen encryption and algorithm used.
* `sse_kms_key_id` - If present, specifies the ID of the KMS master encryption key that was used for the object.
* `storage_class` - [Storage class](http://docs.aws.amazon.com/AmazonS3/latest/dev/storage-class-intro.html) information of the object. Available for all objects except for `Standard` storage class objects.
* `tags`  - Map of tags assigned to the object.
* `website_redirect_location` - If the bucket is configured as a website, redirects requests for this object to another object in the same bucket or to an external URL. Amazon S3 stores the value of this header in the object metadata.

-> **Note:** Terraform ignores all leading `/`s in the object's `key` and treats multiple `/`s in the rest of the object's `key` as a single `/`, so values of `/index.html` and `index.html` correspond to the same S3 object as do `first//second///third//` and `first/second/third/`.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `s3-object-lambda:GetObject`
- `s3-object-lambda:GetObjectTagging`
- `s3:GetObject`
- `s3:GetObjectLegalHold`
- `s3:GetObjectRetention`
- `s3:GetObjectTagging`
- `s3:GetObjectVersionTagging`
