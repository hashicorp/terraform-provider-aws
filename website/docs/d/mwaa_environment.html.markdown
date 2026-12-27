---
subcategory: "MWAA (Managed Workflows for Apache Airflow)"
layout: "aws"
page_title: "AWS: aws_mwaa_environment"
description: |-
  Provides details about an MWAA Environment.
---

# Data Source: aws_mwaa_environment

Provides details about an MWAA (Managed Workflows for Apache Airflow) Environment.

## Example Usage

### Basic Usage

```terraform
data "aws_mwaa_environment" "example" {
  name = "example"
}
```

## Argument Reference

This data source supports the following arguments:

* `name` - (Required) Name of the MWAA Environment.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `airflow_configuration_options` - Airflow configuration options set on the environment.
* `airflow_version` - Airflow version of the environment.
* `arn` - ARN of the MWAA Environment.
* `created_at` - Date and time the environment was created.
* `dag_s3_path` - Relative path to the DAG folder in the source S3 bucket.
* `database_vpc_endpoint_service` - VPC endpoint for the environment's Amazon RDS database.
* `endpoint_management` - Whether the environment's VPC endpoints are managed by the customer (`CUSTOMER`) or by AWS (`SERVICE`).
* `environment_class` - Environment class, for example `mw1.small`.
* `execution_role_arn` - ARN of the environment's execution role.
* `kms_key` - KMS key used to encrypt the environment's data.
* `last_updated` - Information about the last update of the environment. See [`last_updated` Block](#last_updated-block) for details.
* `logging_configuration` - Airflow logs sent to Amazon CloudWatch Logs. See [`logging_configuration` Block](#logging_configuration-block) for details.
* `max_webservers` - Maximum number of web servers.
* `max_workers` - Maximum number of workers.
* `min_webservers` - Minimum number of web servers.
* `min_workers` - Minimum number of workers.
* `network_configuration` - Network configuration of the environment. See [`network_configuration` Block](#network_configuration-block) for details.
* `plugins_s3_object_version` - Version of the `plugins.zip` file.
* `plugins_s3_path` - Relative path to the `plugins.zip` file in the source S3 bucket.
* `requirements_s3_object_version` - Version of the `requirements.txt` file.
* `requirements_s3_path` - Relative path to the `requirements.txt` file in the source S3 bucket.
* `schedulers` - Number of schedulers.
* `service_role_arn` - ARN of the environment's service-linked role.
* `source_bucket_arn` - ARN of the S3 bucket that stores the DAGs and supporting files.
* `startup_script_s3_object_version` - Version of the startup shell script.
* `startup_script_s3_path` - Relative path to the startup shell script in the source S3 bucket.
* `status` - Status of the environment.
* `tags` - Map of tags assigned to the environment.
* `webserver_access_mode` - Access mode of the web server.
* `webserver_url` - Web server URL of the environment.
* `webserver_vpc_endpoint_service` - VPC endpoint for the environment's web server.
* `weekly_maintenance_window_start` - Start of the weekly maintenance window, in `DAY:HH:MM` format.
* `worker_replacement_strategy` - Worker replacement strategy used in the last update.

### `last_updated` Block

* `created_at` - Date and time of the last update.
* `error` - Error that occurred during the last update, if any. See [`last_updated.error` Block](#last_updatederror-block) for details.
* `status` - Status of the last update.

### `last_updated.error` Block

* `error_code` - Error code.
* `error_message` - Error message.

### `logging_configuration` Block

* `dag_processing_logs` - DAG processing logs. See [Module Logging Blocks](#module-logging-blocks) for details.
* `scheduler_logs` - Scheduler logs. See [Module Logging Blocks](#module-logging-blocks) for details.
* `task_logs` - DAG task logs. See [Module Logging Blocks](#module-logging-blocks) for details.
* `webserver_logs` - Web server logs. See [Module Logging Blocks](#module-logging-blocks) for details.
* `worker_logs` - Worker logs. See [Module Logging Blocks](#module-logging-blocks) for details.

### Module Logging Blocks

* `cloud_watch_log_group_arn` - ARN of the CloudWatch Logs log group where the logs are published.
* `enabled` - Whether the logs are collected.
* `log_level` - Logging level.

### `network_configuration` Block

* `security_group_ids` - Security group IDs of the environment.
* `subnet_ids` - Private subnet IDs of the environment.
