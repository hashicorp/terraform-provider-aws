---
subcategory: "License Manager"
layout: "aws"
page_title: "AWS: aws_licensemanager_grant_accepter"
description: |-
  Accepts a License Manager grant resource.
---

# Resource: aws_licensemanager_grant_accepter

Accepts a License Manager grant. This allows for sharing licenses with other aws accounts.

## Example Usage

```terraform
resource "aws_licensemanager_grant_accepter" "test" {
  grant_arn = "arn:aws:license-manager::123456789012:grant:g-1cf9fba4ba2f42dcab11c686c4b4d329"
}
```

## Argument Reference

This resource supports the following arguments:

* `grant_arn` - (Required) ARN of the grant to accept.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `allowed_operations` - List of the allowed operations for the grant.
* `home_region` - Home region for the license.
* `id` - Grant ARN.
* `license_arn` - ARN of the license for the grant.
* `name` - Name of the grant.
* `parent_arn` - Parent ARN.
* `principal` - Target account for the grant.
* `status` - Grant status.
* `version` - Grant version.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_licensemanager_grant_accepter` using the grant ARN. For example:

```terraform
import {
  to = aws_licensemanager_grant_accepter.test
  id = "arn:aws:license-manager::123456789012:grant:g-1cf9fba4ba2f42dcab11c686c4b4d329"
}
```

Using `terraform import`, import `aws_licensemanager_grant_accepter` using the grant ARN. For example:

```console
% terraform import aws_licensemanager_grant_accepter.test arn:aws:license-manager::123456789012:grant:g-1cf9fba4ba2f42dcab11c686c4b4d329
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `license-manager:ListReceivedGrants`

### Write (`apply`)

- `license-manager:AcceptGrant`
- `license-manager:ListReceivedGrants`
- `license-manager:RejectGrant`
