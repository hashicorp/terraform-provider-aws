---
subcategory: "Elemental MediaStore"
layout: "aws"
page_title: "AWS: aws_media_store_container"
description: |-
  Provides a MediaStore Container.
---

# Resource: aws_media_store_container

Provides a MediaStore Container.

!> **WARNING:** _This resource is deprecated and will be removed in a future version._ AWS has [announced](https://aws.amazon.com/blogs/media/support-for-aws-elemental-mediastore-ending-soon/) the discontinuation of AWS Elemental MediaStore, effective **November 13, 2025**. Users should begin transitioning to alternative solutions as soon as possible. For **simple live streaming workflows**, AWS recommends migrating to **Amazon S3**. For **advanced use cases** that require features such as packaging, DRM, or cross-region redundancy, consider using **AWS Elemental MediaPackage**.

## Example Usage

```terraform
resource "aws_media_store_container" "example" {
  name = "example"
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name of the container. Must contain alphanumeric characters or underscores.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the container.
* `endpoint` - DNS endpoint of the container.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import MediaStore Container using the MediaStore Container Name. For example:

```terraform
import {
  to = aws_media_store_container.example
  id = "example"
}
```

Using `terraform import`, import MediaStore Container using the MediaStore Container Name. For example:

```console
% terraform import aws_media_store_container.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `mediastore:DescribeContainer`
- `mediastore:ListTagsForResource`

### Write (`apply`)

- `mediastore:CreateContainer`
- `mediastore:DeleteContainer`
- `mediastore:DescribeContainer`
- `mediastore:ListTagsForResource`
- `mediastore:TagResource`
- `mediastore:UntagResource`
