---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_virtual_edge_network_gateway_allowed_advertisement"
description: |-
  Provides an EC2 Virtual Edge Network Gateway Allowed Advertisement resource.
---

# Resource: aws_ec2_virtual_edge_network_gateway_allowed_advertisement

Provides an EC2 Virtual Edge Network Gateway Allowed Advertisement resource.

An allowed advertisement permits a CIDR block to be advertised by a virtual edge network gateway. Changing any argument replaces the resource.

## Example Usage

```terraform
resource "aws_ec2_virtual_edge_network_gateway_allowed_advertisement" "example" {
  virtual_edge_network_gateway_id = aws_ec2_virtual_edge_network_gateway.example.id
  ipv4_cidr_block                 = "192.0.2.0/24"
  types                           = ["internet"]
}
```

## Argument Reference

This resource supports the following arguments:

* `ipam_pool_id` - (Optional) ID of an IPAM pool to allocate the CIDR block from. Use with `ipv4_netmask_length` or `ipv6_netmask_length`.
* `ipv4_cidr_block` - (Optional) IPv4 CIDR block to allow. Conflicts with `ipv6_cidr_block`. If neither is specified (for example when using a netmask length), the service allocates the CIDR block and it is read back into this argument.
* `ipv4_netmask_length` - (Optional) Netmask length of the IPv4 CIDR block to allocate from `ipam_pool_id`.
* `ipv6_cidr_block` - (Optional) IPv6 CIDR block to allow. Conflicts with `ipv4_cidr_block`. If neither is specified (for example when using a netmask length), the service allocates the CIDR block and it is read back into this argument.
* `ipv6_netmask_length` - (Optional) Netmask length of the IPv6 CIDR block to allocate from `ipam_pool_id`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `types` - (Optional) Set of locations the CIDR block can be advertised to. Valid values are `internet` and `aws-global-network`. `internet` includes `aws-global-network`, so the two values cannot be combined. Defaults to `internet`. When `ipv4_netmask_length` or `ipv6_netmask_length` is used, only `internet` is supported.
* `virtual_edge_network_gateway_id` - (Required) ID of the virtual edge network gateway.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `state` - State of the allowed advertisement.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EC2 Virtual Edge Network Gateway Allowed Advertisements using the `virtual edge network gateway ID and CIDR block separated by a comma (`,`)`. For example:

```terraform
import {
  to = aws_ec2_virtual_edge_network_gateway_allowed_advertisement.example
  id = "vengw-0123456789abcdef0,192.0.2.0/24"
}
```

Using `terraform import`, import EC2 Virtual Edge Network Gateway Allowed Advertisements using the `virtual edge network gateway ID and CIDR block separated by a comma (`,`)`. For example:

```console
% terraform import aws_ec2_virtual_edge_network_gateway_allowed_advertisement.example vengw-0123456789abcdef0,192.0.2.0/24
```
