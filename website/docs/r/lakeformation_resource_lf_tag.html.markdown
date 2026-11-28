---
subcategory: "Lake Formation"
layout: "aws"
page_title: "AWS: aws_lakeformation_resource_lf_tag"
description: |-
  Terraform resource for managing an AWS Lake Formation Resource LF Tag.
---
# Resource: aws_lakeformation_resource_lf_tag

Terraform resource for managing an AWS Lake Formation Resource LF Tag.

## Example Usage

### Basic Usage

```terraform
resource "aws_lakeformation_resource_lf_tag" "example" {
  database {
    name = aws_glue_catalog_database.example.name
  }

  lf_tag {
    key   = aws_lakeformation_lf_tag.example.key
    value = "stowe"
  }
}
```

## Argument Reference

The following arguments are required:

* `lf_tag` - (Required) Set of LF-tags to attach to the resource. See [`lf_tag` Block](#lf_tag-block) for more details.

The following arguments are optional:

* `account` - (Optional) AWS account ID where this resource will be managed. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, the account ID. The Data Catalog is the persistent metadata store. It contains database definitions, table definitions, and other control information to manage your Lake Formation environment.
* `database` - (Optional) Configuration block for a database resource. Exactly one of `database`, `table`, or `table_with_columns` is required. See [`database` Block](#database-block) for more details.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `table` - (Optional) Configuration block for a table resource. Exactly one of `database`, `table`, or `table_with_columns` is required. See [`table` Block](#table-block) for more details.
* `table_with_columns` - (Optional) Configuration block for a table with columns resource. Exactly one of `database`, `table`, or `table_with_columns` is required. See [`table_with_columns` Block](#table_with_columns-block) for more details.

### `lf_tag` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `key` - (Required) Key name for an existing LF-tag.
* `value` - (Required) Value from the possible values for the LF-tag.

### `database` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `name` - (Required) Name of the database resource. Unique to the Data Catalog.

### `table` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `database_name` - (Required) Name of the database for the table. Unique to a Data Catalog.
* `name` - (Optional) Name of the table. At least one of `name` or `wildcard` is required.
* `wildcard` - (Optional) Whether to use a wildcard representing every table under a database. At least one of `name` or `wildcard` is required. Defaults to `false`.

### `table_with_columns` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `column_names` - (Optional) Set of column names for the table. At least one of `column_names` or `column_wildcard` is required.
* `column_wildcard` - (Optional) Option to add column wildcard. At least one of `column_names` or `column_wildcard` is required. See [`column_wildcard` Block](#column_wildcard-block) for more details.
* `database_name` - (Required) Name of the database for the table with columns resource. Unique to the Data Catalog.
* `name` - (Required) Name of the table resource.

### `column_wildcard` Block

* `excluded_column_names` - (Optional) Set of column names for the table to exclude. If `excluded_column_names` is included, `wildcard` must be set to `true` to avoid Terraform reporting a difference.

## Attribute Reference

This resource exports no additional attributes.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `20m`)
* `delete` - (Default `20m`)

## Import

You cannot import this resource.
