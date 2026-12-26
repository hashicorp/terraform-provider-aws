---
subcategory: "License Manager"
layout: "aws"
page_title: "AWS: aws_licensemanager_grant"
description: |-
  Provides a License Manager grant resource.
---

# Resource: aws_licensemanager_grant

Provides a License Manager grant. This allows for sharing licenses with other AWS accounts.

## Example Usage

```terraform
resource "aws_licensemanager_grant" "test" {
  name = "share-license-with-account"
  allowed_operations = [
    "ListPurchasedLicenses",
    "CheckoutLicense",
    "CheckInLicense",
    "ExtendConsumptionLicense",
    "CreateToken"
  ]
  license_arn = "arn:aws:license-manager::111111111111:license:l-exampleARN"
  principal   = "arn:aws:iam::111111111112:root"
  home_region = "us-east-1"
}
```

## Argument Reference

This resource supports the following arguments:

* `allowed_operations` - (Required) List of the allowed operations for the grant. This is a subset of the allowed operations on the license.
* `license_arn` - (Required) ARN of the license to grant.
* `name` - (Required) Name of the grant.
* `principal` - (Required) Target account for the grant in the form of the ARN for an account principal of the root user.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - Grant ARN.
* `home_region` - Home region for the license.
* `id` - Grant ARN (Same as `arn`).
* `parent_arn` - Parent ARN.
* `status` - Grant status.
* `version` - Grant version.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_licensemanager_grant` using the grant ARN. For example:

```terraform
import {
  to = aws_licensemanager_grant.test
  id = "arn:aws:license-manager::123456789011:grant:g-01d313393d9e443d8664cc054db1e089"
}
```

Using `terraform import`, import `aws_licensemanager_grant` using the grant ARN. For example:

```console
% terraform import aws_licensemanager_grant.test arn:aws:license-manager::123456789011:grant:g-01d313393d9e443d8664cc054db1e089
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `license-manager:GetGrant`

### Write (`apply`)

- `license-manager:CreateGrant`
- `license-manager:CreateGrantVersion`
- `license-manager:DeleteGrant`
- `license-manager:GetGrant`
- `license-manager:TagResource`
