---
subcategory: "VPC IPAM (IP Address Manager)"
layout: "aws"
page_title: "AWS: aws_vpc_ipam_policy"
description: |-
  Manages an IPAM policy.
---

# Resource: aws_vpc_ipam_policy

Manages an IPAM policy. An IPAM policy holds allocation rules that control which IPAM pools AWS services, such as Elastic IP addresses, allocate public IPv4 addresses from. A policy only takes effect when its IPAM uses the Advanced Tier. For more information, see [IPAM policies](https://docs.aws.amazon.com/vpc/latest/ipam/define-public-ipv4-allocation-strategy-with-ipam-policies.html) in the _Amazon VPC IPAM User Guide_.

## Example Usage

```terraform
data "aws_region" "current" {}

resource "aws_vpc_ipam" "example" {
  tier = "advanced"

  operating_regions {
    region_name = data.aws_region.current.region
  }
}

resource "aws_vpc_ipam_policy" "example" {
  ipam_id = aws_vpc_ipam.example.id

  tags = {
    Name = "example"
  }
}
```

## Argument Reference

The following arguments are required:

* `ipam_id` - (Required, Forces new resource) ID of the IPAM the policy belongs to.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the IPAM policy.
* `id` - ID of the IPAM policy.
* `owner_id` - ID of the AWS account that owns the IPAM policy.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_vpc_ipam_policy.example
  identity = {
    id = "ipam-policy-0123456789abcdef0"
  }
}

resource "aws_vpc_ipam_policy" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) ID of the IPAM policy.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import IPAM policies using the `id`. For example:

```terraform
import {
  to = aws_vpc_ipam_policy.example
  id = "ipam-policy-0123456789abcdef0"
}
```

Using `terraform import`, import IPAM policies using the `id`. For example:

```console
% terraform import aws_vpc_ipam_policy.example ipam-policy-0123456789abcdef0
```
