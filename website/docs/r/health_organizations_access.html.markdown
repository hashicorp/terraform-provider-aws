---
subcategory: "Health"
layout: "aws"
page_title: "AWS: aws_health_organizations_access"
description: |-
  Manages the AWS Health organizational view.
---

# Resource: aws_health_organizations_access

Manages the [AWS Health organizational view](https://docs.aws.amazon.com/health/latest/ug/aggregate-events.html) from the AWS Organizations management account. Creating this resource enables trusted access to aggregate Health events for member accounts and creates the AWS Health service-linked role. Destroying the resource stops event aggregation and leaves the service-linked role in the management account.

The management account must have a [support plan that includes access to the AWS Health API](https://docs.aws.amazon.com/health/latest/APIReference/API_EnableHealthServiceAccessForOrganization.html). AWS Health organizational view is [unavailable in the China Regions](https://docs.amazonaws.cn/en_us/aws/latest/userguide/health.html).

~> **Note:** Manage trusted access for `health.amazonaws.com` in one place. If `aws_organizations_organization` manages the complete `aws_service_access_principals` list, it can revoke access on a later apply. To manage service access individually, set `lifecycle { ignore_changes = [aws_service_access_principals] }` on the organization resource. This applies to the entire list.

## Example Usage

### Basic Usage

```terraform
resource "aws_health_organizations_access" "example" {}
```

### With a delegated administrator

```terraform
resource "aws_health_organizations_access" "example" {}

resource "aws_organizations_delegated_administrator" "example" {
  account_id        = "123456789012"
  service_principal = "health.amazonaws.com"

  depends_on = [aws_health_organizations_access.example]
}
```

## Argument Reference

This resource does not support any arguments.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `account_id` - ID of the AWS Organizations management account.

## Import

In Terraform v1.12.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) with the `identity` attribute to import an enabled AWS Health organizational view. For example:

```terraform
import {
  to       = aws_health_organizations_access.example
  identity = { account_id = "123456789012" }
}

resource "aws_health_organizations_access" "example" {}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import an enabled AWS Health organizational view using the management account ID. For example:

```terraform
import {
  to = aws_health_organizations_access.example
  id = "123456789012"
}
```

Using `terraform import`, import an enabled AWS Health organizational view using the management account ID. For example:

```console
% terraform import aws_health_organizations_access.example 123456789012
```
