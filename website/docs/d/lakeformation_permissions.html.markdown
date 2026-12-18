---
subcategory: "Lake Formation"
layout: "aws"
page_title: "AWS: aws_lakeformation_permissions"
description: |-
    Get permissions for a principal to access metadata in the Data Catalog and data organized in underlying data storage such as Amazon S3.
---

# Data Source: aws_lakeformation_permissions

Get permissions for a principal to access metadata in the Data Catalog and data organized in underlying data storage such as Amazon S3. Permissions are granted to a principal, in a Data Catalog, relative to a Lake Formation resource, which includes the Data Catalog, databases, tables, LF-tags, and LF-tag policies. For more information, see [Security and Access Control to Metadata and Data in Lake Formation](https://docs.aws.amazon.com/lake-formation/latest/dg/security-data-access.html).

~> **NOTE:** This data source deals with explicitly granted permissions. Lake Formation grants implicit permissions to data lake administrators, database creators, and table creators. For more information, see [Implicit Lake Formation Permissions](https://docs.aws.amazon.com/lake-formation/latest/dg/implicit-permissions.html).

## Example Usage

### Permissions For A Lake Formation S3 Resource

```terraform
data "aws_lakeformation_permissions" "test" {
  principal = aws_iam_role.workflow_role.arn

  data_location {
    arn = aws_lakeformation_resource.test.arn
  }
}
```

### Permissions For A Glue Catalog Database

```terraform
data "aws_lakeformation_permissions" "test" {
  principal = aws_iam_role.workflow_role.arn

  database {
    name       = aws_glue_catalog_database.test.name
    catalog_id = "110376042874"
  }
}
```

### Permissions For Tag-Based Access Control

```terraform
data "aws_lakeformation_permissions" "test" {
  principal = aws_iam_role.workflow_role.arn
  lf_tag_policy {
    resource_type = "DATABASE"
    expression {
      key    = "Team"
      values = ["Sales"]
    }
    expression {
      key    = "Environment"
      values = ["Dev", "Production"]
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `principal` - (Required) Principal to be granted the permissions on the resource. Supported principals are IAM users or IAM roles.

~> **NOTE:** One of `catalog_resource`, `data_cells_filter`, `data_location`, `database`, `lf_tag`, `lf_tag_policy`, `table`, or `table_with_columns` must be specified.

The following arguments are optional:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, the account ID. The Data Catalog is the persistent metadata store. It contains database definitions, table definitions, and other control information to manage your Lake Formation environment.
* `catalog_resource` - (Optional) Whether the permissions are to be granted for the Data Catalog. Defaults to `false`.
* `data_cells_filter` - (Optional) Configuration block for a data cells filter resource. Detailed below.
* `data_location` - (Optional) Configuration block for a data location resource. Detailed below.
* `database` - (Optional) Configuration block for a database resource. Detailed below.
* `lf_tag` - (Optional) Configuration block for an LF-tag resource. Detailed below.
* `lf_tag_policy` - (Optional) Configuration block for an LF-tag policy resource. Detailed below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `table` - (Optional) Configuration block for a table resource. Detailed below.
* `table_with_columns` - (Optional) Configuration block for a table with columns resource. Detailed below.

### `data_cells_filter` Block

* `database_name` - (Required) Name of the database.
* `name` - (Required) Name of the data cells filter.
* `table_catalog_id` - (Required) ID of the Data Catalog.
* `table_name` - (Required) Name of the table.

### `data_location` Block

* `arn` - (Required) ARN that uniquely identifies the data location resource.
* `catalog_id` - (Optional) Identifier for the Data Catalog where the location is registered with Lake Formation. By default, it is the account ID of the caller.

### `database` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `name` - (Required) Name of the database resource. Unique to the Data Catalog.

### `lf_tag` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `key` - (Required) Key-name for the tag.
* `values` - (Required) List of possible values an attribute can take.

### `lf_tag_policy` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `expression` - (Required) List of tag conditions that apply to the resource's tag policy. Configuration block for tag conditions that apply to the policy. See [`expression` Block](#expression-block) below.
* `resource_type` - (Required) Resource type for which the tag policy applies. Valid values are `DATABASE` and `TABLE`.

#### `expression` Block

* `key` - (Required) Key-name of an LF-Tag.
* `values` - (Required) List of possible values of an LF-Tag.

### `table` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `database_name` - (Required) Name of the database for the table. Unique to a Data Catalog.
* `name` - (Optional) Name of the table. At least one of `name` or `wildcard` is required.
* `wildcard` - (Optional) Whether to use a wildcard representing every table under a database. At least one of `name` or `wildcard` is required. Defaults to `false`.

### `table_with_columns` Block

* `catalog_id` - (Optional) Identifier for the Data Catalog. By default, it is the account ID of the caller.
* `column_names` - (Optional) Set of column names for the table. At least one of `column_names` or `excluded_column_names` is required.
* `database_name` - (Required) Name of the database for the table with columns resource. Unique to the Data Catalog.
* `excluded_column_names` - (Optional) Set of column names for the table to exclude. At least one of `column_names` or `excluded_column_names` is required.
* `name` - (Required) Name of the table resource.
* `wildcard` - (Optional) Whether to use a wildcard representing every column under the table.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `permissions` - List of permissions granted to the principal. For details on permissions, see [Lake Formation Permissions Reference](https://docs.aws.amazon.com/lake-formation/latest/dg/lf-permissions-reference.html).
* `permissions_with_grant_option` - Subset of `permissions` which the principal can pass.
