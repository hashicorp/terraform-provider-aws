---
subcategory: "RAM (Resource Access Manager)"
layout: "aws"
page_title: "AWS: aws_ram_resource_association"
description: |-
  Manages a Resource Access Manager (RAM) Resource Association.
---

# Resource: aws_ram_resource_association

Manages a Resource Access Manager (RAM) Resource Association.

~> *NOTE:* Certain AWS resources (e.g., EC2 Subnets) can only be shared in an AWS account that is a member of an AWS Organizations organization with organization-wide Resource Access Manager functionality enabled. See the [Resource Access Manager User Guide](https://docs.aws.amazon.com/ram/latest/userguide/what-is.html) and AWS service specific documentation for additional information.

## Example Usage

```terraform
resource "aws_ram_resource_association" "example" {
  resource_arn       = aws_subnet.example.arn
  resource_share_arn = aws_ram_resource_share.example.arn
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `resource_arn` - (Required) ARN of the resource to associate with the RAM Resource Share.
* `resource_share_arn` - (Required) ARN of the RAM Resource Share.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Composite identifier containing the Resource Share ARN and resource ARN, separated by a comma.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ram_resource_association.example
  identity = {
    "resource_share_arn" = "arn:aws:ram:eu-west-1:123456789012:resource-share/73da1ab9-b94a-4ba3-8eb4-45917f7f4b12"
    "resource_arn"       = "arn:aws:ec2:eu-west-1:123456789012:subnet/subnet-12345678"
  }
}
```

### Identity Schema

#### Required

* `resource_share_arn` (String) ARN of the RAM Resource Share.
* `resource_arn` (String) ARN of the resource associated with the RAM Resource Share.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import RAM Resource Associations using their Resource Share ARN and Resource ARN separated by a comma. For example:

```terraform
import {
  to = aws_ram_resource_association.example
  id = "arn:aws:ram:eu-west-1:123456789012:resource-share/73da1ab9-b94a-4ba3-8eb4-45917f7f4b12,arn:aws:ec2:eu-west-1:123456789012:subnet/subnet-12345678"
}
```

Using `terraform import`, import RAM Resource Associations using their Resource Share ARN and Resource ARN separated by a comma. For example:

```console
% terraform import aws_ram_resource_association.example arn:aws:ram:eu-west-1:123456789012:resource-share/73da1ab9-b94a-4ba3-8eb4-45917f7f4b12,arn:aws:ec2:eu-west-1:123456789012:subnet/subnet-12345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ram:GetResourceShareAssociations`

### Write (`apply`)

- `ram:AssociateResourceShare`
- `ram:DisassociateResourceShare`
- `ram:GetResourceShareAssociations`
