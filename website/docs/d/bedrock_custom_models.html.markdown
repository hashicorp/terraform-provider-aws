---
subcategory: "Bedrock"
layout: "aws"
page_title: "AWS: aws_bedrock_custom_models"
description: |-
  Provides details about Amazon Bedrock custom models.
---

# Data Source: aws_bedrock_custom_models

Provides details about Amazon Bedrock custom models.

## Example Usage

```terraform
data "aws_bedrock_custom_models" "example" {}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `model_summaries` - Model summaries.
    * `creation_time` - Creation time of the model.
    * `model_arn` - ARN of the custom model.
    * `model_name` - Name of the custom model.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `bedrock:CallWithBearerToken`
- `bedrock:ListCustomModels`
