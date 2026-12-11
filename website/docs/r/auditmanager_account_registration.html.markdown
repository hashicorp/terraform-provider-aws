---
subcategory: "Audit Manager"
layout: "aws"
page_title: "AWS: aws_auditmanager_account_registration"
description: |-
  Terraform resource for managing AWS Audit Manager Account Registration.
---

# Resource: aws_auditmanager_account_registration

Terraform resource for managing AWS Audit Manager Account Registration.

## Example Usage

### Basic Usage

```terraform
resource "aws_auditmanager_account_registration" "example" {}
```

### Deregister On Destroy

```terraform
resource "aws_auditmanager_account_registration" "example" {
  deregister_on_destroy = true
}
```

## Argument Reference

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `delegated_admin_account` - (Optional) Identifier for the delegated administrator account.
* `deregister_on_destroy` - (Optional) Flag to deregister AuditManager in the account upon destruction. Defaults to `false` (ie. AuditManager will remain active in the account, even if this resource is removed).
* `kms_key` - (Optional) KMS key identifier.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Unique identifier for the account registration. Since registration is applied per AWS region, this will be the active region name (ex. `us-east-1`).
* `status` - Status of the account registration request.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_auditmanager_account_registration.example
  identity = {
    region = "us-east-1"
  }
}

resource "aws_auditmanager_account_registration" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Audit Manager Account Registration resources using the `id`. For example:

```terraform
import {
  to = aws_auditmanager_account_registration.example
  id = "us-east-1"
}
```

Using `terraform import`, import Audit Manager Account Registration resources using the `id`. For example:

```console
% terraform import aws_auditmanager_account_registration.example us-east-1
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `auditmanager:GetAccountStatus`

### Write (`apply`)

- `auditmanager:DeregisterAccount`
- `auditmanager:GetAccountStatus`
- `auditmanager:RegisterAccount`
