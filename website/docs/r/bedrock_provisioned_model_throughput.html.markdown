---
subcategory: "Bedrock"
layout: "aws"
page_title: "AWS: aws_bedrock_provisioned_model_throughput"
description: |-
  Manages Provisioned Throughput for an Amazon Bedrock model.
---

# Resource: aws_bedrock_provisioned_model_throughput

Manages [Provisioned Throughput](https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html) for an Amazon Bedrock model.

## Example Usage

```terraform
resource "aws_bedrock_provisioned_model_throughput" "example" {
  provisioned_model_name = "example-model"
  model_arn              = "arn:aws:bedrock:us-east-1::foundation-model/anthropic.claude-v2"
  commitment_duration    = "SixMonths"
  model_units            = 1
}
```

## Argument Reference

This resource supports the following arguments:

* `commitment_duration` - (Optional) Commitment duration requested for the Provisioned Throughput. For custom models, you can purchase on-demand Provisioned Throughput by omitting this argument. Valid values: `OneMonth`, `SixMonths`.
* `model_arn` - (Required) ARN of the model to associate with this Provisioned Throughput.
* `model_units` - (Required) Number of model units to allocate. A model unit delivers a specific throughput level for the specified model.
* `provisioned_model_name` - (Required) Unique name for this Provisioned Throughput.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `provisioned_model_arn` - ARN of the Provisioned Throughput.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_bedrock_provisioned_model_throughput.example
  identity = {
    "provisioned_model_arn" = "arn:aws:bedrock:us-west-2:123456789012:provisioned-model/a1b2c3d4567890ab"
  }
}

resource "aws_bedrock_provisioned_model_throughput" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `provisioned_model_arn` (String) ARN of the Bedrock provisioned model throughput.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Provisioned Throughput using the `provisioned_model_arn`. For example:

```terraform
import {
  to = aws_bedrock_provisioned_model_throughput.example
  id = "arn:aws:bedrock:us-west-2:123456789012:provisioned-model/1y5n57gh5y2e"
}
```

Using `terraform import`, import Provisioned Throughput using the `provisioned_model_arn`. For example:

```console
% terraform import aws_bedrock_provisioned_model_throughput.example arn:aws:bedrock:us-west-2:123456789012:provisioned-model/1y5n57gh5y2e
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `bedrock:CallWithBearerToken`
- `bedrock:GetProvisionedModelThroughput`
- `bedrock:ListTagsForResource`

### Write (`apply`)

- `bedrock:CallWithBearerToken`
- `bedrock:CreateProvisionedModelThroughput`
- `bedrock:DeleteProvisionedModelThroughput`
- `bedrock:GetProvisionedModelThroughput`
- `bedrock:ListTagsForResource`
- `bedrock:TagResource`
- `bedrock:UntagResource`
