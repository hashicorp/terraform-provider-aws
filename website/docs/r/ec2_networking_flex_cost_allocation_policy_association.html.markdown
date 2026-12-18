---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_networking_flex_cost_allocation_policy_association"
description: |-
  Manages an association between an Amazon VPC Networking Flexible Cost Allocation policy and a network resource or scope.
---

# Resource: aws_ec2_networking_flex_cost_allocation_policy_association

Manages an association between an Amazon VPC Networking Flexible Cost Allocation policy and a network resource or scope. A direct association applies the policy to one NAT gateway, EC2 instance or VPC peering connection. A scope association applies it to every resource of the policy's type in an account, VPC or subnet. A direct association takes precedence over a scope association that contains the same resource. For more information, see [Networking flexible cost allocation](https://docs.aws.amazon.com/vpc/latest/userguide/networking-flex-cost-allocation.html) in the Amazon VPC User Guide.

~> **Note:** A network resource or scope can have only one association, whatever the policy type. For example, a VPC associated with a `natgw` policy can't also be associated with a `pcx` policy, and creating the second association fails with `ResourceAlreadyAssociated`.

~> **Note:** An association takes effect at `expected_effective_at`, not when it is created. You can associate only resources that your account owns, and VPC peering connections only from the requester account. The caller needs permission to describe the target resource, for example `ec2:DescribeNatGateways`, `ec2:DescribeInstances`, `ec2:DescribeVpcPeeringConnections`, `ec2:DescribeVpcs` or `ec2:DescribeSubnets`.

## Example Usage

### NAT Gateway

```terraform
resource "aws_ec2_networking_flex_cost_allocation_policy" "example" {
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer", "data-processing"]
    reporting_granularity = ["vpc"]
  }
}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "example" {
  policy_id           = aws_ec2_networking_flex_cost_allocation_policy.example.id
  network_resource_id = aws_nat_gateway.example.id
}
```

### VPC Peering Connections in a VPC

```terraform
resource "aws_ec2_networking_flex_cost_allocation_policy" "example" {
  network_resource_type = "pcx"

  pcx_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["peering-id"]
  }
}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "example" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.example.id
  network_resource_id         = aws_vpc.example.id
  network_resource_scope_type = "vpc"
}
```

### All NAT Gateways in the Account

```terraform
data "aws_caller_identity" "current" {}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "example" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.example.id
  network_resource_id         = data.aws_caller_identity.current.account_id
  network_resource_scope_type = "account"
}
```

## Argument Reference

The following arguments are required:

* `network_resource_id` - (Required, Forces new resource) ID of the network resource or scope to associate the policy with. For a direct association, the ID of a NAT gateway, EC2 instance or VPC peering connection that matches the policy's `network_resource_type`. For a scope association, an account ID, VPC ID or subnet ID that matches `network_resource_scope_type`.
* `policy_id` - (Required, Forces new resource) ID of the policy.

The following arguments are optional:

* `network_resource_scope_type` - (Optional, Forces new resource) Type of scope that `network_resource_id` identifies. Valid values are `account`, `vpc` and `subnet`. Omit for a direct association.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `associated_at` - Time the association was created, in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `association_mode` - Mode of the association. `direct` for a specific resource, `scope` for an account, VPC or subnet.
* `expected_effective_at` - Time the association is expected to take effect, in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `id` - ID of the association.
* `managed_by` - Entity that manages the association. Valid values are `account` and `declarative-policy` (an AWS Organizations declarative policy, which you can't remove).
* `owner_account` - ID of the AWS account that owns the association.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `5m`)
* `delete` - (Default `5m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ec2_networking_flex_cost_allocation_policy_association.example
  identity = {
    id = "fcapassoc-0123456789abcdef0"
  }
}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` - (String) ID of the association.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Networking Flexible Cost Allocation policy associations using the `id`. For example:

```terraform
import {
  to = aws_ec2_networking_flex_cost_allocation_policy_association.example
  id = "fcapassoc-0123456789abcdef0"
}
```

Using `terraform import`, import Networking Flexible Cost Allocation policy associations using the `id`. For example:

```console
% terraform import aws_ec2_networking_flex_cost_allocation_policy_association.example fcapassoc-0123456789abcdef0
```
