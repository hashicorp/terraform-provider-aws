---
subcategory: "Outposts"
layout: "aws"
page_title: "AWS: aws_outposts_outposts"
description: |-
  Provides details about multiple Outposts
---

# Data Source: aws_outposts_outposts

Provides details about multiple Outposts.

## Example Usage

```terraform
data "aws_outposts_outposts" "example" {
  site_id = data.aws_outposts_site.id
}
```

## Argument Reference

This data source supports the following arguments:

* `availability_zone` - (Optional) Availability Zone name.
* `availability_zone_id` - (Optional) Availability Zone identifier.
* `owner_id` - (Optional) AWS Account identifier of the Outpost owner.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `site_id` - (Optional) Site identifier.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arns` - Set of ARNs.
* `id` - AWS Region.
* `ids` - Set of identifiers.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `outposts:ListOutposts`
