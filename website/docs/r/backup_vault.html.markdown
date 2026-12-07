---
subcategory: "Backup"
layout: "aws"
page_title: "AWS: aws_backup_vault"
description: |-
  Provides an AWS Backup vault resource.
---

# Resource: aws_backup_vault

Provides an AWS Backup vault resource.

## Example Usage

```terraform
resource "aws_backup_vault" "example" {
  name        = "example_backup_vault"
  kms_key_arn = aws_kms_key.example.arn
}
```

## Argument Reference

This resource supports the following arguments:

* `force_destroy` - (Optional) Whether to delete all recovery points stored in the vault so that the vault can be destroyed without error. Default value: `false`.
* `kms_key_arn` - (Optional) Server-side encryption key that is used to protect your backups.
* `name` - (Required) Name of the backup vault to create.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Metadata that you can assign to help organize the resources that you create. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the vault.
* `id` - Name of the vault.
* `recovery_points` - Number of recovery points that are stored in a backup vault.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_backup_vault.example
  identity = {
    name = "TestVault"
  }
}

resource "aws_backup_vault" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `name` (String) Name of the backup vault.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Backup vault using the `name`. For example:

```terraform
import {
  to = aws_backup_vault.test-vault
  id = "TestVault"
}
```

Using `terraform import`, import Backup vault using the `name`. For example:

```console
% terraform import aws_backup_vault.test-vault TestVault
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `backup:DescribeBackupVault`
- `backup:ListTags`

### Write (`apply`)

- `backup:CreateBackupVault`
- `backup:DeleteBackupVault`
- `backup:DeleteRecoveryPoint`
- `backup:DescribeBackupVault`
- `backup:DescribeRecoveryPoint`
- `backup:ListRecoveryPointsByBackupVault`
- `backup:ListTags`
- `backup:TagResource`
- `backup:UntagResource`
