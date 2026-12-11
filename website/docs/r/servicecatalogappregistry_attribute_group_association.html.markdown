---
subcategory: "Service Catalog AppRegistry"
layout: "aws"
page_title: "AWS: aws_servicecatalogappregistry_attribute_group_association"
description: |-
  Terraform resource for managing an AWS Service Catalog AppRegistry Attribute Group Association.
---
# Resource: aws_servicecatalogappregistry_attribute_group_association

Terraform resource for managing an AWS Service Catalog AppRegistry Attribute Group Association.

## Example Usage

### Basic Usage

```terraform
resource "aws_servicecatalogappregistry_application" "example" {
  name = "example-app"
}

resource "aws_servicecatalogappregistry_attribute_group" "example" {
  name        = "example"
  description = "example description"

  attributes = jsonencode({
    app   = "exampleapp"
    group = "examplegroup"
  })
}

resource "aws_servicecatalogappregistry_attribute_group_association" "example" {
  application_id     = aws_servicecatalogappregistry_application.example.id
  attribute_group_id = aws_servicecatalogappregistry_attribute_group.example.id
}
```

## Argument Reference

This resource supports the following arguments:

* `application_id` - (Required) ID of the application.
* `attribute_group_id` - (Required) ID of the attribute group to associate with the application.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Service Catalog AppRegistry Attribute Group Association using the `application_id` and `attribute_group_id` arguments separated by a comma (`,`). For example:

```terraform
import {
  to = aws_servicecatalogappregistry_attribute_group_association.example
  id = "12456778723424sdffsdfsdq34,12234t3564dsfsdf34asff4ww3"
}
```

Using `terraform import`, import Service Catalog AppRegistry Attribute Group Association using `application_id` and `attribute_group_id` arguments separated by a comma (`,`). For example:

```console
% terraform import aws_servicecatalogappregistry_attribute_group_association.example 12456778723424sdffsdfsdq34,12234t3564dsfsdf34asff4ww3
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `servicecatalog:ListAssociatedAttributeGroups`

### Write (`apply`)

- `servicecatalog:AssociateAttributeGroup`
- `servicecatalog:DisassociateAttributeGroup`
- `servicecatalog:ListAssociatedAttributeGroups`
