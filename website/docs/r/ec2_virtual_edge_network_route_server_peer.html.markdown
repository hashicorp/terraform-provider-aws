---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_virtual_edge_network_route_server_peer"
description: |-
  Provides an EC2 Virtual Edge Network Route Server Peer resource.
---

# Resource: aws_ec2_virtual_edge_network_route_server_peer

Provides an EC2 Virtual Edge Network Route Server Peer resource.

A route server peer establishes a BGP session between a virtual edge network and an external peer.

## Example Usage

```terraform
resource "aws_ec2_virtual_edge_network_route_server_peer" "example" {
  secondary_subnet_id     = aws_ec2_secondary_subnet.example.id
  amazon_side_asn         = 64512
  ipv4_peer_address_range = "10.0.0.7/32"
  route_server_endpoint   = "endpoint-1"

  bgp_options {
    peer_asn = 64513
  }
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

* `amazon_side_asn` - (Required) Amazon-side Autonomous System Number (ASN) for the BGP session. Changing this forces a new resource to be created.
* `bgp_options` - (Required) BGP options for the peer. See [`bgp_options`](#bgp_options-block) below. Changing this forces a new resource to be created.
* `ipv4_peer_address_range` - (Optional) IPv4 address range of the peer. Changing this forces a new resource to be created.
* `ipv6_peer_address_range` - (Optional) IPv6 address range of the peer. Changing this forces a new resource to be created.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `route_server_endpoint` - (Required) Route server endpoint to peer with. Valid values are `endpoint-1` and `endpoint-2`. Changing this forces a new resource to be created.
* `secondary_subnet_id` - (Required) ID of the secondary subnet. Changing this forces a new resource to be created.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `bgp_options` Block

* `bfd_configuration` - (Optional) BFD configuration. See [`bfd_configuration`](#bfd_configuration-block) below.
* `peer_asn` - (Required) Peer Autonomous System Number (ASN), from `1` to `4294967295`.
* `peer_liveness_detection` - (Optional) Liveness detection protocol. Valid values are `bgp-keepalive` and `bfd`.

### `bfd_configuration` Block

* `duration` - (Optional) BFD detection interval.
* `multiplier` - (Optional) BFD detection multiplier.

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
  to = aws_ec2_virtual_edge_network_route_server_peer.example
  identity = {
    id = "venrsp-0123456789abcdef0"
  }
}

resource "aws_ec2_virtual_edge_network_route_server_peer" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` - (String) ID of the resource.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EC2 Virtual Edge Network Route Server Peer using the ID. For example:

```terraform
import {
  to = aws_ec2_virtual_edge_network_route_server_peer.example
  id = "venrsp-0123456789abcdef0"
}
```

Using `terraform import`, import EC2 Virtual Edge Network Route Server Peer using the ID. For example:

```console
% terraform import aws_ec2_virtual_edge_network_route_server_peer.example venrsp-0123456789abcdef0
```
