---
subcategory: "VPC IPAM (IP Address Manager)"
layout: "aws"
page_title: "AWS: aws_vpc_ipam"
description: |-
  Provides an IPAM resource.
---

# Resource: aws_vpc_ipam

Provides an IPAM resource.

## Example Usage

Basic usage:

```terraform
data "aws_region" "current" {}

resource "aws_vpc_ipam" "main" {
  description = "My IPAM"
  operating_regions {
    region_name = data.aws_region.current.region
  }

  tags = {
    Test = "Main"
  }
}
```

Shared with multiple operating_regions:

```terraform
resource "aws_vpc_ipam" "main" {
  description = "multi region ipam"
  dynamic operating_regions {
    for_each = local.all_ipam_regions
    content {
      region_name = operating_regions.value
    }
  }
}

data "aws_region" "current" {}

variable "ipam_regions" {
  type    = list
  default = ["us-east-1", "us-west-2"]
}

locals {
  # ensure current provider region is an operating_regions entry
  all_ipam_regions = distinct(concat([data.aws_region.current.region], var.ipam_regions))
}
```

## Argument Reference

This resource supports the following arguments:

* `cascade` - (Optional) Whether to quickly delete an IPAM, private scopes, pools in private scopes, and any allocations in the pools in private scopes.
* `description` - (Optional) Description for the IPAM.
* `enable_private_gua` - (Optional) Whether to use your own GUA ranges as private IPv6 addresses. Default: `false`.
* `metered_account` - (Optional) AWS account that is charged for active IP addresses managed in IPAM. Valid values are `ipam-owner` (default) and `resource-owner`.
* `operating_regions` - (Required) Locales that can be chosen when you create pools. Locale is the Region where you want to make an IPAM pool available for allocations. You can only create pools with locales that match the operating Regions of the IPAM. You can only create VPCs from a pool whose locale matches the VPC's Region. You specify a region using the [region_name](#operating_regions-block) parameter. You **must** set your provider block region as an operating_region.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `tier` - (Optional) specifies the IPAM tier. Valid options include `free` and `advanced`. Default is `advanced`.

### `operating_regions` Block

* `region_name` - (Required) Name of the Region you want to add to the IPAM.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of IPAM
* `default_resource_discovery_association_id` - IPAM's default resource discovery association ID.
* `default_resource_discovery_id` - IPAM's default resource discovery ID.
* `id` - ID of the IPAM
* `private_default_scope_id` - ID of the IPAM's private scope. A scope is a top-level container in IPAM. Each scope represents an IP-independent network. Scopes enable you to represent networks where you have overlapping IP space. When you create an IPAM, IPAM automatically creates two scopes: public and private. The private scope is intended for private IP space. The public scope is intended for all internet-routable IP space.
* `public_default_scope_id` - ID of the IPAM's public scope. A scope is a top-level container in IPAM. Each scope represents an IP-independent network. Scopes enable you to represent networks where you have overlapping IP space. When you create an IPAM, IPAM automatically creates two scopes: public and private. The private scope is intended for private IP space. The public scope is intended for all internet-routable IP space.
* `scope_count` - Number of scopes in the IPAM.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `3m`)
* `update` - (Default `3m`)
* `delete` - (Default `3m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import IPAMs using the IPAM `id`. For example:

```terraform
import {
  to = aws_vpc_ipam.example
  id = "ipam-0178368ad2146a492"
}
```

Using `terraform import`, import IPAMs using the IPAM `id`. For example:

```console
% terraform import aws_vpc_ipam.example ipam-0178368ad2146a492
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeIpams`
- `ec2:DescribeTags`

### Write (`apply`)

- `ec2:CreateIpam`
- `ec2:CreateTags`
- `ec2:DeleteIpam`
- `ec2:DeleteTags`
- `ec2:DescribeIpams`
- `ec2:DescribeTags`
- `ec2:ModifyIpam`
