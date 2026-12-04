---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_virtual_edge_network_gateway_route"
description: |-
  Provides an EC2 Virtual Edge Network Gateway Route resource.
---

# Resource: aws_ec2_virtual_edge_network_gateway_route

Provides an EC2 Virtual Edge Network Gateway Route resource.

A static route in a virtual edge network gateway route table. Routes cannot be modified in place; changing any argument replaces the route.

## Example Usage

```terraform
resource "aws_ec2_virtual_edge_network_gateway_route" "example" {
  virtual_edge_network_gateway_route_table_id = aws_ec2_virtual_edge_network_gateway_route_table.example.id
  ipv4_destination_cidr_block                 = "192.0.2.0/24"
  target_type                                 = "subnet"

  target {
    secondary_subnet_id = aws_ec2_secondary_subnet.example.id
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `target_type` - (Required) Type of the route target. Valid values are `blackhole`, `internet` and `subnet`.
* `virtual_edge_network_gateway_route_table_id` - (Required) ID of the route table.
* `reachability_scopes` - (Optional) Set of scopes the route is reachable from. Valid values are `internet` and `aws-global-network`.
* `ipv4_destination_cidr_block` - (Optional) IPv4 destination CIDR block. Exactly one of `ipv4_destination_cidr_block` or `ipv6_destination_cidr_block` must be specified.
* `ipv6_destination_cidr_block` - (Optional) IPv6 destination CIDR block. Exactly one of `ipv4_destination_cidr_block` or `ipv6_destination_cidr_block` must be specified.
* `route_preference` - (Optional) Preference of the route.
* `target` - (Optional) Route targets. See [`target`](#target) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

### target

* `ipv4_address` - (Optional) IPv4 address of the target.
* `ipv6_address` - (Optional) IPv6 address of the target.
* `secondary_interface_id` - (Optional) ID of the secondary interface target.
* `secondary_subnet_id` - (Optional) ID of the secondary subnet target.
* `weight` - (Optional) Weight of the target.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `route_preference` - Preference of the route.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EC2 Virtual Edge Network Gateway Routes using the `route table ID and destination CIDR block separated by a comma (`,`)`. For example:

```terraform
import {
  to = aws_ec2_virtual_edge_network_gateway_route.example
  id = "vengw-rtb-0123456789abcdef0,192.0.2.0/24"
}
```

Using `terraform import`, import EC2 Virtual Edge Network Gateway Routes using the `route table ID and destination CIDR block separated by a comma (`,`)`. For example:

```console
% terraform import aws_ec2_virtual_edge_network_gateway_route.example vengw-rtb-0123456789abcdef0,192.0.2.0/24
```
