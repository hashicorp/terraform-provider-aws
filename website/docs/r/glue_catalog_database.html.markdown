---
subcategory: "Glue"
layout: "aws"
page_title: "AWS: aws_glue_catalog_database"
description: |-
  Provides a Glue Catalog Database.
---

# Resource: aws_glue_catalog_database

Provides a Glue Catalog Database Resource. You can refer to the [Glue Developer Guide](http://docs.aws.amazon.com/glue/latest/dg/populate-data-catalog.html) for a full explanation of the Glue Data Catalog functionality

## Example Usage

```terraform
resource "aws_glue_catalog_database" "example" {
  name = "MyCatalogDatabase"
}
```

### Create Table Default Permissions

```terraform
resource "aws_glue_catalog_database" "example" {
  name = "MyCatalogDatabase"

  create_table_default_permission {
    permissions = ["SELECT"]

    principal {
      data_lake_principal_identifier = "IAM_ALLOWED_PRINCIPALS"
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `catalog_id` - (Optional) ID of the Glue Catalog to create the database in. If omitted, this defaults to the AWS Account ID.
* `create_table_default_permission` - (Optional) Creates a set of default permissions on the table for principals. See [`create_table_default_permission` Block](#create_table_default_permission-block) below.
* `description` - (Optional) Description of the database.
* `federated_database` - (Optional) Configuration block that references an entity outside the AWS Glue Data Catalog. See [`federated_database` Block](#federated_database-block) below.
* `location_uri` - (Optional) Location of the database (for example, an HDFS path).
* `name` - (Required) Name of the database. The acceptable characters are lowercase letters, numbers, and the underscore character.
* `parameters` - (Optional) List of key-value pairs that define parameters and properties of the database.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `target_database` - (Optional) Configuration block for a target database for resource linking. See [`target_database` Block](#target_database-block) below.

### `federated_database` Block

* `connection_name` - (Optional) Name of the connection to the external metastore.
* `identifier` - (Optional) Unique identifier for the federated database.

### `target_database` Block

* `catalog_id` - (Required) ID of the Data Catalog in which the database resides.
* `database_name` - (Required) Name of the catalog database.
* `region` - (Optional) Region of the target database.

### `create_table_default_permission` Block

* `permissions` - (Optional) Permissions that are granted to the principal.
* `principal` - (Optional) Principal who is granted permissions.. See [`principal` Block](#principal-block) below.

#### `principal` Block

* `data_lake_principal_identifier` - (Optional) Identifier for the Lake Formation principal.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Glue Catalog Database.
* `id` - Catalog ID and name of the database.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Glue Catalog Databases using the `catalog_id:name`. If you have not set a Catalog ID specify the AWS Account ID that the database is in. For example:

```terraform
import {
  to = aws_glue_catalog_database.database
  id = "123456789012:my_database"
}
```

Using `terraform import`, import Glue Catalog Databases using the `catalog_id:name`. If you have not set a Catalog ID specify the AWS Account ID that the database is in. For example:

```console
% terraform import aws_glue_catalog_database.database 123456789012:my_database
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `glue:GetDatabase`
- `glue:GetTags`

### Write (`apply`)

- `glue:CreateDatabase`
- `glue:DeleteDatabase`
- `glue:GetDatabase`
- `glue:GetTags`
- `glue:PassConnection`
- `glue:TagResource`
- `glue:UntagResource`
- `glue:UpdateDatabase`
