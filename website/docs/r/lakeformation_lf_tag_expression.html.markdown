---
subcategory: "Lake Formation"
layout: "aws"
page_title: "AWS: aws_lakeformation_lf_tag_expression"
description: |-
  Terraform resource for managing an AWS Lake Formation LF Tag Expression.
---
# Resource: aws_lakeformation_lf_tag_expression

Terraform resource for managing an AWS Lake Formation LF Tag Expression.

## Example Usage

### Basic Usage

```terraform
resource "aws_lakeformation_lf_tag" "example" {
  key    = "example"
  values = ["value"]
}

resource "aws_lakeformation_lf_tag_expression" "example" {
  name = "example"

  expression {
    tag_key    = aws_lakeformation_lf_tag.example.key
    tag_values = aws_lakeformation_lf_tag.example.values
  }
}

```

## Argument Reference

The following arguments are required:

* `expression` - (Required) List of LF-Tag conditions (key-value pairs). See [`expression`](#expression-block) for more details.
* `name` - (Required) Name of the LF-Tag Expression.

The following arguments are optional:

* `catalog_id` - (Optional) ID of the Data Catalog. Defaults to the account ID if not specified.
* `description` - (Optional) Description of the LF-Tag Expression.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

### `expression` Block

* `tag_key` - (Required) Key-name for the LF-Tag.
* `tag_values` - (Required) List of possible values for the LF-Tag.

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Lake Formation LF Tag Expression using the `name,catalog_id`. For example:

```terraform
import {
  to = aws_lakeformation_lf_tag_expression.example
  id = "example-tag-expression,123456789012"
}
```

Using `terraform import`, import Lake Formation LF Tag Expression using the `name,catalog_id`. For example:

```console
% terraform import aws_lakeformation_lf_tag_expression.example example-tag-expression,123456789012
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `lakeformation:GetLFTagExpression`

### Write (`apply`)

- `lakeformation:CreateLFTagExpression`
- `lakeformation:DeleteLFTagExpression`
- `lakeformation:GetLFTagExpression`
- `lakeformation:UpdateLFTagExpression`
