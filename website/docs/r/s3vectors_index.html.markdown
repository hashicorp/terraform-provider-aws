---
subcategory: "S3 Vectors"
layout: "aws"
page_title: "AWS: aws_s3vectors_index"
description: |-
  Terraform resource for managing an Amazon S3 Vectors Index.
---

# Resource: aws_s3vectors_index

Terraform resource for managing an Amazon S3 Vectors Index.

## Example Usage

### Basic Usage

```terraform
resource "aws_s3vectors_index" "example" {
  index_name         = "example-index"
  vector_bucket_name = aws_s3vectors_vector_bucket.example.vector_bucket_name

  data_type       = "float32"
  dimension       = 2
  distance_metric = "euclidean"
}
```

### Hybrid Search

```terraform
resource "aws_s3vectors_index" "example" {
  index_name         = "example-index"
  vector_bucket_name = aws_s3vectors_vector_bucket.example.vector_bucket_name

  data_type       = "float32"
  dimension       = 1024
  distance_metric = "cosine"
  index_mode      = "ENHANCED"

  metadata_configuration {
    text_search_configuration {
      metadata_key = "title"
      language     = "en"
    }

    text_search_configuration {
      metadata_key = "body"
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `data_type` - (Required, Forces new resource) Data type of the vectors to be inserted into the vector index. Valid values: `float32`.
* `dimension` - (Required, Forces new resource) Dimensions of the vectors to be inserted into the vector index.
* `distance_metric` - (Required, Forces new resource) Distance metric to be used for similarity search. Valid values: `cosine`, `euclidean`.
* `index_name` - (Required, Forces new resource) Name of the vector index.
* `vector_bucket_name` - (Required, Forces new resource) Name of the vector bucket for the vector index.

The following arguments are optional:

* `encryption_configuration` - (Optional, Forces new resource) Block for encryption configuration for the vector index. See [`encryption_configuration` Block](#encryption_configuration-block) below.
* `index_mode` - (Optional) Mode that determines how the vector index processes queries. Valid values: `CLASSIC` (applies metadata filters during the vector search), `ENHANCED` (applies metadata filters before the vector search). `CLASSIC` can only be set for an index in a vector bucket created before September 30, 2026. Defaults to the vector bucket's default index mode.
* `metadata_configuration` - (Optional) Block for metadata configuration for the vector index. See [`metadata_configuration` Block](#metadata_configuration-block) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `encryption_configuration` Block

The `encryption_configuration` block supports the following attributes:

* `kms_key_arn` - (Optional, Forces new resource) KMS customer managed key ID to use for the encryption configuration. This parameter is allowed if and only if `sse_type` is set to `aws:kms`. To specify the KMS key, you must use the format of the KMS key ARN.
* `sse_type` - (Optional, Forces new resource) Type of encryption to use. Valid values: `AES256`, `aws:kms`. Defaults to `AES256`.

### `metadata_configuration` Block

The `metadata_configuration` block supports the following attributes:

* `non_filterable_metadata_keys` - (Optional, Forces new resource) List of non-filterable metadata keys.
* `text_search_configuration` - (Optional) Configuration blocks for full-text searchable metadata keys. Text search requires `index_mode` to be `ENHANCED`. Terraform doesn't wait for new text search configurations to finish building; check `status`. Amazon S3 Vectors allows one metadata configuration update at a time, so a change made while an earlier one is still building waits for it, up to the `update` timeout. See [`text_search_configuration` Block](#text_search_configuration-block) below.

### `text_search_configuration` Block

The `text_search_configuration` block supports the following attributes:

* `language` - (Optional) Language that the text search analyzer uses. Valid values: `de`, `en`, `es`, `fr`, `it`, `ja`, `ko`, `nl`, `pt`, `zh`. If not specified, the default standard analyzer is used.
* `metadata_key` - (Required) Metadata key to make full-text searchable. Must be between 1 and 63 characters.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `creation_time` - Date and time when the vector index was created.
* `index_arn` - ARN of the vector index.
* `metadata_configuration[0].text_search_configuration[*].status` - Backfill status of the text search configuration. Valid values: `ACTIVE`, `BUILDING`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `update` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_s3vectors_index.example
  identity = {
    index_arn = "arn:aws:s3vectors:us-west-2:123456789012:bucket/example-bucket/index/example-index"
  }
}

resource "aws_s3vectors_index" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `index_arn` (String) ARN of the S3 Vectors Index.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import S3 Vectors Index using the `index_arn`. For example:

```terraform
import {
  to = aws_s3vectors_index.example
  id = "arn:aws:s3vectors:us-west-2:123456789012:bucket/example-bucket/index/example-index"
}
```

Using `terraform import`, import S3 Vectors Index using the `index_arn`. For example:

```console
% terraform import aws_s3vectors_index.example arn:aws:s3vectors:us-west-2:123456789012:bucket/example-bucket/index/example-index
```
