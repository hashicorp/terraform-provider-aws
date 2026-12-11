---
subcategory: "Rekognition"
layout: "aws"
page_title: "AWS: aws_rekognition_collection"
description: |-
  Terraform resource for managing an AWS Rekognition Collection.
---

# Resource: aws_rekognition_collection

Terraform resource for managing an AWS Rekognition Collection.

## Example Usage

```terraform
resource "aws_rekognition_collection" "example" {
  collection_id = "my-collection"

  tags = {
    example = 1
  }
}
```

## Argument Reference

The following arguments are required:

* `collection_id` - (Required) Name of the collection

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Collection.
* `face_model_version` - Face Model Version that the collection was initialized with
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `2m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_rekognition_collection.example
  identity = {
    collection_id = "collection-id-12345678"
  }
}

resource "aws_rekognition_collection" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `collection_id` - (String) The name of the collection.

#### Optional

* `account_id` - (String) AWS Account where this resource is managed.
* `region` - (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Rekognition Collection using the `collection_id`. For example:

```terraform
import {
  to = aws_rekognition_collection.example
  id = "collection-id-12345678"
}
```

Using `terraform import`, import Rekognition Collection using the `collection_id`. For example:

```console
% terraform import aws_rekognition_collection.example collection-id-12345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rekognition:DescribeCollection`
- `rekognition:ListTagsForResource`

### Write (`apply`)

- `rekognition:CreateCollection`
- `rekognition:DeleteCollection`
- `rekognition:DescribeCollection`
- `rekognition:ListTagsForResource`
- `rekognition:TagResource`
- `rekognition:UntagResource`
