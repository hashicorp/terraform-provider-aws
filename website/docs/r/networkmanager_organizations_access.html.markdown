---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_organizations_access"
description: |-
  Manages Network Manager trusted access to AWS Organizations.
---

# Resource: aws_networkmanager_organizations_access

Manages [Network Manager trusted access to AWS Organizations](https://docs.aws.amazon.com/organizations/latest/userguide/services-that-can-integrate-network-manager.html) from the organization's management account. Creating this resource enables trusted access and waits for any service-linked role deployment that Network Manager reports in progress. Destroying this resource disables trusted access across the organization. AWS retains service-linked roles after disabling access.

The Network Manager console also uses CloudFormation StackSets to deploy custom IAM roles for cross-account monitoring and console access. If you import trusted access that was enabled through the console, destroying this resource can leave those StackSets and their IAM roles in member accounts. See the [AWS guidance for disabling trusted access](https://docs.aws.amazon.com/organizations/latest/userguide/services-that-can-integrate-network-manager.html#integrate-disable-ta-network-manager) for cleanup instructions.

~> **Note:** Manage trusted access for `networkmanager.amazonaws.com` in one place. If `aws_organizations_organization` manages the complete `aws_service_access_principals` list, it can revoke access on a later apply. To manage service access individually, set `lifecycle { ignore_changes = [aws_service_access_principals] }` on the organization resource. This applies to the entire list.

## Example Usage

### Basic Usage

```terraform
resource "aws_networkmanager_organizations_access" "example" {}
```

### With a delegated administrator

Deregister all Network Manager delegated administrators before disabling trusted access. This dependency lets Terraform remove the administrator first during destroy.

```terraform
resource "aws_networkmanager_organizations_access" "example" {}

resource "aws_organizations_delegated_administrator" "example" {
  account_id        = "123456789012"
  service_principal = "networkmanager.amazonaws.com"

  depends_on = [aws_networkmanager_organizations_access.example]
}
```

## Argument Reference

This resource does not support any arguments.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `account_id` - ID of the AWS Organizations management account.

## Import

In Terraform v1.12.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) with the `identity` attribute to import enabled Network Manager trusted access. For example:

```terraform
import {
  to       = aws_networkmanager_organizations_access.example
  identity = { account_id = "123456789012" }
}

resource "aws_networkmanager_organizations_access" "example" {}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import enabled Network Manager trusted access using the management account ID. For example:

```terraform
import {
  to = aws_networkmanager_organizations_access.example
  id = "123456789012"
}
```

Using `terraform import`, import enabled Network Manager trusted access using the management account ID. For example:

```console
% terraform import aws_networkmanager_organizations_access.example 123456789012
```
