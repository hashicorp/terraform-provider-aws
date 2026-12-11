---
subcategory: "ECS (Elastic Container)"
layout: "aws"
page_title: "AWS: aws_ecs_cluster"
description: |-
  Provides an ECS cluster.
---

# Resource: aws_ecs_cluster

Provides an ECS cluster.

## Example Usage

```terraform
resource "aws_ecs_cluster" "foo" {
  name = "white-hart"

  setting {
    name  = "containerInsights"
    value = "enabled"
  }
}
```

### Execute Command Configuration with Override Logging

```terraform
resource "aws_kms_key" "example" {
  description             = "example"
  deletion_window_in_days = 7
}

resource "aws_cloudwatch_log_group" "example" {
  name = "example"
}

resource "aws_ecs_cluster" "test" {
  name = "example"

  configuration {
    execute_command_configuration {
      kms_key_id = aws_kms_key.example.arn
      logging    = "OVERRIDE"

      log_configuration {
        cloud_watch_encryption_enabled = true
        cloud_watch_log_group_name     = aws_cloudwatch_log_group.example.name
      }
    }
  }
}
```

### Fargate Ephemeral Storage Encryption with Customer-Managed KMS Key

```terraform
data "aws_caller_identity" "current" {}

resource "aws_kms_key" "example" {
  description             = "example"
  deletion_window_in_days = 7
}

resource "aws_kms_key_policy" "example" {
  key_id = aws_kms_key.example.id
  policy = jsonencode({
    Id = "ECSClusterFargatePolicy"
    Statement = [
      {
        Sid    = "Enable IAM User Permissions"
        Effect = "Allow"
        Principal = {
          "AWS" : "*"
        }
        Action   = "kms:*"
        Resource = "*"
      },
      {
        Sid    = "Allow generate data key access for Fargate tasks."
        Effect = "Allow"
        Principal = {
          Service = "fargate.amazonaws.com"
        }
        Action = [
          "kms:GenerateDataKeyWithoutPlaintext"
        ]
        Condition = {
          StringEquals = {
            "kms:EncryptionContext:aws:ecs:clusterAccount" = [
              data.aws_caller_identity.current.account_id
            ]
            "kms:EncryptionContext:aws:ecs:clusterName" = [
              "example"
            ]
          }
        }
        Resource = "*"
      },
      {
        Sid    = "Allow grant creation permission for Fargate tasks."
        Effect = "Allow"
        Principal = {
          Service = "fargate.amazonaws.com"
        }
        Action = [
          "kms:CreateGrant"
        ]
        Condition = {
          StringEquals = {
            "kms:EncryptionContext:aws:ecs:clusterAccount" = [
              data.aws_caller_identity.current.account_id
            ]
            "kms:EncryptionContext:aws:ecs:clusterName" = [
              "example"
            ]
          }
          "ForAllValues:StringEquals" = {
            "kms:GrantOperations" = [
              "Decrypt"
            ]
          }
        }
        Resource = "*"
      }
    ]
    Version = "2012-10-17"
  })
}

resource "aws_ecs_cluster" "test" {
  name = "example"

  configuration {
    managed_storage_configuration {
      fargate_ephemeral_storage_kms_key_id = aws_kms_key.example.arn
    }
  }
  depends_on = [
    aws_kms_key_policy.example
  ]
}
```

### Event Capture

The ECS console's [event capture](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-lifecycle-events.html) feature stores ECS events in CloudWatch Logs through an EventBridge rule. ECS does not offer an API to turn on event capture, but you can create the same resources directly. The console's cluster **History** tab reads events from a log group named `/aws/events/ecs/containerinsights/<cluster name>/performance`.

```terraform
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

resource "aws_ecs_cluster" "example" {
  name = "example"
}

resource "aws_cloudwatch_log_group" "example" {
  name              = "/aws/events/ecs/containerinsights/${aws_ecs_cluster.example.name}/performance"
  retention_in_days = 7
}

resource "aws_cloudwatch_event_rule" "example" {
  name = "EventsToLogs-${aws_ecs_cluster.example.name}"
  event_pattern = jsonencode({
    source = ["aws.ecs"]
    detail = {
      clusterArn = [aws_ecs_cluster.example.arn]
    }
  })
}

resource "aws_cloudwatch_event_target" "example" {
  rule = aws_cloudwatch_event_rule.example.name
  arn  = aws_cloudwatch_log_group.example.arn
}

# Create this policy once per Region. It covers every cluster's event capture log group.
resource "aws_cloudwatch_log_resource_policy" "example" {
  policy_name = "ecs-event-capture"
  policy_document = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid    = "EventBridgeToCloudWatchLogs"
        Effect = "Allow"
        Principal = {
          Service = "events.amazonaws.com"
        }
        Action = [
          "logs:CreateLogStream",
          "logs:PutLogEvents",
        ]
        Resource = "arn:${data.aws_partition.current.partition}:logs:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:log-group:/aws/events/ecs/containerinsights/*:*"
        Condition = {
          StringEquals = {
            "aws:SourceAccount" = data.aws_caller_identity.current.account_id
          }
          ArnLike = {
            "aws:SourceArn" = "arn:${data.aws_partition.current.partition}:events:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:rule/EventsToLogs*"
          }
        }
      },
    ]
  })
}
```

~> **Note:** CloudWatch Logs allows up to 10 resource policies per Region per account, and this quota cannot be increased. Share one resource policy across clusters, as shown above, instead of creating one per cluster. If event capture was previously turned on in the console, the account may already have a similar policy named `EventBridgeCloudWatchLogs`.

-> **Note:** The console can report event capture as turned off even when the **History** tab shows events captured with this configuration. The console only recognizes the EventBridge rule that it creates itself.

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the cluster (up to 255 letters, numbers, hyphens, and underscores)

The following arguments are optional:

* `configuration` - (Optional) Execute command configuration for the cluster. See [`configuration` Block](#configuration-block) for details.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `service_connect_defaults` - (Optional) Default Service Connect namespace. See [`service_connect_defaults` Block](#service_connect_defaults-block) for details.
* `setting` - (Optional) Configuration block(s) with cluster settings. For example, this can be used to enable CloudWatch Container Insights for a cluster. See [`setting` Block](#setting-block) for details.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `configuration` Block

The `configuration` configuration block supports the following arguments:

* `execute_command_configuration` - (Optional) Details of the execute command configuration. See [`execute_command_configuration` Block](#execute_command_configuration-block) for details.
* `managed_storage_configuration` - (Optional) Details of the managed storage configuration. See [`managed_storage_configuration` Block](#managed_storage_configuration-block) for details.

### `execute_command_configuration` Block

The `execute_command_configuration` configuration block supports the following arguments:

* `kms_key_id` - (Optional) KMS key ID to encrypt the data between the local client and the container.
* `log_configuration` - (Optional) Log configuration for the results of the execute command actions. Required when `logging` is `OVERRIDE`. See [`log_configuration` Block](#log_configuration-block) for details.
* `logging` - (Optional) Log setting to use for redirecting logs for your execute command results. Valid values: `NONE`, `DEFAULT`, `OVERRIDE`.

#### `log_configuration` Block

The `log_configuration` configuration block supports the following arguments:

* `cloud_watch_encryption_enabled` - (Optional) Whether to enable encryption on the CloudWatch logs. If not specified, encryption will be disabled.
* `cloud_watch_log_group_name` - (Optional) Name of the CloudWatch log group to send logs to.
* `s3_bucket_encryption_enabled` - (Optional) Whether to enable encryption on the logs sent to S3. If not specified, encryption will be disabled.
* `s3_bucket_name` - (Optional) Name of the S3 bucket to send logs to.
* `s3_key_prefix` - (Optional) Optional folder in the S3 bucket to place logs in.

### `managed_storage_configuration` Block

The `managed_storage_configuration` configuration block supports the following arguments:

* `fargate_ephemeral_storage_kms_key_id` - (Optional) KMS key ARN for the Fargate ephemeral storage.
* `kms_key_id` - (Optional) KMS key ARN to encrypt the managed storage.

### `service_connect_defaults` Block

The `service_connect_defaults` configuration block supports the following arguments:

* `namespace` - (Required) ARN of the [`aws_service_discovery_http_namespace`](/docs/providers/aws/r/service_discovery_http_namespace.html) that's used when you create a service and don't specify a Service Connect configuration.

### `setting` Block

The `setting` configuration block supports the following arguments:

* `name` - (Required) Name of the setting to manage. Valid values: `containerInsights`.
* `value` - (Required) Value to assign to the setting. Valid values: `enhanced`, `enabled`, `disabled`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN that identifies the cluster.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ecs_cluster.stateless
  identity = {
    name = "stateless-app"
  }
}

resource "aws_ecs_cluster" "stateless" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `name` (String) Name of the cluster.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import ECS clusters using the cluster name. For example:

```terraform
import {
  to = aws_ecs_cluster.stateless
  id = "stateless-app"
}
```

Using `terraform import`, import ECS clusters using the cluster name. For example:

```console
% terraform import aws_ecs_cluster.stateless stateless-app
```
