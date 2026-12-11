---
subcategory: "Organizations"
layout: "aws"
page_title: "AWS: aws_organizations_delegated_administrator"
description: |-
  Provides a resource to manage an AWS Organizations Delegated Administrator.
---

# Resource: aws_organizations_delegated_administrator

Provides a resource to manage an [AWS Organizations Delegated Administrator](https://docs.aws.amazon.com/organizations/latest/APIReference/API_RegisterDelegatedAdministrator.html).

## Example Usage

```terraform
resource "aws_organizations_delegated_administrator" "example" {
  account_id        = "123456789012"
  service_principal = "principal"
}
```

## Argument Reference

This resource supports the following arguments:

* `account_id` - (Required) Account ID number of the member account in the organization to register as a delegated administrator.
* `service_principal` - (Required) Service principal of the AWS service for which you want to make the member account a delegated administrator.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the delegated administrator's account.
* `delegation_enabled_date` - Date when the account was made a delegated administrator.
* `email` - Email address that is associated with the delegated administrator's AWS account.
* `id` - Unique identifier (ID) of the delegated administrator.
* `joined_method` - Method by which the delegated administrator's account joined the organization.
* `joined_timestamp` - Date when the delegated administrator's account became a part of the organization.
* `name` - Friendly name of the delegated administrator's account.
* `status` - Status of the delegated administrator's account in the organization.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_organizations_delegated_administrator.example
  identity = {
    service_principal    = "config.amazonaws.com"
    delegated_account_id = "123456789012"
  }
}

resource "aws_organizations_delegated_administrator" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `service_principal` (String) Service principal for the AWS service.
* `delegated_account_id` (String) Account ID to be designated as a delegated administrator.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_organizations_delegated_administrator` using the account ID and its service principal. For example:

```terraform
import {
  to = aws_organizations_delegated_administrator.example
  id = "123456789012/config.amazonaws.com"
}
```

Using `terraform import`, import `aws_organizations_delegated_administrator` using the account ID and its service principal. For example:

```console
% terraform import aws_organizations_delegated_administrator.example 123456789012/config.amazonaws.com
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `organizations:ListDelegatedAdministrators`

### Write (`apply`)

- `organizations:DeregisterDelegatedAdministrator`
- `organizations:ListDelegatedAdministrators`
- `organizations:RegisterDelegatedAdministrator`
