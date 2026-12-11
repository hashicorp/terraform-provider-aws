---
subcategory: "Backup"
layout: "aws"
page_title: "AWS: aws_backup_logically_air_gapped_vault"
description: |-
  Terraform resource for managing an AWS Backup Logically Air Gapped Vault.
---

# Resource: aws_backup_logically_air_gapped_vault

Terraform resource for managing an AWS Backup Logically Air Gapped Vault.

## Example Usage

### Basic Usage

```terraform
resource "aws_backup_logically_air_gapped_vault" "example" {
  name               = "lag-example-vault"
  max_retention_days = 7
  min_retention_days = 7
}
```

## Argument Reference

This resource supports the following arguments:

* `encryption_key_arn` - (Optional) AWS KMS key identifier (ARN) used to encrypt the backups in the logically air-gapped vault.
* `max_retention_days` - (Required) Maximum retention period that the Logically Air Gapped Backup Vault retains recovery points.
* `min_retention_days` - (Required) Minimum retention period that the Logically Air Gapped Backup Vault retains recovery points.
* `name` - (Required) Name of the Logically Air Gapped Backup Vault to create.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Metadata that you can assign to help organize the resources that you create. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Logically Air Gapped Backup Vault.
* `id` - Name of the Logically Air Gapped Backup Vault.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Backup Logically Air Gapped Vault using the `id`. For example:

```terraform
import {
  to = aws_backup_logically_air_gapped_vault.example
  id = "lag-example-vault"
}
```

Using `terraform import`, import Backup Logically Air Gapped Vault using the `id`. For example:

```console
% terraform import aws_backup_logically_air_gapped_vault.example lag-example-vault
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `backup:DescribeBackupVault`
- `backup:ListTags`

### Write (`apply`)

- `backup:CreateLogicallyAirGappedBackupVault`
- `backup:DeleteBackupVault`
- `backup:DescribeBackupVault`
- `backup:ListTags`
- `backup:TagResource`
- `backup:UntagResource`
