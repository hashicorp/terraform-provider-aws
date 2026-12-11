---
subcategory: "Glue"
layout: "aws"
page_title: "AWS: aws_glue_registry"
description: |-
  Provides a Glue Registry resource.
---

# Resource: aws_glue_registry

Provides a Glue Registry resource.

## Example Usage

```terraform
resource "aws_glue_registry" "example" {
  registry_name = "example"
}
```

## Argument Reference

This resource supports the following arguments:

* `description` - (Optional) Description of the registry.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `registry_name` - (Required) Name of the registry.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of Glue Registry.
* `id` - ARN of Glue Registry.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_glue_registry.example
  identity = {
    "arn" = "arn:aws:glue:us-west-2:123456789012:registry/example"
  }
}

resource "aws_glue_registry" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Glue registry.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Glue Registries using `arn`. For example:

```terraform
import {
  to = aws_glue_registry.example
  id = "arn:aws:glue:us-west-2:123456789012:registry/example"
}
```

Using `terraform import`, import Glue Registries using `arn`. For example:

```console
% terraform import aws_glue_registry.example arn:aws:glue:us-west-2:123456789012:registry/example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `glue:GetRegistry`
- `glue:GetTags`

### Write (`apply`)

- `glue:CreateRegistry`
- `glue:DeleteRegistry`
- `glue:GetRegistry`
- `glue:GetTags`
- `glue:TagResource`
- `glue:UntagResource`
- `glue:UpdateRegistry`
