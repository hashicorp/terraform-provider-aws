---
subcategory: "EFS (Elastic File System)"
layout: "aws"
page_title: "AWS: aws_efs_backup_policy"
description: |-
  Provides an Elastic File System (EFS) Backup Policy resource.
---

# Resource: aws_efs_backup_policy

Provides an Elastic File System (EFS) Backup Policy resource.
Backup policies turn automatic backups on or off for an existing file system.

## Example Usage

```terraform
resource "aws_efs_file_system" "fs" {
  creation_token = "my-product"
}

resource "aws_efs_backup_policy" "policy" {
  file_system_id = aws_efs_file_system.fs.id

  backup_policy {
    status = "ENABLED"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `file_system_id` - (Required) The ID of the EFS file system.
* `backup_policy` - (Required) A backup_policy object (documented below).

### Backup Policy Arguments

`backup_policy` supports the following arguments:

* `status` - (Required) A status of the backup policy. Valid values: `ENABLED`, `DISABLED`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - The ID that identifies the file system (e.g., fs-ccfc0d65).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_efs_backup_policy.example
  identity = {
    id = "fs-6fa144c6"
  }
}

resource "aws_efs_backup_policy" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) ID of the file system.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the EFS backup policies using the `id`. For example:

```terraform
import {
  to = aws_efs_backup_policy.example
  id = "fs-6fa144c6"
}
```

Using `terraform import`, import the EFS backup policies using the `id`. For example:

```console
% terraform import aws_efs_backup_policy.example fs-6fa144c6
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `elasticfilesystem:DescribeBackupPolicy`

### Write (`apply`)

- `elasticfilesystem:DescribeBackupPolicy`
- `elasticfilesystem:PutBackupPolicy`
