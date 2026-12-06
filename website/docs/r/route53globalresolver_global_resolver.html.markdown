---
subcategory: "Route 53 Global Resolver"
layout: "aws"
page_title: "AWS: aws_route53globalresolver_global_resolver"
description: |-
  Manages an AWS Route 53 Global Resolver.
---

# Resource: aws_route53globalresolver_global_resolver

Manages an AWS Route 53 Global Resolver.

## Example Usage

### Basic Usage

```terraform
resource "aws_route53globalresolver_global_resolver" "example" {
  name    = "example"
  regions = ["us-east-1", "eu-west-1"]
}
```

### Dual-Stack with Query Logging

```terraform
resource "aws_route53globalresolver_global_resolver" "example" {
  name                 = "example"
  description          = "Example global resolver"
  ip_address_type      = "DUAL_STACK"
  observability_region = "us-east-1"
  regions              = ["us-east-1", "eu-west-1"]

  tags = {
    Environment = "example"
  }
}
```

### Private Access Only

A global resolver without public IP addresses, reached only from an AWS Cloud WAN core network through a core network endpoint. The DNS view depends on the endpoint, so Terraform creates the endpoint first and destroys it last. The core network configuration is shown in [`aws_route53globalresolver_core_network_endpoint`](route53globalresolver_core_network_endpoint.html).

```terraform
resource "aws_route53globalresolver_global_resolver" "example" {
  name             = "example"
  regions          = ["us-east-1", "us-west-2"]
  public_ip_status = "DISABLED_RELEASED"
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

resource "aws_route53globalresolver_dns_view" "example" {
  global_resolver_id = aws_route53globalresolver_global_resolver.example.id
  name               = "example"

  depends_on = [aws_route53globalresolver_core_network_endpoint.example]
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the global resolver. Must be between 1 and 64 characters, contain only letters, digits, spaces, hyphens, underscores, forward slashes and apostrophes, and must not consist only of digits.
* `regions` - (Required) Set of AWS Regions in which the global resolver operates. At least two Regions are required. Regions can be added or removed without replacing the global resolver.

The following arguments are optional:

* `description` - (Optional) Description of the global resolver. Must be between 1 and 256 characters. The description cannot be cleared once set, so removing it forces replacement.
* `ip_address_type` - (Optional) IP address type of the global resolver's anycast addresses. Valid values: `IPV4`, `DUAL_STACK`. Defaults to `IPV4`. Can only be changed while `public_ip_status` is `ENABLED_RESERVED` (or unset).
* `observability_region` - (Optional) AWS Region where query logs are delivered. Query logging is disabled when not set.
* `public_ip_status` - (Optional) Status of the global resolver's public anycast IP addresses. Valid values: `ENABLED_RESERVED` (public connectivity enabled, addresses reserved), `DISABLED_RESERVED` (public connectivity disabled, addresses kept so they do not change when re-enabled), `DISABLED_RELEASED` (public connectivity disabled, addresses released). When not set, public connectivity is enabled. `DISABLED_RESERVED` cannot be used at creation, and the addresses must be in `DISABLED_RESERVED` before they can be set to `DISABLED_RELEASED`. Setting `DISABLED_RELEASED` releases the addresses permanently: they cannot be reserved again, and setting `ENABLED_RESERVED` assigns new addresses.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the global resolver.
* `dns_name` - DNS name of the global resolver.
* `id` - Identifier of the global resolver.
* `ipv4_addresses` - List of IPv4 anycast addresses assigned to the global resolver. Empty when `public_ip_status` is `DISABLED_RELEASED`.
* `ipv6_addresses` - List of IPv6 anycast addresses assigned to the global resolver. Only populated when `ip_address_type` is `DUAL_STACK`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_route53globalresolver_global_resolver.example
  identity = {
    id = "gr-1234567890abcdef"
  }
}

resource "aws_route53globalresolver_global_resolver" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Identifier of the global resolver.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Global Resolver Global Resolvers using the `id`. For example:

```terraform
import {
  to = aws_route53globalresolver_global_resolver.example
  id = "gr-1234567890abcdef"
}

resource "aws_route53globalresolver_global_resolver" "example" {
  ### Configuration omitted for brevity ###
}
```

Using `terraform import`, import Route 53 Global Resolver Global Resolvers using the `id`. For example:

```console
% terraform import aws_route53globalresolver_global_resolver.example gr-1234567890abcdef
```
