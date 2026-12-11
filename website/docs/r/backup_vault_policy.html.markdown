---
subcategory: "Backup"
layout: "aws"
page_title: "AWS: aws_backup_vault_policy"
description: |-
  Provides an AWS Backup vault policy resource.
---

# Resource: aws_backup_vault_policy

Provides an AWS Backup vault policy resource.

## Example Usage

```terraform
data "aws_caller_identity" "current" {}

resource "aws_backup_vault" "example" {
  name = "example"
}

data "aws_iam_policy_document" "example" {
  statement {
    effect = "Allow"

    principals {
      type        = "AWS"
      identifiers = [data.aws_caller_identity.current.account_id]
    }

    actions = [
      "backup:DescribeBackupVault",
      "backup:DeleteBackupVault",
      "backup:PutBackupVaultAccessPolicy",
      "backup:DeleteBackupVaultAccessPolicy",
      "backup:GetBackupVaultAccessPolicy",
      "backup:StartBackupJob",
      "backup:GetBackupVaultNotifications",
      "backup:PutBackupVaultNotifications",
    ]

    resources = [aws_backup_vault.example.arn]
  }
}

resource "aws_backup_vault_policy" "example" {
  backup_vault_name = aws_backup_vault.example.name
  policy            = data.aws_iam_policy_document.example.json
}
```

## Argument Reference

This resource supports the following arguments:

* `backup_vault_name` - (Required) Name of the backup vault to add policy for.
* `policy` - (Required) Backup vault access policy document in JSON format.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `backup_vault_arn` - ARN of the vault.
* `id` - Name of the vault.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Backup vault policy using the `name`. For example:

```terraform
import {
  to = aws_backup_vault_policy.test
  id = "TestVault"
}
```

Using `terraform import`, import Backup vault policy using the `name`. For example:

```console
% terraform import aws_backup_vault_policy.test TestVault
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `backup:GetBackupVaultAccessPolicy`

### Write (`apply`)

- `backup:DeleteBackupVaultAccessPolicy`
- `backup:GetBackupVaultAccessPolicy`
- `backup:PutBackupVaultAccessPolicy`
