---
subcategory: "Secrets Manager"
layout: "aws"
page_title: "AWS: aws_secretsmanager_secret_rotation"
description: |-
  Provides a resource to manage AWS Secrets Manager secret rotation
---

# Resource: aws_secretsmanager_secret_rotation

Provides a resource to manage AWS Secrets Manager secret rotation. To manage a secret, see the [`aws_secretsmanager_secret` resource](/docs/providers/aws/r/secretsmanager_secret.html). To manage a secret value, see the [`aws_secretsmanager_secret_version` resource](/docs/providers/aws/r/secretsmanager_secret_version.html).

## Example Usage

### Basic

```terraform
resource "aws_secretsmanager_secret_rotation" "example" {
  secret_id           = aws_secretsmanager_secret.example.id
  rotation_lambda_arn = aws_lambda_function.example.arn

  rotation_rules {
    automatically_after_days = 30
  }
}
```

### Managed External Secret Rotation

For managed external secrets that are rotated by AWS partner integrations:

```terraform
resource "aws_secretsmanager_secret" "example" {
  name = "example-salesforce-client-secret"
  type = "SalesforceClientSecret"
}

resource "aws_secretsmanager_secret_rotation" "example" {
  secret_id = aws_secretsmanager_secret.example.id

  external_secret_rotation_role_arn = aws_iam_role.example.arn

  external_secret_rotation_metadata {
    key   = "adminSecretArn"
    value = aws_secretsmanager_secret.example.arn
  }

  external_secret_rotation_metadata {
    key   = "apiVersion"
    value = "v65.0"
  }

  rotation_rules {
    automatically_after_days = var.rotation_days
  }
}
```

For more information about managed external secrets and partner-specific metadata requirements, see the [AWS documentation](https://docs.aws.amazon.com/secretsmanager/latest/userguide/managed-external-secrets.html) and [partner-specific guides](https://docs.aws.amazon.com/secretsmanager/latest/userguide/mes-partners.html).

### Disable Rotation for a Managed Secret

When a secret is managed by AWS, such as an RDS master user password secret created via `manage_master_user_password`, rotation is enabled automatically. Set `rotation_enabled` to `false` (and omit `rotation_rules`) to turn that rotation off:

```terraform
resource "aws_db_instance" "example" {
  # ...
  manage_master_user_password = true
}

resource "aws_secretsmanager_secret_rotation" "example" {
  secret_id        = aws_db_instance.example.master_user_secret[0].secret_arn
  rotation_enabled = false
}
```

~> **NOTE:** For Amazon Aurora and other clustered engines, rotation is finalized once a cluster instance is available, and AWS re-enables rotation if it is cancelled before then. Ensure this resource depends on the cluster instance (for example, with `depends_on = [aws_rds_cluster_instance.example]`) so the cancellation is applied after the instance is available.

When `rotation_enabled` is `false`, `rotation_rules` must be omitted. If you toggle rotation on and off through a variable (for example, in a module), gate the block with a [`dynamic` block](https://developer.hashicorp.com/terraform/language/expressions/dynamic-blocks) so it is only present when rotation is enabled:

```terraform
variable "rotation_enabled" {
  type    = bool
  default = true
}

resource "aws_secretsmanager_secret_rotation" "example" {
  secret_id        = aws_db_instance.example.master_user_secret[0].secret_arn
  rotation_enabled = var.rotation_enabled

  dynamic "rotation_rules" {
    for_each = var.rotation_enabled ? [1] : []

    content {
      automatically_after_days = 30
    }
  }
}
```

### Rotation Configuration

To enable automatic secret rotation, the Secrets Manager service requires usage of a Lambda function. The [Rotate Secrets section in the Secrets Manager User Guide](https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html) provides additional information about deploying a prebuilt Lambda functions for supported credential rotation (e.g., RDS) or deploying a custom Lambda function.

~> **NOTE:** Configuring rotation causes the secret to rotate once as soon as you enable rotation. Before you do this, you must ensure that all of your applications that use the credentials stored in the secret are updated to retrieve the secret from AWS Secrets Manager. The old credentials might no longer be usable after the initial rotation and any applications that you fail to update will break as soon as the old credentials are no longer valid.

~> **NOTE:** If you cancel a rotation that is in progress (by removing the `rotation` configuration), it can leave the VersionStage labels in an unexpected state. Depending on what step of the rotation was in progress, you might need to remove the staging label AWSPENDING from the partially created version, specified by the SecretVersionId response value. You should also evaluate the partially rotated new version to see if it should be deleted, which you can do by removing all staging labels from the new version's VersionStage field.

## Argument Reference

This resource supports the following arguments:

* `external_secret_rotation_metadata` - (Optional) Configuration block for metadata required by the external secret partner. Required for managed external secrets. See details below.
* `external_secret_rotation_role_arn` - (Optional) ARN of the IAM role that allows Secrets Manager to rotate the secret held by a third-party partner. Required for managed external secrets.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `rotate_immediately` - (Optional) Whether to rotate the secret immediately or wait until the next scheduled rotation window. The rotation schedule is defined in `rotation_rules`. For secrets that use a Lambda rotation function to rotate, if you don't immediately rotate the secret, Secrets Manager tests the rotation configuration by running the testSecret step (https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotate-secrets_how.html) of the Lambda rotation function. The test creates an AWSPENDING version of the secret and then removes it. Defaults to `true`.
* `rotation_enabled` - (Optional) Whether automatic rotation is enabled for the secret. Set to `false` to disable rotation on a secret whose rotation is otherwise managed by AWS (for example, an RDS master user password secret). When `false`, `rotation_rules` must be omitted. Defaults to enabled when `rotation_rules` is configured. Destroying this resource does not re-enable the automatic rotation that AWS configured.
* `rotation_lambda_arn` - (Optional) ARN of the Lambda function that can rotate the secret. Must be supplied if the secret is not managed by AWS.
* `rotation_rules` - (Optional) Structure that defines the rotation configuration for this secret. Required unless `rotation_enabled` is `false`. Defined below.
* `secret_id` - (Required) Secret to which you want to add a new version. You can specify either the ARN or the friendly name of the secret. The secret must already exist.

### `rotation_rules` Block

* `automatically_after_days` - (Optional) Number of days between automatic scheduled rotations of the secret. Either `automatically_after_days` or `schedule_expression` must be specified.
* `duration` - (Optional) - The length of the rotation window in hours. For example, `3h` for a three hour window.
* `schedule_expression` - (Optional) `cron()` or `rate()` expression that defines the schedule for rotating your secret. Either `automatically_after_days` or `schedule_expression` must be specified.

### `external_secret_rotation_metadata` Block

* `key` - (Required) Metadata key name. Partner-specific keys are required for each external secret type. See [partner documentation](https://docs.aws.amazon.com/secretsmanager/latest/userguide/mes-partners.html) for required keys.
* `value` - (Required) Metadata value for the specified key.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ARN of the secret.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_secretsmanager_secret_rotation.example
  identity = {
    "arn" = "arn:aws:secretsmanager:us-east-1:123456789012:secret:example-123456"
  }
}

resource "aws_secretsmanager_secret_rotation" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `secret_id` (String) ARN of the Secrets Manager secret.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_secretsmanager_secret_rotation` using the secret ARN. For example:

```terraform
import {
  to = aws_secretsmanager_secret_rotation.example
  id = "arn:aws:secretsmanager:us-east-1:123456789012:secret:example-123456"
}
```

Using `terraform import`, import `aws_secretsmanager_secret_rotation` using the secret ARN. For example:

```console
% terraform import aws_secretsmanager_secret_rotation.example arn:aws:secretsmanager:us-east-1:123456789012:secret:example-123456
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `secretsmanager:DescribeSecret`

### Write (`apply`)

- `iam:PassRole`
- `secretsmanager:CancelRotateSecret`
- `secretsmanager:DescribeSecret`
- `secretsmanager:RotateSecret`
