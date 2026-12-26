---
subcategory: "CloudFormation"
layout: "aws"
page_title: "AWS: aws_cloudformation_organizations_access"
description: |-
  Manages trusted access between AWS CloudFormation StackSets and AWS Organizations.
---

# Resource: aws_cloudformation_organizations_access

Manages [trusted access between AWS CloudFormation StackSets and AWS Organizations](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-orgs-activate-trusted-access.html). Configure this resource once per organization, using the management account of an organization with all features enabled.

Creating this resource activates trusted access. Destroying it deactivates trusted access for the entire organization and prevents the management account from creating or managing service-managed StackSets.

~> **Note:** The [`aws_organizations_organization` resource](/docs/providers/aws/r/organizations_organization.html) manages the complete set of trusted service principals through `aws_service_access_principals`. When using both resources, set `lifecycle { ignore_changes = [aws_service_access_principals] }` on the organization resource and manage service access separately. Otherwise, the organization resource can disable StackSets trusted access on a later apply. This lifecycle rule applies to the entire list of principals.

## Example Usage

### Basic Usage

```terraform
resource "aws_cloudformation_organizations_access" "example" {}
```

### With a StackSets Delegated Administrator

Deregister all StackSets delegated administrators before deactivating trusted access. When Terraform manages both resources, make the delegated administrator depend on trusted access so Terraform deregisters it first during destroy.

```terraform
resource "aws_cloudformation_organizations_access" "example" {}

resource "aws_organizations_delegated_administrator" "example" {
  account_id        = "123456789012"
  service_principal = "member.org.stacksets.cloudformation.amazonaws.com"

  depends_on = [aws_cloudformation_organizations_access.example]
}
```

## Argument Reference

This resource does not support any arguments.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `account_id` - ID of the AWS Organizations management account.

## Import

In Terraform v1.12.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) with the `identity` attribute to import active StackSets trusted access. For example:

```terraform
import {
  to       = aws_cloudformation_organizations_access.example
  identity = { account_id = "123456789012" }
}

resource "aws_cloudformation_organizations_access" "example" {}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import active StackSets trusted access using the management account ID. For example:

```terraform
import {
  to = aws_cloudformation_organizations_access.example
  id = "123456789012"
}
```

Using `terraform import`, import active StackSets trusted access using the management account ID. For example:

```console
% terraform import aws_cloudformation_organizations_access.example 123456789012
```
