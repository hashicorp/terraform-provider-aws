---
subcategory: "Mainframe Modernization"
layout: "aws"
page_title: "AWS: aws_m2_application"
description: |-
  Terraform resource for managing an AWS Mainframe Modernization Application.
---
# Resource: aws_m2_application

Terraform resource for managing an [AWS Mainframe Modernization Application](https://docs.aws.amazon.com/m2/latest/userguide/applications-m2.html).

## Example Usage

### Basic Usage

```terraform
resource "aws_m2_application" "example" {
  name        = "Example"
  engine_type = "bluage"
  definition {
    content = <<EOF
{
  "definition": {
    "listeners": [
      {
        "port": 8196,
        "type": "http"
      }
    ],
    "ba-application": {
      "app-location": "${s3-source}/PlanetsDemo-v1.zip"
    }
  },
  "source-locations": [
    {
      "source-id": "s3-source",
      "source-type": "s3",
      "properties": {
        "s3-bucket": "example-bucket",
        "s3-key-prefix": "v1"
      }
    }
  ],
  "template-version": "2.0"
}

EOF
  }
}
```

## Argument Reference

The following arguments are required:

* `engine_type` - (Required) Engine type must be `microfocus | bluage`.
* `name` - (Required) Unique identifier of the application.

The following arguments are optional:

* `definition` - (Optional) Application definition for this application. You can specify either inline JSON or an S3 bucket location.
* `description` - (Optional) Description of the application.
* `kms_key_id` - (Optional) KMS Key to use for the Application.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `role_arn` - (Optional) ARN of role for application to use to access AWS resources.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `definition` Block

This argument is processed in [attribute-as-blocks mode](https://www.terraform.io/docs/configuration/attr-as-blocks.html).

The following arguments are optional:

* `content` - (Optional) JSON application definition. Either this or `s3_location` must be specified.
* `s3_location` - (Optional) Location of the application definition in S3. Either this or `content` must be specified.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `application_id` - ID of the Application.
* `arn` - ARN of the Application.
* `current_version` - Current version of the application deployed.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Mainframe Modernization Application using the `01234567890abcdef012345678`. For example:

```terraform
import {
  to = aws_m2_application.example
  id = "01234567890abcdef012345678"
}
```

Using `terraform import`, import Mainframe Modernization Application using the `01234567890abcdef012345678`. For example:

```console
% terraform import aws_m2_application.example 01234567890abcdef012345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `m2:GetApplication`
- `m2:GetApplicationVersion`
- `m2:ListTagsForResource`

### Write (`apply`)

- `iam:PassRole`
- `m2:CreateApplication`
- `m2:DeleteApplication`
- `m2:GetApplication`
- `m2:GetApplicationVersion`
- `m2:ListTagsForResource`
- `m2:TagResource`
- `m2:UntagResource`
- `m2:UpdateApplication`
