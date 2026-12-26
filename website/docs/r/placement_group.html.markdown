---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_placement_group"
description: |-
  Provides an EC2 placement group.
---

# Resource: aws_placement_group

Provides an EC2 placement group. Read more about placement groups
in [AWS Docs](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html).

## Example Usage

```terraform
resource "aws_placement_group" "web" {
  name     = "hunky-dory-pg"
  strategy = "cluster"
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name of the placement group.
* `partition_count` - (Optional) Number of partitions to create in the placement group. Can only be specified when the `strategy` is set to `partition`. Must be at least `1`. (default is `2`).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `spread_level` - (Optional) How placement groups spread instances. Can only be used when the `strategy` is set to `spread`. Can be `host` or `rack`. `host` can only be used for Outpost placement groups. Defaults to `rack`.
* `strategy` - (Required) Placement strategy. Can be `cluster`, `partition` or `spread`.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the placement group.
* `id` - Name of the placement group.
* `placement_group_id` - ID of the placement group.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import placement groups using the `name`. For example:

```terraform
import {
  to = aws_placement_group.prod_pg
  id = "production-placement-group"
}
```

Using `terraform import`, import placement groups using the `name`. For example:

```console
% terraform import aws_placement_group.prod_pg production-placement-group
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribePlacementGroups`
- `ec2:DescribeTags`

### Write (`apply`)

- `ec2:CreatePlacementGroup`
- `ec2:CreateTags`
- `ec2:DeletePlacementGroup`
- `ec2:DeleteTags`
- `ec2:DescribePlacementGroups`
- `ec2:DescribeTags`
