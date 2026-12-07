---
subcategory: "Location"
layout: "aws"
page_title: "AWS: aws_location_tracker"
description: |-
    Provides a Location Service Tracker.
---

# Resource: aws_location_tracker

Provides a Location Service Tracker.

## Example Usage

```terraform
resource "aws_location_tracker" "example" {
  tracker_name = "example"
}
```

## Argument Reference

The following arguments are required:

* `tracker_name` - (Required) Name of the tracker resource.

The following arguments are optional:

* `description` - (Optional) Optional description for the tracker resource.
* `kms_key_id` - (Optional) Key identifier for an AWS KMS customer managed key assigned to the Amazon Location resource.
* `position_filtering` - (Optional) Position filtering method of the tracker resource. Valid values: `TimeBased`, `DistanceBased`, `AccuracyBased`. Default: `TimeBased`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value tags for the tracker. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `create_time` - Timestamp for when the tracker resource was created in ISO 8601 format.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `tracker_arn` - ARN for the tracker resource. Used when you need to specify a resource across all AWS.
* `update_time` - Timestamp for when the tracker resource was last updated in ISO 8601 format.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_location_tracker` resources using the tracker name. For example:

```terraform
import {
  to = aws_location_tracker.example
  id = "example"
}
```

Using `terraform import`, import `aws_location_tracker` resources using the tracker name. For example:

```console
% terraform import aws_location_tracker.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `geo:DescribeTracker`
- `geo:ListTagsForResource`

### Write (`apply`)

- `geo:CreateTracker`
- `geo:DeleteTracker`
- `geo:DescribeTracker`
- `geo:ListTagsForResource`
- `geo:TagResource`
- `geo:UntagResource`
- `geo:UpdateTracker`
