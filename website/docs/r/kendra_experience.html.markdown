---
subcategory: "Kendra"
layout: "aws"
page_title: "AWS: aws_kendra_experience"
description: |-
  Terraform resource for managing an AWS Kendra Experience.
---

# Resource: aws_kendra_experience

Terraform resource for managing an AWS Kendra Experience.

## Example Usage

### Basic Usage

```terraform
resource "aws_kendra_experience" "example" {
  index_id    = aws_kendra_index.example.id
  description = "My Kendra Experience"
  name        = "example"
  role_arn    = aws_iam_role.example.arn

  configuration {
    content_source_configuration {
      direct_put_content = true
      faq_ids            = [aws_kendra_faq.example.faq_id]
    }
    user_identity_configuration {
      identity_attribute_name = "12345ec453-1546651e-79c4-4554-91fa-00b43ccfa245"
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `index_id` - (Required, Forces new resource) Identifier of the index for your Amazon Kendra experience.
* `name` - (Required) Name for your Amazon Kendra experience.
* `role_arn` - (Required) ARN of a role with permission to access `Query API`, `QuerySuggestions API`, `SubmitFeedback API`, and `AWS SSO` that stores your user and group information. For more information, see [IAM roles for Amazon Kendra](https://docs.aws.amazon.com/kendra/latest/dg/iam-roles.html).

The following arguments are optional:

* `configuration` - (Optional) Configuration information for your Amazon Kendra experience. Terraform will only perform drift detection of its value when present in a configuration. [Detailed below](#configuration-block).
* `description` - (Optional, Forces new resource if removed) Description for your Amazon Kendra experience.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

~> **NOTE:** By default of the AWS Kendra API, updates to an existing `aws_kendra_experience` resource (e.g. updating the `name`) will also update the `configuration.content_source_configuration.direct_put_content` parameter to `false` if not already provided.

### `configuration` Block

~> **NOTE:** By default of the AWS Kendra API, the `content_source_configuration.direct_put_content` parameter will be set to `false` if not provided.  

The `configuration` configuration block supports the following arguments:

* `content_source_configuration` - (Optional, Required if `user_identity_configuration` not provided) Identifiers of your data sources and FAQs. Or, you can specify that you want to use documents indexed via the `BatchPutDocument API`. Terraform will only perform drift detection of its value when present in a configuration. [Detailed below](#content_source_configuration-block).
* `user_identity_configuration` - (Optional, Required if `content_source_configuration` not provided) AWS SSO field name that contains the identifiers of your users, such as their emails. [Detailed below](#user_identity_configuration-block).

### `content_source_configuration` Block

The `content_source_configuration` configuration block supports the following arguments:

* `data_source_ids` - (Optional) Identifiers of the data sources you want to use for your Amazon Kendra experience. Maximum number of 100 items.
* `direct_put_content` - (Optional) Whether to use documents you indexed directly using the `BatchPutDocument API`. Defaults to `false`.
* `faq_ids` - (Optional) Identifier of the FAQs that you want to use for your Amazon Kendra experience. Maximum number of 100 items.

### `user_identity_configuration` Block

The `user_identity_configuration` configuration block supports the following argument:

* `identity_attribute_name` - (Required) AWS SSO field name that contains the identifiers of your users, such as their emails.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Experience.
* `endpoints` - Shows the endpoint URLs for your Amazon Kendra experiences. The URLs are unique and fully hosted by AWS.
    * `endpoint` - Endpoint of your Amazon Kendra experience.
    * `endpoint_type` - Type of endpoint for your Amazon Kendra experience.
* `experience_id` - Unique identifier of the experience.
* `id` - Unique identifiers of the experience and index separated by a slash (`/`).
* `status` - Current processing status of your Amazon Kendra experience.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Kendra Experience using the unique identifiers of the experience and index separated by a slash (`/`). For example:

```terraform
import {
  to = aws_kendra_experience.example
  id = "1045d08d-66ef-4882-b3ed-dfb7df183e90/b34dfdf7-1f2b-4704-9581-79e00296845f"
}
```

Using `terraform import`, import Kendra Experience using the unique identifiers of the experience and index separated by a slash (`/`). For example:

```console
% terraform import aws_kendra_experience.example 1045d08d-66ef-4882-b3ed-dfb7df183e90/b34dfdf7-1f2b-4704-9581-79e00296845f
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `kendra:DescribeExperience`

### Write (`apply`)

- `iam:PassRole`
- `kendra:CreateExperience`
- `kendra:DeleteExperience`
- `kendra:DescribeExperience`
- `kendra:UpdateExperience`
