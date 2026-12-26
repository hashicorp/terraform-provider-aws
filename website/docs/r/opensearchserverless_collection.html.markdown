---
subcategory: "OpenSearch Serverless"
layout: "aws"
page_title: "AWS: aws_opensearchserverless_collection"
description: |-
  Manages an AWS OpenSearch Serverless Collection.
---

# Resource: aws_opensearchserverless_collection

Manages an AWS OpenSearch Serverless Collection.

~> **NOTE:** An `aws_opensearchserverless_collection` must have encryption configured either by an applicable [encryption security policy](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/opensearchserverless_security_policy) or by setting `encryption_config` directly on the resource.

~> **NOTE:** An `aws_opensearchserverless_collection` is not accessible without configuring an applicable [network security policy](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/opensearchserverless_security_policy). Data cannot be accessed without configuring an applicable [data access policy](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/opensearchserverless_access_policy).

## Example Usage

### Basic Usage

```terraform
resource "aws_opensearchserverless_security_policy" "example" {
  name = "example"
  type = "encryption"
  policy = jsonencode({
    "Rules" = [
      {
        "Resource" = [
          "collection/example"
        ],
        "ResourceType" = "collection"
      }
    ],
    "AWSOwnedKey" = true
  })
}

resource "aws_opensearchserverless_collection" "example" {
  name = "example"

  depends_on = [aws_opensearchserverless_security_policy.example]
}
```

### With a Collection Group and Direct Encryption Configuration

```terraform
resource "aws_kms_key" "example" {
  description             = "example"
  deletion_window_in_days = 7
}

resource "aws_opensearchserverless_collection_group" "example" {
  name             = "example-group"
  standby_replicas = "ENABLED"
}

resource "aws_opensearchserverless_collection" "example" {
  name                  = "example"
  type                  = "SEARCH"
  collection_group_name = aws_opensearchserverless_collection_group.example.name

  encryption_config {
    kms_key_arn = aws_kms_key.example.arn
  }
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the collection.

The following arguments are optional:

* `collection_group_name` - (Optional, Forces new resource) Name of the collection group to associate with this collection.
* `description` - (Optional) Description of the collection.
* `encryption_config` - (Optional, Forces new resource) Configuration block for direct collection encryption settings. See [`encryption_config`](#encryption_config-block) below for details.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `standby_replicas` - (Optional) Whether standby replicas should be used for a collection. One of `ENABLED` or `DISABLED`. Defaults to `ENABLED`.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `type` - (Optional) Type of collection. One of `SEARCH`, `TIMESERIES`, or `VECTORSEARCH`. Defaults to `TIMESERIES`.
* `vector_options` - (Optional) Configuration block for vector search options. Only valid when `type` is `VECTORSEARCH`. See [`vector_options`](#vector_options-block) below for details.

### `encryption_config` Block

Specify one of the following:

* `aws_owned_key` - (Optional) Whether to use an AWS owned key for collection encryption.
* `kms_key_arn` - (Optional) ARN of the AWS KMS key to use for collection encryption.

### `vector_options` Block

* `serverless_vector_acceleration` - (Required) Status of serverless vector acceleration for the collection. One of `ENABLED`, `DISABLED`, or `ALLOWED`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the collection.
* `collection_endpoint` - Collection-specific endpoint used to submit index, search, and data upload requests to an OpenSearch Serverless collection.
* `dashboard_endpoint` - Collection-specific endpoint used to access OpenSearch Dashboards.
* `id` - Unique identifier for the collection.
* `kms_key_arn` - ARN of the Amazon Web Services KMS key used to encrypt the collection.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `20m`)
- `delete` - (Default `20m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_opensearchserverless_collection.example
  identity = {
    id = "example"
  }
}

resource "aws_opensearchserverless_collection" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Unique identifier for the collection.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import OpenSearchServerless Collection using the `id`. For example:

```terraform
import {
  to = aws_opensearchserverless_collection.example
  id = "example"
}
```

Using `terraform import`, import OpenSearchServerless Collection using the `id`. For example:

```console
% terraform import aws_opensearchserverless_collection.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `aoss:BatchGetCollection`
- `aoss:ListTagsForResource`
- `osm:ListTagsForResource`

### Write (`apply`)

- `aoss:AddCollectionToCollectionGroup`
- `aoss:BatchGetCollection`
- `aoss:CreateCollection`
- `aoss:DeleteCollection`
- `aoss:ListTagsForResource`
- `aoss:TagResource`
- `aoss:UntagResource`
- `aoss:UpdateCollection`
- `osm:ListTagsForResource`
- `osm:TagResource`
- `osm:UntagResource`
