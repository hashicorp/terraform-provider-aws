---
subcategory: "CloudWatch Observability Admin"
layout: "aws"
page_title: "AWS: aws_observabilityadmin_centralization_rule_for_organization"
description: |-
  Manages an AWS CloudWatch Observability Admin Centralization Rule For Organization.
---

# Resource: aws_observabilityadmin_centralization_rule_for_organization

Manages an AWS CloudWatch Observability Admin Centralization Rule For Organization.

Centralization rules enable you to centralize log data from multiple AWS accounts and regions within your organization to a single destination account and region. This helps with log management, compliance, and cost optimization by consolidating logs in a central location.

This requires an AWS account within an organization with at least [delegated administrator permissions](https://docs.aws.amazon.com/organizations/latest/APIReference/API_RegisterDelegatedAdministrator.html).

## Example Usage

### Basic Centralization Rule

```terraform
data "aws_caller_identity" "current" {}
data "aws_organizations_organization" "current" {}

resource "aws_observabilityadmin_centralization_rule_for_organization" "example" {
  rule_name = "example-centralization-rule"

  rule {
    destination {
      region  = "eu-west-1"
      account = data.aws_caller_identity.current.account_id
    }

    source {
      regions = ["ap-southeast-1"]
      scope   = "OrganizationId = '${data.aws_organizations_organization.current.id}'"

      source_logs_configuration {
        encrypted_log_group_strategy = "SKIP"
        log_group_selection_criteria = "*"
      }
    }
  }

  tags = {
    Name        = "example-centralization-rule"
    Environment = "production"
  }
}
```

### Advanced Configuration with Encryption, Backup and Log Group Name Configuration

```terraform
data "aws_caller_identity" "current" {}
data "aws_organizations_organization" "current" {}

resource "aws_observabilityadmin_centralization_rule_for_organization" "advanced" {
  rule_name = "advanced-centralization-rule"

  rule {
    destination {
      region  = "eu-west-1"
      account = data.aws_caller_identity.current.account_id

      destination_logs_configuration {
        logs_encryption_configuration {
          encryption_strategy = "AWS_OWNED"
        }

        backup_configuration {
          region = "us-west-1"
        }

        log_group_name_configuration {
          log_group_name_pattern = "/centralized-logs/$${source.accountId}/$${source.region}/$${source.logGroup}"
        }
      }
    }

    source {
      regions = ["ap-southeast-1", "us-east-1"]
      scope   = "OrganizationId = '${data.aws_organizations_organization.current.id}'"

      source_logs_configuration {
        encrypted_log_group_strategy = "ALLOW"
        log_group_selection_criteria = "*"
      }
    }
  }

  tags = {
    Name        = "advanced-centralization-rule"
    Environment = "production"
    Team        = "observability"
  }
}
```

### Selective Log Group Filtering

```terraform
data "aws_caller_identity" "current" {}
data "aws_organizations_organization" "current" {}

resource "aws_observabilityadmin_centralization_rule_for_organization" "filtered" {
  rule_name = "filtered-centralization-rule"

  rule {
    destination {
      region  = "eu-west-1"
      account = data.aws_caller_identity.current.account_id
    }

    source {
      regions = ["ap-southeast-1", "us-east-1"]
      scope   = "OrganizationId = '${data.aws_organizations_organization.current.id}'"

      source_logs_configuration {
        encrypted_log_group_strategy = "ALLOW"
        log_group_selection_criteria = "LogGroupName LIKE '/aws/lambda%'"
      }
    }
  }

  tags = {
    Name   = "filtered-centralization-rule"
    Filter = "lambda-logs"
  }
}
```

### Metrics Centralization with Backup

```terraform
data "aws_caller_identity" "current" {}
data "aws_organizations_organization" "current" {}

resource "aws_observabilityadmin_centralization_rule_for_organization" "metrics" {
  rule_name = "metrics-centralization-rule"

  rule {
    destination {
      region  = "eu-west-1"
      account = data.aws_caller_identity.current.account_id

      destination_metrics_configuration {
        backup_configuration {
          region = "us-west-1"
        }
      }
    }

    source {
      regions = ["ap-southeast-1", "us-east-1"]
      scope   = "OrganizationId = '${data.aws_organizations_organization.current.id}'"

      source_metrics_configuration {
        metrics_selection_criteria = "*"
      }
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `rule` - (Required) Configuration block for the centralization rule. See [`rule` Block](#rule-block) below.
* `rule_name` - (Required) Name of the centralization rule. Must be unique within the organization.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `rule` Block

* `destination` - (Required) Configuration block for the destination where telemetry will be centralized. See [`destination` Block](#destination-block) below.
* `source` - (Required) Configuration block for the source of logs to be centralized. See [`source` Block](#source-block) below.

### `destination` Block

* `account` - (Required) AWS account ID where telemetry will be centralized.
* `destination_logs_configuration` - (Optional) Configuration block for destination logs settings. See [`destination_logs_configuration` Block](#destination_logs_configuration-block) below.
* `destination_metrics_configuration` - (Optional) Configuration block for destination metrics settings. See [`destination_metrics_configuration` Block](#destination_metrics_configuration-block) below.
* `region` - (Required) AWS region where telemetry will be centralized.

#### `destination_logs_configuration` Block

* `backup_configuration` - (Optional) Configuration block for backup settings. See [`destination_logs_configuration.backup_configuration` Block](#destination_logs_configurationbackup_configuration-block) below.
* `log_group_name_configuration` - (Optional) Configuration block for a naming pattern for destination log groups created during centralization. See [`log_group_name_configuration` Block](#log_group_name_configuration-block) below.
* `logs_encryption_configuration` - (Optional) Configuration block for logs encryption settings. See [`logs_encryption_configuration` Block](#logs_encryption_configuration-block) below.
* `tag_propagation_configuration` - (Optional) Configuration block for propagating source resource tags to centralized destination log groups. See [`tag_propagation_configuration` Block](#tag_propagation_configuration-block) below.

#### `destination_logs_configuration.backup_configuration` Block

* `kms_key_arn` - (Optional) ARN of the KMS key to use for backup encryption.
* `region` - (Optional) AWS region for backup storage.

#### `log_group_name_configuration` Block

* `log_group_name_pattern` - (Required) Pattern used for generating destination log group names during centralization. The pattern can contain static text and dynamic variables that are replaced with source attributes. For supported dynamic variables, see the [AWS documentation](https://docs.aws.amazon.com/cloudwatch/latest/observabilityadmin/API_LogGroupNameConfiguration.html). Note that `$` used in dynamic variables must be escaped as `$$` in Terraform configuration.

#### `logs_encryption_configuration` Block

* `encryption_conflict_resolution_strategy` - (Optional) Strategy for resolving encryption conflicts. Valid values: `ALLOW`, `SKIP`.
* `encryption_scope` - (Optional) Scope controlling which newly created destination log groups are encrypted with `kms_key_arn` when `encryption_strategy` is `CUSTOMER_MANAGED`. Valid values: `ENCRYPTED_SOURCE_ONLY` (default), `NEW_DESTINATION_LOG_GROUPS`. Not valid when `encryption_strategy` is `AWS_OWNED`.
* `encryption_strategy` - (Required) Encryption strategy for logs. Valid values: `AWS_OWNED`, `CUSTOMER_MANAGED`.
* `kms_key_arn` - (Optional) ARN of the KMS key to use for encryption when `encryption_strategy` is `CUSTOMER_MANAGED`.

#### `tag_propagation_configuration` Block

* `destination_role_arn` - (Required) ARN of the IAM role that the service assumes to propagate source resource tags to centralized destination log groups.
* `tag_conflict_resolution_strategy` - (Optional) Strategy for resolving tag conflicts when propagating tags to destination log groups. Valid values: `IN_SYNC`, `ADD_ONLY`, `UPDATE_SYNC`.

#### `destination_metrics_configuration` Block

* `backup_configuration` - (Optional) Configuration block for metrics backup settings. See [`destination_metrics_configuration.backup_configuration` Block](#destination_metrics_configurationbackup_configuration-block) below.

#### `destination_metrics_configuration.backup_configuration` Block

* `region` - (Required) AWS region for metrics backup destination.

### `source` Block

* `regions` - (Required) Set of AWS regions from which to centralize telemetry. Must contain at least one region.
* `scope` - (Required) Scope defining which resources to include. Use organization ID format: `OrganizationId = 'o-example123456'`.
* `source_logs_configuration` - (Optional) Configuration block for source logs settings. See [`source_logs_configuration` Block](#source_logs_configuration-block) below.
* `source_metrics_configuration` - (Optional) Configuration block for source metrics settings. See [`source_metrics_configuration` Block](#source_metrics_configuration-block) below.

#### `source_logs_configuration` Block

* `data_source_selection_criteria` - (Optional) Criteria for selecting data sources. Uses the same filter expression format as `log_group_selection_criteria`, but operates on Data Source Name and Data Source Type operands. When both `log_group_selection_criteria` and `data_source_selection_criteria` are specified, a log event must match both criteria to be centralized. Must be between 1 and 2000 characters.
* `encrypted_log_group_strategy` - (Required) Strategy for handling encrypted log groups. Valid values: `ALLOW`, `SKIP`.
* `log_group_selection_criteria` - (Optional) Criteria for selecting log groups. Use `*` for all log groups or OAM filter syntax like `LogGroupName LIKE '/aws/lambda%'`. Must be between 1 and 2000 characters.

#### `source_metrics_configuration` Block

* `metrics_selection_criteria` - (Required) Filter expression that selects which source metrics to centralize. Currently, only `*` (all metrics) is supported.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `rule_arn` - ARN of the centralization rule.
* `tag_propagation_failure_reason` - Reason tag propagation is unhealthy, when applicable (for example, `RoleNotAssumable` or `RoleLacksPermissions`).
* `tag_propagation_status` - Health status of tag propagation for the rule (for example, `Healthy` or `Unhealthy`). Independent of the overall rule health.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `5m`)
- `update` - (Default `5m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import CloudWatch Observability Admin Centralization Rule For Organization using the `rule_name`. For example:

```terraform
import {
  to = aws_observabilityadmin_centralization_rule_for_organization.example
  id = "example-centralization-rule"
}
```

Using `terraform import`, import CloudWatch Observability Admin Centralization Rule For Organization using the `rule_name`. For example:

```console
% terraform import aws_observabilityadmin_centralization_rule_for_organization.example example-centralization-rule
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `observabilityadmin:GetCentralizationRuleForOrganization`
- `observabilityadmin:ListTagsForResource`

### Write (`apply`)

- `observabilityadmin:CreateCentralizationRuleForOrganization`
- `observabilityadmin:DeleteCentralizationRuleForOrganization`
- `observabilityadmin:GetCentralizationRuleForOrganization`
- `observabilityadmin:ListTagsForResource`
- `observabilityadmin:TagResource`
- `observabilityadmin:UntagResource`
- `observabilityadmin:UpdateCentralizationRuleForOrganization`
