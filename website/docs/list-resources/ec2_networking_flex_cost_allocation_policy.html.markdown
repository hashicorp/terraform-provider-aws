---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_networking_flex_cost_allocation_policy"
description: |-
  Lists Amazon VPC Networking Flexible Cost Allocation policies.
---

# List Resource: aws_ec2_networking_flex_cost_allocation_policy

Lists Amazon VPC Networking Flexible Cost Allocation policies. Policies managed by an AWS Organizations declarative policy aren't listed, because the account can't modify or delete them.

## Example Usage

```terraform
list "aws_ec2_networking_flex_cost_allocation_policy" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
