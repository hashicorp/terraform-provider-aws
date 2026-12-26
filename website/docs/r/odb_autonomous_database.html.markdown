---
subcategory: "Oracle Database@AWS"
layout: "AWS: aws_odb_autonomous_database"
page_title: "AWS: aws_odb_autonomous_database"
description: |-
  Manages an Oracle Database@AWS Autonomous Database Serverless instance.
---

# Resource: aws_odb_autonomous_database

Manages an Oracle Database@AWS Autonomous Database Serverless (ADB-S) instance. ADB-S uses shared Exadata infrastructure managed by Oracle and requires an existing ODB network; it does not require a customer-managed Exadata infrastructure or VM cluster.

Provisioning, updating, and deleting an Autonomous Database are asynchronous and can take several hours. The AWS account and Region must be onboarded for Oracle Database@AWS and have sufficient service quotas.

The AWS API defines all create parameters as optional because the valid combination depends on `source`. For a new database (`source = "NONE"`), configure the ODB network, database identity, workload, compute, storage, license, and ADMIN password values required by your Oracle Database@AWS tenancy.

## Example Usage

### Basic Usage

Write-only arguments require Terraform 1.11 or later. With earlier Terraform versions, use the sensitive `admin_password` argument instead; its value is stored in Terraform state.

```terraform
variable "autonomous_database_admin_password" {
  type      = string
  sensitive = true
}

resource "aws_odb_autonomous_database" "example" {
  admin_password_wo         = var.autonomous_database_admin_password
  admin_password_wo_version = 1
  compute_count             = 2
  data_storage_size_in_tbs  = 1
  db_name                   = "TFADBEXAMPLE"
  db_workload               = "OLTP"
  display_name              = "terraform-adbs-example"
  license_model             = "LICENSE_INCLUDED"
  odb_network_id            = aws_odb_network.example.id
  source                    = "NONE"

  tags = {
    Environment = "example"
  }
}
```

### AWS Secrets Manager ADMIN Password

To retrieve the ADMIN password from AWS Secrets Manager, first enable the account-level [`aws_odb_autonomous_database_secrets_manager_integration`](./odb_autonomous_database_secrets_manager_integration.html.markdown). Then create a customer-managed IAM role that trusts the Oracle-managed service role exported by that resource and grants `secretsmanager:GetSecretValue` permission on the secret.

```terraform
resource "aws_odb_autonomous_database" "example" {
  # Other required Autonomous Database configuration omitted.

  admin_password_source {
    customer_managed_aws_secret {
      external_id_type = "compartment_ocid"
      iam_role_arn     = "arn:aws:iam::123456789012:role/ADBSSecretManagerReadRole"
      secret_arn       = "arn:aws:secretsmanager:us-east-1:123456789012:secret:adbs-admin-password"
    }
  }
}
```

### Reading the Created Database

```terraform
data "aws_odb_autonomous_database" "example" {
  id = aws_odb_autonomous_database.example.id
}
```

## Argument Reference

The following arguments are optional:

* `admin_password` - (Optional) Sensitive password for the `ADMIN` user. Must be between 12 and 30 characters. This value is stored in Terraform state. Conflicts with `admin_password_source` and `admin_password_wo`.
* `admin_password_source` - (Optional) Source of the `ADMIN` password. Conflicts with `admin_password` and `admin_password_wo`. See [`admin_password_source` Block](#admin_password_source-block) below.
* `admin_password_wo` - (Optional) Sensitive write-only password for the `ADMIN` user. Must be between 12 and 30 characters. The value is sent to AWS but is never stored in Terraform plan or state. Requires Terraform 1.11 or later. Set `admin_password_wo_version` with this argument. Conflicts with `admin_password` and `admin_password_source`.
* `admin_password_wo_version` - (Optional) Arbitrary integer stored in state. Change this value together with `admin_password_wo` to rotate the ADMIN password.
* `allowlisted_ips` - (Optional) List of between 1 and 1024 IP addresses allowed to access the database.
* `auto_refresh_frequency_in_seconds` - (Optional) Automatic refresh frequency, in seconds, for a refreshable clone.
* `auto_refresh_point_lag_in_seconds` - (Optional) Refresh lag, in seconds, between a refreshable clone and its source.
* `autonomous_maintenance_schedule_type` - (Optional) Maintenance schedule type. Valid values are `EARLY` and `REGULAR`.
* `backup_retention_period_in_days` - (Optional) Automatic backup retention period, in days.
* `byol_compute_count_limit` - (Optional) Maximum compute capacity under the bring-your-own-license model. Minimum value is `2`.
* `character_set` - (Optional) Database character set. Changing this value creates a new resource.
* `compute_count` - (Optional) Compute capacity in ECPUs or OCPUs. Valid values are from `0.1` through `512`.
* `cpu_core_count` - (Optional) Allocated CPU core count. Valid values are from `1` through `128`.
* `customer_contacts_to_send_to_oci` - (Optional) Customer contacts that receive operational notifications from OCI. See [`customer_contacts_to_send_to_oci` Block](#customer_contacts_to_send_to_oci-block) below.
* `data_storage_size_in_gbs` - (Optional) Data volume size in GB. Valid values are from `20` through `393216`.
* `data_storage_size_in_tbs` - (Optional) Data volume size in TB. Configured values must be whole numbers from `1` through `384`. When this argument is omitted, AWS can return a fractional value, for example when storage is configured in GB.
* `database_edition` - (Optional) Oracle Database edition. Valid values are `STANDARD_EDITION` and `ENTERPRISE_EDITION`.
* `db_name` - (Optional) Database name. Must begin with a letter, contain only alphanumeric characters, and contain at most 30 characters.
* `db_tools_details` - (Optional) Database management tools to enable. See [`db_tools_details` Block](#db_tools_details-block) below.
* `db_version` - (Optional) Oracle Database software version.
* `db_workload` - (Optional) Database workload. Valid values are `OLTP`, `AJD`, `APEX`, and `LH`.
* `display_name` - (Optional) User-friendly database name.
* `encryption_key_provider` - (Optional) Encryption key provider. Valid configurable values are `ORACLE_MANAGED` and `AWS_KMS`.
* `is_auto_scaling_enabled` - (Optional) Whether automatic compute scaling is enabled.
* `is_auto_scaling_for_storage_enabled` - (Optional) Whether automatic storage scaling is enabled.
* `is_backup_retention_locked` - (Optional) Whether the backup retention period is locked against shortening.
* `is_local_data_guard_enabled` - (Optional) Whether local Oracle Data Guard is enabled.
* `is_mtls_connection_required` - (Optional) Whether mutual TLS is required for database connections.
* `is_refreshable_clone` - (Optional) Whether the database is a refreshable clone.
* `kms_key_id` - (Optional) ARN of the AWS KMS key used when `encryption_key_provider` is `AWS_KMS`.
* `license_model` - (Optional) Oracle license model. Valid values are `BRING_YOUR_OWN_LICENSE` and `LICENSE_INCLUDED`.
* `local_adg_auto_failover_max_data_loss_limit` - (Optional) Maximum data-loss limit, in seconds, for automatic local Data Guard failover.
* `long_term_backup_schedule` - (Optional) Long-term backup schedule. See [`long_term_backup_schedule` Block](#long_term_backup_schedule-block) below.
* `ncharacter_set` - (Optional) National character set. Changing this value creates a new resource.
* `odb_network_id` - (Optional) ID of the ODB network used by the database. Changing this value creates a new resource.
* `open_mode` - (Optional) Database open mode.
* `permission_level` - (Optional) Database permission level.
* `private_endpoint_ip` - (Optional) Private endpoint IP address.
* `private_endpoint_label` - (Optional) Private endpoint label.
* `refreshable_mode` - (Optional) Refresh mode for a refreshable clone.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `resource_pool_leader_id` - (Optional) ID of the resource-pool leader Autonomous Database.
* `resource_pool_summary` - (Optional) Resource pool configuration. See [`resource_pool_summary` Block](#resource_pool_summary-block) below.
* `scheduled_operations` - (Optional) Scheduled database start and stop times. See [`scheduled_operations` Block](#scheduled_operations-block) below.
* `source` - (Optional) Source from which to create the database. Valid values are `NONE`, `DATABASE`, `BACKUP_FROM_ID`, `BACKUP_FROM_TIMESTAMP`, `CROSS_REGION_DATAGUARD`, `CROSS_REGION_DISASTER_RECOVERY`, and `CLONE_TO_REFRESHABLE`. Changing this value creates a new resource.
* `source_configuration` - (Optional) Source-specific configuration used during creation. See [`source_configuration` Block](#source_configuration-block) below. Changing this value creates a new resource.
* `standby_allowlisted_ips` - (Optional) List of between 1 and 1024 IP addresses allowed to access the standby database.
* `standby_allowlisted_ips_source` - (Optional) Source of the standby allowlist. Valid values are `PRIMARY`, `SEPARATE`, and `NOT_APPLICABLE`.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `time_of_auto_refresh_start` - (Optional) RFC3339 timestamp at which automatic refresh begins.
* `transportable_tablespace` - (Optional) Transportable tablespace configuration. See [`transportable_tablespace` Block](#transportable_tablespace-block) below. Changing this value creates a new resource.

### `admin_password_source` Block

At most one `admin_password_source` block can be configured.

#### `customer_managed_aws_secret` Block

Exactly one `customer_managed_aws_secret` block must be configured.

* `external_id_type` - (Required) OCI identifier type used as the external ID when OCI assumes the customer-managed IAM role. Valid values are `database_ocid`, `compartment_ocid`, and `tenant_ocid`.
* `iam_role_arn` - (Required) ARN of the customer-managed IAM role OCI assumes to retrieve the secret. Its trust policy must allow the Oracle-managed service role to assume it.
* `secret_arn` - (Required) ARN of the AWS Secrets Manager secret containing the ADMIN password.

### `customer_contacts_to_send_to_oci` Block

Removing all configured blocks clears the database's customer contacts.

* `email` - (Required) Email address that receives operational notifications from OCI.

### `db_tools_details` Block

* `compute_count` - (Optional) Compute capacity allocated to the database tool.
* `is_enabled` - (Optional) Whether the database tool is enabled.
* `max_idle_time_in_minutes` - (Optional) Maximum idle time before the tool is shut down.
* `name` - (Optional) Database tool name.

### `long_term_backup_schedule` Block

At most one block can be configured. Removing this block disables the long-term backup schedule.

* `is_disabled` - (Optional) Whether the long-term backup schedule is disabled.
* `repeat_cadence` - (Optional) Backup cadence. Valid values are `ONE_TIME`, `WEEKLY`, `MONTHLY`, and `YEARLY`.
* `retention_period_in_days` - (Optional) Backup retention period. Valid values are from `90` through `3650`.
* `time_of_backup` - (Optional) RFC3339 timestamp at which the backup is taken.

### `resource_pool_summary` Block

At most one block can be configured. Removing this block disables the resource pool.

* `is_disabled` - (Optional) Whether the resource pool is disabled.
* `pool_size` - (Optional) Number of Autonomous Databases the pool can contain.
* `pool_storage_size_in_tbs` - (Optional) Pool storage size in TB.

### `scheduled_operations` Block

Removing all configured blocks clears the scheduled database start and stop times.

* `day_of_week` - (Required) Day of the week.
* `scheduled_start_time` - (Optional) Scheduled start time in UTC.
* `scheduled_stop_time` - (Optional) Scheduled stop time in UTC.

### `source_configuration` Block

At most one `source_configuration` block can be configured. The block must contain exactly one of the source-specific blocks below. Changing any source configuration creates a new resource.

#### `clone_to_refreshable` Block

* `auto_refresh_frequency_in_seconds` - (Optional) Automatic refresh frequency in seconds.
* `auto_refresh_point_lag_in_seconds` - (Optional) Refresh lag in seconds.
* `clone_type` - (Optional) Clone type.
* `open_mode` - (Optional) Clone open mode.
* `refreshable_mode` - (Optional) Refresh mode.
* `source_autonomous_database_id` - (Required) ID of the source Autonomous Database.
* `time_of_auto_refresh_start` - (Optional) RFC3339 automatic refresh start timestamp.

#### `cross_region_data_guard` Block

* `source_autonomous_database_arn` - (Required) ARN of the source Autonomous Database.

#### `cross_region_disaster_recovery` Block

* `is_replicate_automatic_backups` - (Optional) Whether automatic backups are replicated.
* `remote_disaster_recovery_type` - (Required) Remote disaster recovery type.
* `source_autonomous_database_arn` - (Required) ARN of the source Autonomous Database.

#### `database_clone` Block

* `clone_type` - (Required) Clone type.
* `source_autonomous_database_id` - (Required) ID of the source Autonomous Database.

#### `point_in_time_restore` Block

* `clone_table_space_list` - (Optional) List of tablespace IDs to clone.
* `clone_type` - (Required) Clone type.
* `source_autonomous_database_id` - (Required) ID of the source Autonomous Database.
* `timestamp` - (Optional) RFC3339 timestamp to which the database is restored.
* `use_latest_available_backup_timestamp` - (Optional) Whether to use the latest available backup timestamp.

#### `restore_from_backup` Block

* `autonomous_database_backup_id` - (Required) ID of the Autonomous Database backup.
* `clone_table_space_list` - (Optional) List of tablespace IDs to clone.
* `clone_type` - (Required) Clone type.

### `transportable_tablespace` Block

At most one block can be configured. Changing this block creates a new resource.

* `tts_bundle_url` - (Optional) URL of the transportable tablespace bundle.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `actual_used_data_storage_size_in_tbs` - Actual data storage currently in use, in TB.
* `allocated_storage_size_in_tbs` - Storage currently allocated, in TB.
* `arn` - ARN of the Autonomous Database.
* `availability_zone` - Availability Zone of the database.
* `availability_zone_id` - Availability Zone ID of the database.
* `available_upgrade_versions` - Oracle Database versions available for upgrade.
* `compute_model` - Compute model, either `ECPU` or `OCPU`.
* `created_at` - Creation date and time.
* `database_type` - Autonomous Database type.
* `id` - Unique Autonomous Database identifier. This is the Terraform resource ID.
* `oci_resource_anchor_name` - OCI resource anchor name.
* `oci_url` - OCI console URL.
* `ocid` - Oracle Cloud Identifier.
* `odb_network_arn` - ARN of the associated ODB network.
* `percent_progress` - Progress of the current operation.
* `private_endpoint` - Private endpoint hostname.
* `service_console_url` - Oracle service console URL.
* `source_id` - ID of the source database or backup.
* `sql_web_developer_url` - Oracle SQL Developer Web URL.
* `status` - Current database lifecycle status.
* `status_reason` - Additional lifecycle status information.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

### `resource_pool_summary` Block

The `resource_pool_summary` block exports the following attributes in addition to the arguments above:

* `available_compute_capacity` - Available compute capacity.
* `available_storage_capacity_in_tbs` - Available storage capacity in TB.
* `total_compute_capacity` - Total compute capacity.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `24h`)
* `update` - (Default `24h`)
* `delete` - (Default `24h`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_odb_autonomous_database.example
  identity = {
    id = "adb-example123"
  }
}
```

### Identity Schema

#### Required

* `id` (String) Unique Autonomous Database identifier.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) with the Autonomous Database ID. For example:

```terraform
import {
  to = aws_odb_autonomous_database.example
  id = "adb-example123"
}
```

Using `terraform import`, import an Autonomous Database using its ID. For example:

```console
% terraform import aws_odb_autonomous_database.example adb-example123
```

AWS does not return the ADMIN password or the creation-only `source`, `source_configuration`, and `transportable_tablespace` values. These values are absent from imported state. Adding creation-only values to configuration after import records them in state without replacing the database or applying them to AWS. Once recorded, changing or removing these values requires replacement. Configuring `admin_password` or `admin_password_wo` can still update the password, so review the plan after import and configure a password only when setting or rotating it.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `odb:GetAutonomousDatabase`
- `odb:ListTagsForResource`

### Write (`apply`)

- `odb:CreateAutonomousDatabase`
- `odb:DeleteAutonomousDatabase`
- `odb:GetAutonomousDatabase`
- `odb:ListTagsForResource`
- `odb:TagResource`
- `odb:UntagResource`
- `odb:UpdateAutonomousDatabase`
