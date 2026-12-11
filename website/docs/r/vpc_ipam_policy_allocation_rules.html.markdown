---
subcategory: "VPC IPAM (IP Address Manager)"
layout: "aws"
page_title: "AWS: aws_vpc_ipam_policy_allocation_rules"
description: |-
  Manages the allocation rules of an IPAM policy for one locale and resource type.
---

# Resource: aws_vpc_ipam_policy_allocation_rules

Manages the allocation rules of an IPAM policy for one locale and resource type. Allocation rules tell AWS services which IPAM pools to allocate public IPv4 addresses from, and IPAM checks the rules in order. For more information, see [IPAM policies](https://docs.aws.amazon.com/vpc/latest/ipam/define-public-ipv4-allocation-strategy-with-ipam-policies.html) in the _Amazon VPC IPAM User Guide_.

Each resource owns the complete, ordered list of rules for its combination of `ipam_policy_id`, `locale` and `resource_type`. Use a separate resource for each resource type or locale. Rules only take effect once the policy is enabled and its IPAM uses the Advanced Tier.

~> **NOTE:** Rules accept public-scope IPv4 pools only. If a rule's pool is empty, or is not shared with the account that allocates the address, the service falls back to an Amazon-provided address without an error. An IPAM pool or Elastic IP address set explicitly on a resource takes precedence over the policy. To use the policy across an organization, share the pools with [`aws_ram_resource_share`](ram_resource_share.html).

~> **NOTE:** Deleting a pool that a rule references succeeds, and the rule keeps the deleted pool's ID. Terraform cannot detect this.

## Example Usage

### Basic Usage

The following example allocates Elastic IP addresses from an IPAM pool with an Amazon-provided contiguous public IPv4 block, so that new Elastic IP addresses are sequential.

```terraform
data "aws_region" "current" {}

resource "aws_vpc_ipam" "example" {
  tier = "advanced"

  operating_regions {
    region_name = data.aws_region.current.region
  }
}

resource "aws_vpc_ipam_pool" "example" {
  address_family   = "ipv4"
  ipam_scope_id    = aws_vpc_ipam.example.public_default_scope_id
  locale           = data.aws_region.current.region
  aws_service      = "ec2"
  public_ip_source = "amazon"
}

resource "aws_vpc_ipam_pool_cidr" "example" {
  ipam_pool_id   = aws_vpc_ipam_pool.example.id
  netmask_length = 30
}

resource "aws_vpc_ipam_policy" "example" {
  ipam_id = aws_vpc_ipam.example.id
}

resource "aws_vpc_ipam_policy_allocation_rules" "example" {
  ipam_policy_id = aws_vpc_ipam_policy.example.id
  locale         = data.aws_region.current.region
  resource_type  = "eip"

  allocation_rule {
    source_ipam_pool_id = aws_vpc_ipam_pool_cidr.example.ipam_pool_id
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `allocation_rule` - (Required) Ordered list of allocation rules. IPAM checks the rules in the order given. Between 1 and 10 rules, each with a different pool. See [`allocation_rule` Block](#allocation_rule-block) below.
* `ipam_policy_id` - (Required, Forces new resource) ID of the IPAM policy.
* `locale` - (Required, Forces new resource) Locale the rules apply to, such as a Region (`us-west-2`) or a Local Zone. It must match the locale of each rule's pool.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `resource_type` - (Required, Forces new resource) Type of resource the rules apply to. Valid values: `alb`, `eip`, `igw-firewall`, `lambda-network-connector`, `rds`, `rnat`.

### `allocation_rule` Block

* `source_ipam_pool_id` - (Required) ID of the public-scope IPAM pool to allocate addresses from.

## Attribute Reference

This resource exports no additional attributes.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `update` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_vpc_ipam_policy_allocation_rules.example
  identity = {
    ipam_policy_id = "ipam-policy-0123456789abcdef0"
    locale         = "us-west-2"
    resource_type  = "eip"
  }
}

resource "aws_vpc_ipam_policy_allocation_rules" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `ipam_policy_id` (String) ID of the IPAM policy.
* `locale` (String) Locale the rules apply to.
* `resource_type` (String) Type of resource the rules apply to.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import IPAM policy allocation rules using the `ipam_policy_id`, `locale` and `resource_type` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_vpc_ipam_policy_allocation_rules.example
  id = "ipam-policy-0123456789abcdef0,us-west-2,eip"
}
```

Using `terraform import`, import IPAM policy allocation rules using the `ipam_policy_id`, `locale` and `resource_type` separated by a comma (`,`). For example:

```console
% terraform import aws_vpc_ipam_policy_allocation_rules.example ipam-policy-0123456789abcdef0,us-west-2,eip
```
