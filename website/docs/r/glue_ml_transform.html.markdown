---
subcategory: "Glue"
layout: "aws"
page_title: "AWS: aws_glue_ml_transform"
description: |-
  Provides a Glue ML Transform resource.
---

# Resource: aws_glue_ml_transform

Provides a Glue ML Transform resource.

## Example Usage

```terraform
resource "aws_glue_ml_transform" "test" {
  name     = "example"
  role_arn = aws_iam_role.test.arn

  input_record_tables {
    database_name = aws_glue_catalog_table.test.database_name
    table_name    = aws_glue_catalog_table.test.name
  }

  parameters {
    transform_type = "FIND_MATCHES"

    find_matches_parameters {
      primary_key_column_name = "my_column_1"
    }
  }

  depends_on = [aws_iam_role_policy_attachment.test]
}

resource "aws_glue_catalog_database" "test" {
  name = "example"
}

resource "aws_glue_catalog_table" "test" {
  name               = "example"
  database_name      = aws_glue_catalog_database.test.name
  owner              = "my_owner"
  retention          = 1
  table_type         = "VIRTUAL_VIEW"
  view_expanded_text = "view_expanded_text_1"
  view_original_text = "view_original_text_1"

  storage_descriptor {
    bucket_columns            = ["bucket_column_1"]
    compressed                = false
    input_format              = "SequenceFileInputFormat"
    location                  = "my_location"
    number_of_buckets         = 1
    output_format             = "SequenceFileInputFormat"
    stored_as_sub_directories = false

    parameters = {
      param1 = "param1_val"
    }

    columns {
      name    = "my_column_1"
      type    = "int"
      comment = "my_column1_comment"
    }

    columns {
      name    = "my_column_2"
      type    = "string"
      comment = "my_column2_comment"
    }

    ser_de_info {
      name = "ser_de_name"

      parameters = {
        param1 = "param_val_1"
      }

      serialization_library = "org.apache.hadoop.hive.serde2.columnar.ColumnarSerDe"
    }

    sort_columns {
      column     = "my_column_1"
      sort_order = 1
    }

    skewed_info {
      skewed_column_names = [
        "my_column_1",
      ]

      skewed_column_value_location_maps = {
        my_column_1 = "my_column_1_val_loc_map"
      }

      skewed_column_values = [
        "skewed_val_1",
      ]
    }
  }

  partition_keys {
    name    = "my_column_1"
    type    = "int"
    comment = "my_column_1_comment"
  }

  partition_keys {
    name    = "my_column_2"
    type    = "string"
    comment = "my_column_2_comment"
  }

  parameters = {
    param1 = "param1_val"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `description` - (Optional) Description of the ML Transform.
* `glue_version` - (Optional) Version of glue to use, for example "1.0". For information about available versions, see the [AWS Glue Release Notes](https://docs.aws.amazon.com/glue/latest/dg/release-notes.html).
* `input_record_tables` - (Required) List of AWS Glue table definitions used by the transform. See [`input_record_tables`](#input_record_tables-block).
* `max_capacity` - (Optional) Number of AWS Glue data processing units (DPUs) that are allocated to task runs for this transform. You can allocate from `2` to `100` DPUs; the default is `10`. `max_capacity` is a mutually exclusive option with `number_of_workers` and `worker_type`.
* `max_retries` - (Optional) Maximum number of times to retry this ML Transform if it fails.
* `name` - (Required) Name you assign to this ML Transform. It must be unique in your account.
* `number_of_workers` - (Optional) Number of workers of a defined `worker_type` that are allocated when an ML Transform runs. Required with `worker_type`.
* `parameters` - (Required) Algorithmic parameters that are specific to the transform type used. Conditionally dependent on the transform type. See [`parameters`](#parameters-block).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `role_arn` - (Required) ARN of the IAM role associated with this ML Transform.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `timeout` - (Optional) ML Transform timeout in minutes. The default is 2880 minutes (48 hours).
* `worker_type` - (Optional) Type of predefined worker that is allocated when an ML Transform runs. Accepts a value of `Standard`, `G.1X`, or `G.2X`. Required with `number_of_workers`.

### `input_record_tables` Block

* `catalog_id` - (Optional) Unique identifier for the AWS Glue Data Catalog.
* `connection_name` - (Optional) Name of the connection to the AWS Glue Data Catalog.
* `database_name` - (Required) Database name in the AWS Glue Data Catalog.
* `table_name` - (Required) Table name in the AWS Glue Data Catalog.

### `parameters` Block

* `find_matches_parameters` - (Required) Parameters for the find matches algorithm. See [`find_matches_parameters`](#find_matches_parameters-block).
* `transform_type` - (Required) Type of machine learning transform. For information about the types of machine learning transforms, see [Creating Machine Learning Transforms](http://docs.aws.amazon.com/glue/latest/dg/add-job-machine-learning-transform.html).

#### `find_matches_parameters` Block

* `accuracy_cost_trade_off` - (Optional) Value that is selected when tuning your transform for a balance between accuracy and cost.
* `enforce_provided_labels` - (Optional) Value to switch on or off to force the output to match the provided labels from users.
* `precision_recall_trade_off` - (Optional) Value selected when tuning your transform for a balance between precision and recall.
* `primary_key_column_name` - (Optional) Name of a column that uniquely identifies rows in the source table.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of Glue ML Transform.
* `id` - Glue ML Transform ID.
* `label_count` - Number of labels available for this transform.
* `schema` - Object that represents the schema that this transform accepts. See [`schema`](#schema-block).
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

### `schema` Block

* `data_type` - Type of data in the column.
* `name` - Name of the column.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Glue ML Transforms using `id`. For example:

```terraform
import {
  to = aws_glue_ml_transform.example
  id = "tfm-c2cafbe83b1c575f49eaca9939220e2fcd58e2d5"
}
```

Using `terraform import`, import Glue ML Transforms using `id`. For example:

```console
% terraform import aws_glue_ml_transform.example tfm-c2cafbe83b1c575f49eaca9939220e2fcd58e2d5
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `glue:GetMLTransform`
- `glue:GetTags`

### Write (`apply`)

- `glue:CreateMLTransform`
- `glue:DeleteMLTransform`
- `glue:GetMLTransform`
- `glue:GetTags`
- `glue:TagResource`
- `glue:UntagResource`
- `glue:UpdateMLTransform`
- `iam:PassRole`
