---
subcategory: "Security Hub"
layout: "aws"
page_title: "AWS: aws_securityhub_organization_admin_account"
description: |-
  Manages a Security Hub administrator account for an organization.
---

# Resource: aws_securityhub_organization_admin_account

Manages a Security Hub administrator account for an organization. The AWS account utilizing this resource must be an Organizations primary account. More information about Organizations support in Security Hub can be found in the [Security Hub User Guide](https://docs.aws.amazon.com/securityhub/latest/userguide/designate-orgs-admin-account.html).

## Example Usage

```terraform
resource "aws_organizations_organization" "example" {
  aws_service_access_principals = ["securityhub.amazonaws.com"]
  feature_set                   = "ALL"
}

resource "aws_securityhub_account" "example" {}

resource "aws_securityhub_organization_admin_account" "example" {
  depends_on = [aws_organizations_organization.example]

  admin_account_id = "123456789012"
}

# Auto enable security hub in organization member accounts
resource "aws_securityhub_organization_configuration" "example" {
  auto_enable = true
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `admin_account_id` - (Required) The AWS account identifier of the account to designate as the Security Hub administrator account.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - AWS account identifier.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_securityhub_organization_admin_account.example
  identity = {
    admin_account_id = "123456789012"
  }
}

resource "aws_securityhub_organization_admin_account" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `admin_account_id` (String) ID of the administrator AWS account.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Security Hub administrator accounts using `admin_account_id`. For example:

```terraform
import {
  to = aws_securityhub_organization_admin_account.example
  id = "123456789012"
}
```

Using `terraform import`, import Security Hub administrator accounts using `admin_account_id`. For example:

```console
% terraform import aws_securityhub_organization_admin_account.example 123456789012
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `securityhub:ListOrganizationAdminAccounts`

### Write (`apply`)

- `securityhub:DisableOrganizationAdminAccount`
- `securityhub:EnableOrganizationAdminAccount`
- `securityhub:ListOrganizationAdminAccounts`
