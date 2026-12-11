---
subcategory: "Organizations"
layout: "aws"
page_title: "AWS: aws_organizations_organizational_unit_descendant_accounts"
description: |-
  Get all child accounts under a parent organizational unit. This provides all children.
---

# Data Source: aws_organizations_organizational_unit_descendant_accounts

Get all direct child accounts under a parent organizational unit. This provides all children.

## Example Usage

```terraform
data "aws_organizations_organization" "org" {}

data "aws_organizations_organizational_unit_descendant_accounts" "accounts" {
  parent_id = data.aws_organizations_organization.org.roots[0].id
}
```

## Argument Reference

This data source supports the following arguments:

* `parent_id` - (Required) Parent ID of the accounts.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `accounts` - List of child accounts, which have the following attributes:
    * `arn` - ARN of the account.
    * `email` - Email address associated with the AWS account.
    * `id` - Unique identifier (ID) of the account.
    * `joined_method` - Method by which the account joined the organization.
    * `joined_timestamp` - Date the account became a part of the organization.
    * `name` - Friendly name of the account.
    * `state` - State of the account in the organization.
    * `status` - (**Deprecated** use `state` instead) Status of the account in the organization.
* `id` - Parent identifier of the organizational units.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `organizations:ListAccountsForParent`
- `organizations:ListOrganizationalUnitsForParent`
