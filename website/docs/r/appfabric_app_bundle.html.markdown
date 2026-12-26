---
subcategory: "AppFabric"
layout: "aws"
page_title: "AWS: aws_appfabric_app_bundle"
description: |-
  Terraform resource for managing an AWS AppFabric AppBundle.
---

# Resource: aws_appfabric_app_bundle

Terraform resource for managing an AWS AppFabric AppBundle.

## Example Usage

### Basic Usage

```terraform
resource "aws_appfabric_app_bundle" "example" {
  customer_managed_key_arn = awms_kms_key.example.arn
  tags = {
    Environment = "test"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `customer_managed_key_arn` - (Optional) ARN of the KMS key to use to encrypt the application data. If this is not specified, an AWS owned key is used for encryption.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the AppBundle.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_appfabric_app_bundle.example
  identity = {
    "arn" = "arn:aws:appfabric:us-east-1:123456789012:appbundle/a1b2c3d4-5678-90ab-cdef-EXAMPLE11111"
  }
}

resource "aws_appfabric_app_bundle" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the AppFabric app bundle.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import AppFabric AppBundle using the `arn`. For example:

```terraform
import {
  to = aws_appfabric_app_bundle.example
  id = "arn:aws:appfabric:[region]:[account]:appbundle/ee5587b4-5765-4288-a202-xxxxxxxxxx"
}
```

Using `terraform import`, import AppFabric AppBundle using the `arn`. For example:

```console
% terraform import aws_appfabric_app_bundle.example arn:aws:appfabric:[region]:[account]:appbundle/ee5587b4-5765-4288-a202-xxxxxxxxxx
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `appfabric:GetAppBundle`
- `appfabric:ListTagsForResource`

### Write (`apply`)

- `appfabric:CreateAppBundle`
- `appfabric:DeleteAppBundle`
- `appfabric:GetAppBundle`
- `appfabric:ListTagsForResource`
- `appfabric:TagResource`
- `appfabric:UntagResource`
