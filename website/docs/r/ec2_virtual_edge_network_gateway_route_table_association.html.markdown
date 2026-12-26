---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_virtual_edge_network_gateway_route_table_association"
description: |-
  Provides an EC2 Virtual Edge Network Gateway Route Table Association resource.
---

# Resource: aws_ec2_virtual_edge_network_gateway_route_table_association

Provides an EC2 Virtual Edge Network Gateway Route Table Association resource.

Associates a virtual edge network gateway route table with a secondary subnet.

## Example Usage

```terraform
resource "aws_ec2_virtual_edge_network_gateway_route_table_association" "example" {
  virtual_edge_network_gateway_route_table_id = aws_ec2_virtual_edge_network_gateway_route_table.example.id
  secondary_subnet_id                         = aws_ec2_secondary_subnet.example.id
}

resource "aws_ec2_virtual_edge_network_gateway_route_table" "example" {
  virtual_edge_network_gateway_id = aws_ec2_virtual_edge_network_gateway.example.id
  address_type                    = "ipv4"
}

resource "aws_ec2_virtual_edge_network_gateway" "example" {
  secondary_network_id = aws_ec2_secondary_network.example.id
}

resource "aws_ec2_secondary_subnet" "example" {
  secondary_network_id = aws_ec2_secondary_network.example.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = "use1-az6"
}

resource "aws_ec2_secondary_network" "example" {
  network_type         = "virtual-edge"
  availability_zone_id = "use1-az6"
  vlan_mode            = "access"
  default_native_vlan  = 1
}
```

## Argument Reference

This resource supports the following arguments:

* `bgp_options` - (Optional) BGP options for the association. See [`bgp_options`](#bgp_options-block) below. Changing this forces a new resource to be created.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `secondary_subnet_id` - (Required) ID of the secondary subnet to associate. Changing this forces a new resource to be created.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `virtual_edge_network_gateway_route_table_id` - (Required) ID of the route table. Changing this forces a new resource to be created.

### `bgp_options` Block

* `route_filter` - (Optional) Route filter. See [`route_filter`](#route_filter-block) below.
* `route_propagation_enabled` - (Optional) Whether BGP route propagation is enabled.

### `route_filter` Block

* `max_prefix_length` - (Optional) Maximum prefix length of routes accepted from BGP peers.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the resource.
* `availability_zone` - Availability Zone of the resource.
* `availability_zone_id` - ID of the Availability Zone of the resource.
* `id` - ID of the resource.
* `owner_id` - ID of the AWS account that owns the resource.
* `state` - State of the resource.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ec2_virtual_edge_network_gateway_route_table_association.example
  identity = {
    id = "vengw-rtb-assoc-0123456789abcdef0"
  }
}

resource "aws_ec2_virtual_edge_network_gateway_route_table_association" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` - (String) ID of the resource.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EC2 Virtual Edge Network Gateway Route Table Association using the ID. For example:

```terraform
import {
  to = aws_ec2_virtual_edge_network_gateway_route_table_association.example
  id = "vengw-rtb-assoc-0123456789abcdef0"
}
```

Using `terraform import`, import EC2 Virtual Edge Network Gateway Route Table Association using the ID. For example:

```console
% terraform import aws_ec2_virtual_edge_network_gateway_route_table_association.example vengw-rtb-assoc-0123456789abcdef0
```
