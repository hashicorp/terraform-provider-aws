---
subcategory: "Audit Manager"
layout: "aws"
page_title: "AWS: aws_auditmanager_organization_admin_account_registration"
description: |-
  Terraform resource for managing AWS Audit Manager Organization Admin Account Registration.
---

# Resource: aws_auditmanager_organization_admin_account_registration

Terraform resource for managing AWS Audit Manager Organization Admin Account Registration.

## Example Usage

### Basic Usage

```terraform
resource "aws_auditmanager_organization_admin_account_registration" "example" {
  admin_account_id = "123456789012"
}
```

## Argument Reference

This resource supports the following arguments:

* `admin_account_id` - (Required) Identifier for the organization administrator account.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Identifier for the organization administrator account.
* `organization_id` - Identifier for the organization.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Audit Manager Organization Admin Account Registration using the `id`. For example:

```terraform
import {
  to = aws_auditmanager_organization_admin_account_registration.example
  id = "123456789012 "
}
```

Using `terraform import`, import Audit Manager Organization Admin Account Registration using the `id`. For example:

```console
% terraform import aws_auditmanager_organization_admin_account_registration.example 123456789012 
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `auditmanager:GetOrganizationAdminAccount`

### Write (`apply`)

- `auditmanager:DeregisterOrganizationAdminAccount`
- `auditmanager:GetOrganizationAdminAccount`
- `auditmanager:RegisterOrganizationAdminAccount`
