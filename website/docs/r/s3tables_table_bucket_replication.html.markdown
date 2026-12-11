---
subcategory: "S3 Tables"
layout: "aws"
page_title: "AWS: aws_s3tables_table_bucket_replication"
description: |-
  Manages Amazon S3 Tables Table Bucket Replication configuration.
---

# Resource: aws_s3tables_table_bucket_replication

Manages Amazon S3 Tables Table Bucket Replication configuration.

## Example Usage

### Basic Usage

```terraform
resource "aws_s3tables_table_bucket_replication" "example" {
  table_bucket_arn = aws_s3tables_table_bucket.source.arn
  role             = aws_iam_role.example.arn

  rule {
    destination {
      destination_table_bucket_arn = aws_s3tables_table_bucket.target.arn
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `role` - (Required) ARN referencing the IAM role assumed by S3 when replicating tables in this bucket.
* `rule` - (Optional) Replication rules. See [Rule](#rule-block) below for more details.
* `table_bucket_arn` - (Required, Forces new resource) ARN referencing the Table Bucket that owns this replication configuration.

### `rule` Block

The `rule` block supports the following:

* `destination` - (Required) Replication destination. See [Destination](#destination-block) below for more details.

### `destination` Block

The `destination` block supports the following:

* `destination_table_bucket_arn` - (Required) ARN of destination table bucket to replicate source tables to.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `version_token` - Version token of the replication configuration.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_s3tables_table_bucket_replication.example
  identity = {
    table_bucket_arn = "arn:aws:s3tables:us-west-2:123456789012:bucket/example-bucket"
  }
}

resource "aws_s3tables_table_bucket_replication" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `table_bucket_arn` (String) ARN of the S3 Tables Table Bucket.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import S3 Tables Table Bucket Replication using the `table_bucket_arn`. For example:

```terraform
import {
  to = aws_s3tables_table_bucket_replication.example
  id = "arn:aws:s3tables:us-west-2:123456789012:bucket/example-bucket"
}
```

Using `terraform import`, import S3 Tables Table Bucket Replication using the `table_bucket_arn`. For example:

```console
% terraform import aws_s3tables_table_bucket_replication.example 'arn:aws:s3tables:us-west-2:123456789012:bucket/example-bucket'
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `s3tables:GetTableBucketReplication`

### Write (`apply`)

- `iam:PassRole`
- `s3tables:DeleteTableBucketReplication`
- `s3tables:GetTableBucketReplication`
- `s3tables:PutTableBucketReplication`
