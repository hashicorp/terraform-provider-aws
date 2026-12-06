---
subcategory: "Route 53 Global Resolver"
layout: "aws"
page_title: "AWS: aws_route53globalresolver_core_network_endpoint"
description: |-
  Manages an AWS Route 53 Global Resolver Core Network Endpoint.
---

# Resource: aws_route53globalresolver_core_network_endpoint

Manages an AWS Route 53 Global Resolver Core Network Endpoint. A core network endpoint gives a global resolver private IP addresses inside an AWS Cloud WAN core network, so clients connected to the core network can send DNS queries to the global resolver without using its public IP addresses.

~> **NOTE:** The core network must be in the `AVAILABLE` state, with an attached policy whose edge locations include at least two of the global resolver's Regions, before the endpoint is created. Use `depends_on` on the `aws_networkmanager_core_network_policy_attachment`, as in the example below.

~> **NOTE:** A global resolver supports one core network endpoint. When the global resolver has no public IP addresses (`public_ip_status`) and has DNS views, the endpoint cannot be deleted until the DNS views are gone. Add `depends_on` from each `aws_route53globalresolver_dns_view` to the endpoint so Terraform creates the endpoint first and destroys it last.

## Example Usage

### Basic Usage

```terraform
resource "aws_route53globalresolver_global_resolver" "example" {
  name    = "example"
  regions = ["us-east-1", "us-west-2"]
}

resource "aws_networkmanager_global_network" "example" {}

data "aws_networkmanager_core_network_policy_document" "example" {
  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = "us-east-1"
    }

    edge_locations {
      location = "us-west-2"
    }
  }

  segments {
    name = "prod"
  }
}

resource "aws_networkmanager_core_network" "example" {
  global_network_id = aws_networkmanager_global_network.example.id
}

resource "aws_networkmanager_core_network_policy_attachment" "example" {
  core_network_id = aws_networkmanager_core_network.example.id
  policy_document = data.aws_networkmanager_core_network_policy_document.example.json
}

resource "aws_route53globalresolver_core_network_endpoint" "example" {
  global_resolver_id = aws_route53globalresolver_global_resolver.example.id
  core_network_arn   = aws_networkmanager_core_network.example.arn

  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }

  depends_on = [aws_networkmanager_core_network_policy_attachment.example]
}
```

### Regional IP Addresses

```terraform
resource "aws_route53globalresolver_core_network_endpoint" "example" {
  global_resolver_id = aws_route53globalresolver_global_resolver.example.id
  core_network_arn   = aws_networkmanager_core_network.example.arn
  name               = "example"

  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }

  ip_address {
    ipv6_address = "fd00::53"
    dns_label    = "dns2"
    region_scope = "REGIONAL"
    regions      = ["us-east-1", "us-west-2"]
  }

  depends_on = [aws_networkmanager_core_network_policy_attachment.example]
}
```

## Argument Reference

The following arguments are required:

* `core_network_arn` - (Required) ARN of the Cloud WAN core network. Changing this forces a new resource.
* `global_resolver_id` - (Required) Identifier of the global resolver. Changing this forces a new resource.
* `ip_address` - (Required) IP address on which the endpoint receives DNS queries. Specify between 1 and 5 blocks, each with a different address. See [`ip_address` Block](#ip_address-block) below.

The following arguments are optional:

* `name` - (Optional) Name of the core network endpoint. Must be between 1 and 64 characters. The name cannot be cleared once set, so removing it forces replacement.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `ip_address` Block

The `ip_address` block supports the following:

* `dns_label` - (Required) DNS label for the IP address, used as the first part of `dns_name`. Must be between 1 and 32 characters, with no uppercase letters. The label of an existing address cannot be changed; to use a new label, use a new IP address.
* `dns_name` - (Read-Only) Fully qualified DNS name of the IP address.
* `ipv4_address` - (Optional) IPv4 address. Exactly one of `ipv4_address` or `ipv6_address` must be set.
* `ipv6_address` - (Optional) IPv6 address. Exactly one of `ipv4_address` or `ipv6_address` must be set.
* `region_scope` - (Required) Whether the address applies in all of the endpoint's Regions or only in `regions`. Valid values: `ALL`, `REGIONAL`.
* `regions` - (Optional) Regions in which the address applies. Required when `region_scope` is `REGIONAL` and not allowed when it is `ALL`. Must contain at least two Regions, all in `available_regions`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the core network endpoint.
* `available_regions` - Regions in which the endpoint is available: the Regions shared by the global resolver and the core network's edge locations.
* `id` - Identifier of the core network endpoint.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `60m`)
* `update` - (Default `60m`)
* `delete` - (Default `60m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_route53globalresolver_core_network_endpoint.example
  identity = {
    id = "cne-1234567890abcdef"
  }
}

resource "aws_route53globalresolver_core_network_endpoint" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Identifier of the core network endpoint.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Global Resolver Core Network Endpoints using the `id`. For example:

```terraform
import {
  to = aws_route53globalresolver_core_network_endpoint.example
  id = "cne-1234567890abcdef"
}

resource "aws_route53globalresolver_core_network_endpoint" "example" {
  ### Configuration omitted for brevity ###
}
```

Using `terraform import`, import Route 53 Global Resolver Core Network Endpoints using the `id`. For example:

```console
% terraform import aws_route53globalresolver_core_network_endpoint.example cne-1234567890abcdef
```
