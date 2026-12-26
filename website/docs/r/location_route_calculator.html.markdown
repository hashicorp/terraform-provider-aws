---
subcategory: "Location"
layout: "aws"
page_title: "AWS: aws_location_route_calculator"
description: |-
    Provides a Location Service Route Calculator.
---

# Resource: aws_location_route_calculator

Provides a Location Service Route Calculator.

## Example Usage

```terraform
resource "aws_location_route_calculator" "example" {
  calculator_name = "example"
  data_source     = "Here"
}
```

## Argument Reference

The following arguments are required:

* `calculator_name` - (Required) Name of the route calculator resource.
* `data_source` - (Required) Data provider of traffic and road network data.

The following arguments are optional:

* `description` - (Optional) Optional description for the route calculator resource.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value tags for the route calculator. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `calculator_arn` - ARN for the Route calculator resource. Use the ARN when you specify a resource across AWS.
* `create_time` - Timestamp for when the route calculator resource was created in ISO 8601 format.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `update_time` - Timestamp for when the route calculator resource was last updated in ISO 8601 format.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_location_route_calculator` using the route calculator name. For example:

```terraform
import {
  to = aws_location_route_calculator.example
  id = "example"
}
```

Using `terraform import`, import `aws_location_route_calculator` using the route calculator name. For example:

```console
% terraform import aws_location_route_calculator.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `geo:DescribeRouteCalculator`
- `geo:ListTagsForResource`

### Write (`apply`)

- `geo:CreateRouteCalculator`
- `geo:DeleteRouteCalculator`
- `geo:DescribeRouteCalculator`
- `geo:ListTagsForResource`
- `geo:TagResource`
- `geo:UntagResource`
- `geo:UpdateRouteCalculator`
