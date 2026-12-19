---
subcategory: "OpenSearch Ingestion (OSIS)"
layout: "aws"
page_title: "AWS: aws_osis_pipeline"
description: |-
  Terraform resource for managing an AWS OpenSearch Ingestion Pipeline.
---

# Resource: aws_osis_pipeline

Terraform resource for managing an AWS OpenSearch Ingestion Pipeline.

## Example Usage

### Basic Usage

```terraform
resource "aws_osis_pipeline" "example" {
  pipeline_name               = "example"
  pipeline_configuration_body = <<-EOT
            version: "2"
            example-pipeline:
              source:
                http:
                  path: "/example"
              sink:
                - s3:
                    aws:
                      sts_role_arn: "${aws_iam_role.example.arn}"
                      region: "${data.aws_region.current.region}"
                    bucket: "example"
                    threshold:
                      event_collect_timeout: "60s"
                    codec:
                      ndjson:
        EOT
  max_units                   = 1
  min_units                   = 1
}

data "aws_region" "current" {}

resource "aws_iam_role" "example" {
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Sid    = ""
        Principal = {
          Service = "osis-pipelines.amazonaws.com"
        }
      },
    ]
  })
}
```

### Using file function

```terraform
resource "aws_osis_pipeline" "example" {
  pipeline_name               = "example"
  pipeline_configuration_body = file("example.yaml")
  max_units                   = 1
  min_units                   = 1
}
```

## Argument Reference

The following arguments are required:

* `max_units` - (Required) Maximum pipeline capacity, in Ingestion Compute Units (ICUs).
* `min_units` - (Required) Minimum pipeline capacity, in Ingestion Compute Units (ICUs).
* `pipeline_configuration_body` - (Required) Pipeline configuration in YAML format. This argument accepts the pipeline configuration as a string or within a `.yaml` file. If you provide the configuration as a string, each new line must be escaped with `\n`.
* `pipeline_name` - (Required) Name of the pipeline. Pipeline names are unique across the pipelines owned by an account within an AWS Region.

The following arguments are optional:

* `buffer_options` - (Optional) Key-value pairs to configure persistent buffering for the pipeline. See [`buffer_options`](#buffer_options-block) below.
* `encryption_at_rest_options` - (Optional) Key-value pairs to configure encryption for data that is written to a persistent buffer. See [`encryption_at_rest_options`](#encryption_at_rest_options-block) below.
* `log_publishing_options` - (Optional) Key-value pairs to configure log publishing. See [`log_publishing_options`](#log_publishing_options-block) below.
* `pipeline_role_arn` - (Optional) ARN of the IAM role that grants the pipeline permission to access AWS resources.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the pipeline. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc_options` - (Optional) Container for the values required to configure VPC access for the pipeline. If you don't specify these values, OpenSearch Ingestion creates the pipeline with a public endpoint. See [`vpc_options`](#vpc_options-block) below.

### `buffer_options` Block

* `persistent_buffer_enabled` - (Required) Whether persistent buffering should be enabled.

### `encryption_at_rest_options` Block

* `kms_key_arn` - (Required) ARN of the KMS key used to encrypt data-at-rest in OpenSearch Ingestion. By default, data is encrypted using an AWS owned key.

### `log_publishing_options` Block

* `cloudwatch_log_destination` - (Optional) Destination for OpenSearch Ingestion logs sent to Amazon CloudWatch Logs. This parameter is required if IsLoggingEnabled is set to true. See [`cloudwatch_log_destination`](#cloudwatch_log_destination-block) below.
* `is_logging_enabled` - (Optional) Whether logs should be published.

### `cloudwatch_log_destination` Block

* `log_group` - (Required) Name of the CloudWatch Logs group to send pipeline logs to. You can specify an existing log group or create a new one. For example, /aws/OpenSearchService/IngestionService/my-pipeline.

### `vpc_options` Block

* `security_group_ids` - (Optional) List of security groups associated with the VPC endpoint.
* `subnet_ids` - (Required) List of subnet IDs associated with the VPC endpoint.
* `vpc_endpoint_management` - (Optional) Whether you or Amazon OpenSearch Ingestion service create and manage the VPC endpoint configured for the pipeline. Valid values are `CUSTOMER` or `SERVICE`

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (**Deprecated**) Name of the pipeline.
* `ingest_endpoint_urls` - List of ingestion endpoints for the pipeline, which you can send data to.
* `pipeline_arn` - ARN of the pipeline.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `45m`)
* `update` - (Default `45m`)
* `delete` - (Default `45m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_osis_pipeline.example
  identity = {
    name = "example"
  }
}

resource "aws_osis_pipeline" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `name` (String) Name of the pipeline.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import OpenSearch Ingestion Pipeline using the `pipeline_name`. For example:

```terraform
import {
  to = aws_osis_pipeline.example
  id = "example"
}
```

Using `terraform import`, import OpenSearch Ingestion Pipeline using the `pipeline_name`. For example:

```console
% terraform import aws_osis_pipeline.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `osis:GetPipeline`
- `osis:ListTagsForResource`

### Write (`apply`)

- `iam:PassRole`
- `osis:CreatePipeline`
- `osis:DeletePipeline`
- `osis:GetPipeline`
- `osis:ListTagsForResource`
- `osis:TagResource`
- `osis:UntagResource`
- `osis:UpdatePipeline`
