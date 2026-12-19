---
subcategory: "Redshift Serverless"
layout: "aws"
page_title: "AWS: aws_redshiftserverless_express_configuration"
description: |-
  Manages the Amazon Redshift Serverless with express configuration for an AWS account and Region.
---

# Resource: aws_redshiftserverless_express_configuration

Manages the Amazon Redshift Serverless with express configuration for an AWS account and Region.

~> **Note:** There is one express configuration per AWS account and Region (`express-default`); it can't be created or deleted. The first use in a Region activates it, `terraform apply` configures it, and `terraform destroy` resets it to service defaults rather than removing it.

~> **Note:** This resource does not support tags. Use the Amazon Redshift Serverless `TagResource`, `UntagResource`, and `ListTagsForResource` API operations to manage tags on the express configuration.

## Example Usage

### Basic Usage

```terraform
resource "aws_redshiftserverless_express_configuration" "example" {
  max_capacity = 128

  config_parameter {
    parameter_key   = "max_query_execution_time"
    parameter_value = "7200"
  }
}
```

### With CloudWatch Log Exports

```terraform
resource "aws_redshiftserverless_express_configuration" "example" {
  logging_configuration {
    log_exports = ["useractivitylog", "connectionlog"]
  }
}
```

### With Amazon S3 Tables System-Table Publishing

```terraform
resource "aws_redshiftserverless_express_configuration" "example" {
  logging_configuration {
    log_destination_type = "s3table"
    s3_table_action      = "Enable"
    s3_table_names       = ["all"]
    s3_table_granularity = "workgroup"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `config_parameter` - (Optional) Advanced database configuration parameters. See [`config_parameter` Block](#config_parameter-block) below.
* `logging_configuration` - (Optional) Logging configuration covering Amazon CloudWatch audit log exports or Amazon S3 Tables system-table publishing. See [`logging_configuration` Block](#logging_configuration-block) below.
* `max_capacity` - (Optional) Maximum capacity that Amazon Redshift Serverless with express configuration uses to serve queries, in Redshift Processing Units (RPUs). Valid values are `64`–`1024`, in multiples of `8`. To remove a previously set maximum capacity, specify `-1`. Without a maximum capacity, capacity scales up to 512 RPUs.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

### `config_parameter` Block

* `parameter_key` - (Required) Key of the parameter. Options include `datestyle`, `enable_case_sensitive_identifier`, `enable_large_strings_opt_in`, `enable_user_activity_logging`, `query_group`, `search_path`, `use_fips_ssl`, and the query monitoring metrics `max_io_skew`, `max_join_row_count`, `max_nested_loop_join_row_count`, `max_query_blocks_read`, `max_query_execution_time`, `max_query_queue_time`, `max_query_temp_blocks_to_disk`, `max_return_row_count`, and `max_scan_row_count`.
* `parameter_value` - (Required) Value of the parameter.

### `logging_configuration` Block

* `log_destination_type` - (Optional) Destination type for log publishing. Valid values are `cloudwatch` (the default; exports audit logs to Amazon CloudWatch) and `s3table` (publishes system tables to Amazon S3 Tables).
* `log_exports` - (Optional) Types of logs exported to Amazon CloudWatch. Valid values are `useractivitylog`, `userlog`, and `connectionlog`. The list sent replaces the current list; an empty list stops all exports. Required when logDestinationType is `cloudwatch` or omitted. Can't be specified when logDestinationType is `s3table`.
* `s3_table_action` - (Optional) Whether to enable or disable S3 Tables publishing. Valid values are `Enable` and `Disable` (case-sensitive). Defaults to `Enable`. Only valid when `log_destination_type` is `s3table`.
* `s3_table_granularity` - (Optional) Scope for S3 Tables destination. Valid values are `workgroup` (scopes published tables to the express configuration; the default) and `account` (scopes them to the AWS account); values are case-sensitive. Only valid when `log_destination_type` is `s3table`.
* `s3_table_kms_key_id` - (Optional) KMS key used to encrypt the published S3 Tables data. When omitted, the data is encrypted with Amazon S3 managed keys (SSE-S3). Only valid when `log_destination_type` is `s3table`.
* `s3_table_names` - (Optional) System tables to publish (on enable) or stop publishing (on disable). Each value is a lowercase system table view name beginning with `sys_`, or the keyword `all`, and must be 1–128 characters; the list can contain up to 256 names. Omit the field, pass an empty list, or specify `all` to select every current and future system table. Only valid when `log_destination_type` is `s3table`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the default endpoint.
* `db_name` - Name of the database. The value is always `dev`.
* `endpoint` - Service-managed regional endpoint that you run queries against. See [`endpoint` Block](#endpoint-block) below.
* `id` - (**Deprecated**, use `region` instead) Region where the express configuration is managed.
* `logging_configuration.s3_table_publish_status` - Current status of S3 Tables publishing, present only when it is configured. See [`s3_table_publish_status` Block](#s3_table_publish_status-block) below.
* `workgroup_name` - Name of the default endpoint. The value is always `express-default`.

### `endpoint` Block

* `address` - DNS address of the endpoint.
* `port` - Port the endpoint listens on. The value is always `5439`.

### `s3_table_publish_status` Block

* `enabled_all` - `true` when every current and future system table is published, rather than an explicit list.
* `last_ingestion_times` - Map of system table name to the last ingestion time (ISO 8601). A table that has not yet been ingested is absent from the map. Use it to judge data freshness.
* `s3_table_namespace` - Identifier of the namespace in the S3 table bucket that holds the published tables.
* `s3_tables` - System tables currently being published.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `delete` - (Default `10m`)
* `update` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_redshiftserverless_express_configuration.example
  identity = {
    region = "us-west-2"
  }
}

resource "aws_redshiftserverless_express_configuration" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the express configuration using the `region`. For example:

```terraform
import {
  to = aws_redshiftserverless_express_configuration.example
  id = "us-west-2"
}
```

Using `terraform import`, import the express configuration using the `region`. For example:

```console
% terraform import aws_redshiftserverless_express_configuration.example us-west-2
```
