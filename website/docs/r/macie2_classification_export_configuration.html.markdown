---
subcategory: "Macie"
layout: "aws"
page_title: "AWS: aws_macie2_classification_export_configuration"
description: |-
  Provides a resource to manage Classification Results - Export Configuration
---

# Resource: aws_macie2_classification_export_configuration

Provides a resource to manage an [Amazon Macie Classification Export Configuration](https://docs.aws.amazon.com/macie/latest/APIReference/classification-export-configuration.html).

## Example Usage

```terraform
resource "aws_macie2_account" "example" {}

resource "aws_macie2_classification_export_configuration" "example" {
  depends_on = [
    aws_macie2_account.example,
  ]
  s3_destination {
    bucket_name = aws_s3_bucket.example.bucket
    key_prefix  = "exampleprefix/"
    kms_key_arn = aws_kms_key.example.arn
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `s3_destination` - (Required) Configuration block for a S3 Destination. Defined below

### `s3_destination` Block

The `s3_destination` configuration block supports the following arguments. Additional information can be found in the [Storing and retaining sensitive data discovery results with Amazon Macie for AWS Macie documentation](https://docs.aws.amazon.com/macie/latest/user/discovery-results-repository-s3.html).

* `bucket_name` - (Required) Amazon S3 bucket name in which Amazon Macie exports the data classification results.
* `key_prefix` - (Optional) Object key for the bucket in which Amazon Macie exports the data classification results.
* `kms_key_arn` - (Required) ARN of the KMS key to be used to encrypt the data.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Unique identifier (ID) of the configuration.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_macie2_classification_export_configuration.example
  identity = {
    region = "us-west-2"
  }
}

resource "aws_macie2_classification_export_configuration" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_macie2_classification_export_configuration` using the region. For example:

```terraform
import {
  to = aws_macie2_classification_export_configuration.example
  id = "us-west-2"
}
```

Using `terraform import`, import `aws_macie2_classification_export_configuration` using the region. For example:

```console
% terraform import aws_macie2_classification_export_configuration.example us-west-2
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `macie2:GetClassificationExportConfiguration`

### Write (`apply`)

- `macie2:GetClassificationExportConfiguration`
- `macie2:PutClassificationExportConfiguration`
