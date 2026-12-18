---
subcategory: "VPC IPAM (IP Address Manager)"
layout: "aws"
page_title: "AWS: aws_vpc_ipam_policy"
description: |-
  Lists IPAM policy resources.
---

# List Resource: aws_vpc_ipam_policy

Lists IPAM policy resources.

## Example Usage

```terraform
list "aws_vpc_ipam_policy" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
