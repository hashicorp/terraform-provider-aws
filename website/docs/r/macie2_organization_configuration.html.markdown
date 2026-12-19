---
subcategory: "Macie"
layout: "aws"
page_title: "AWS: aws_macie2_organization_configuration"
description: |-
  Provides a resource to manage Amazon Macie configuration settings for an organization in AWS Organizations.
---

# Resource: aws_macie2_organization_configuration

Provides a resource to manage Amazon Macie configuration settings for an organization in AWS Organizations.

## Example Usage

```terraform
resource "aws_macie2_organization_configuration" "example" {
  auto_enable = true
}
```

## Argument Reference

This resource supports the following arguments:

* `auto_enable` - (Required) Whether to enable Amazon Macie automatically for accounts that are added to the organization in AWS Organizations.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports no additional attributes.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `macie2:DescribeOrganizationConfiguration`

### Write (`apply`)

- `macie2:DescribeOrganizationConfiguration`
- `macie2:UpdateOrganizationConfiguration`
