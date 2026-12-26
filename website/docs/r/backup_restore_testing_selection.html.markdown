---
subcategory: "Backup"
layout: "aws"
page_title: "AWS: aws_backup_restore_testing_selection"
description: |-
  Terraform resource for managing an AWS Backup Restore Testing Selection.
---

# Resource: aws_backup_restore_testing_selection

Terraform resource for managing an AWS Backup Restore Testing Selection.

## Example Usage

### Basic Usage

```terraform
resource "aws_backup_restore_testing_selection" "example" {
  name = "ec2_selection"

  restore_testing_plan_name = aws_backup_restore_testing_plan.example.name
  protected_resource_type   = "EC2"
  iam_role_arn              = aws_iam_role.example.arn

  protected_resource_arns = ["*"]
}
```

### Advanced Usage

```terraform
resource "aws_backup_restore_testing_selection" "example" {
  name = "ec2_selection"

  restore_testing_plan_name = aws_backup_restore_testing_plan.example.name
  protected_resource_type   = "EC2"
  iam_role_arn              = aws_iam_role.example.arn

  protected_resource_conditions {
    string_equals {
      key   = "aws:ResourceTag/backup"
      value = true
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `iam_role_arn` - (Required) ARN of the IAM role.
* `name` - (Required) Name of the backup restore testing selection.
* `protected_resource_arns` - (Optional) ARNs for the protected resources.
* `protected_resource_conditions` - (Optional) Conditions for the protected resource. See [`protected_resource_conditions`](#protected_resource_conditions-block) below.
* `protected_resource_type` - (Required) Type of the protected resource.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `restore_metadata_overrides` - (Optional) Override certain restore metadata keys. See the complete list of [restore testing inferred metadata](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing-inferred-metadata.html) .
* `restore_testing_plan_name` - (Required) Name of the restore testing plan.
* `validation_window_hours` - (Optional) Amount of hours available to run a validation script on the data. Valid range is `0` to `168`. A value of `0` deletes the restored resource as soon as the restore job completes.

### `protected_resource_conditions` Block

* `string_equals` - (Optional) List of string equals conditions for resource tags. Filters the values of your tagged resources for only those resources that you tagged with the same value. Also called "exact matching.". See [`string_equals`](#string_equals-block) below.
* `string_not_equals` - (Optional) List of string not equals conditions for resource tags. Filters the values of your tagged resources for only those resources that you tagged that do not have the same value. Also called "negated matching.". See [`string_not_equals`](#string_not_equals-block) below.

### `string_equals` Block

* `key` - (Required) Tag name, must start with one of the following prefixes: [aws:ResourceTag/] with a Minimum length of 1. Maximum length of 128, and can contain characters that are letters, white space, and numbers that can be represented in UTF-8 and the following characters: `+ - = . _ : /`.
* `value` - (Required) Value of the Tag. Maximum length of 256.

### `string_not_equals` Block

* `key` - (Required) Tag name, must start with one of the following prefixes: [aws:ResourceTag/] with a Minimum length of 1. Maximum length of 128, and can contain characters that are letters, white space, and numbers that can be represented in UTF-8 and the following characters: `+ - = . _ : /`.
* `value` - (Required) Value of the Tag. Maximum length of 256.

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Backup Restore Testing Selection using `name:restore_testing_plan_name`. For example:

```terraform
import {
  to = aws_backup_restore_testing_selection.example
  id = "my_testing_selection:my_testing_plan"
}
```

Using `terraform import`, import Backup Restore Testing Selection using `name:restore_testing_plan_name`. For example:

```console
% terraform import aws_backup_restore_testing_selection.example restore_testing_selection_12345678:restore_testing_plan_12345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `backup:GetRestoreTestingSelection`

### Write (`apply`)

- `backup:CreateRestoreTestingSelection`
- `backup:DeleteRestoreTestingSelection`
- `backup:GetRestoreTestingSelection`
- `backup:UpdateRestoreTestingSelection`
- `iam:PassRole`
