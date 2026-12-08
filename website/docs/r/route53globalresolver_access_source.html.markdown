---
subcategory: "Route 53 Global Resolver"
layout: "aws"
page_title: "AWS: aws_route53globalresolver_access_source"
description: |-
  Manages an AWS Route 53 Global Resolver Access Source.
---

# Resource: aws_route53globalresolver_access_source

Manages an AWS Route 53 Global Resolver Access Source. An access source allows DNS clients to query a DNS view, either from a public CIDR block over the global resolver's anycast IP addresses, or from an AWS Cloud WAN segment through a core network endpoint.

~> **NOTE:** A DNS view or a core network endpoint cannot be deleted while it has access sources. Terraform deletes the access source first when it references them, as in the examples below.

## Example Usage

### CIDR Block

```terraform
resource "aws_route53globalresolver_global_resolver" "example" {
  name    = "example"
  regions = ["us-east-1", "eu-west-1"]
}

resource "aws_route53globalresolver_dns_view" "example" {
  global_resolver_id = aws_route53globalresolver_global_resolver.example.id
  name               = "example"
}

resource "aws_route53globalresolver_access_source" "example" {
  dns_view_id = aws_route53globalresolver_dns_view.example.id
  cidr        = "198.51.100.0/24"
  protocol    = "DOH"
  name        = "office"
}
```

### Cloud WAN Segment

```terraform
resource "aws_route53globalresolver_access_source" "example" {
  dns_view_id              = aws_route53globalresolver_dns_view.example.id
  core_network_endpoint_id = aws_route53globalresolver_core_network_endpoint.example.id
  segment                  = "production"
  protocol                 = "DO53"
}
```

## Argument Reference

The following arguments are required:

* `dns_view_id` - (Required) Identifier of the DNS view that the access source allows queries to. Changing this forces a new resource.
* `protocol` - (Required) DNS protocol allowed from the access source. Valid values: `DO53`, `DOH`, `DOT`.

The following arguments are optional:

* `cidr` - (Optional) CIDR block allowed to query the DNS view. Must be a publicly routable range in canonical form. Private ranges such as `10.0.0.0/8` and the IPv6 documentation range `2001:db8::/32` are rejected. Exactly one of `cidr` or `segment` must be set. IPv6 CIDR blocks can be no larger than a `/48`, and the default quota allows one `/48` block of IPv6 access sources per global resolver.
* `core_network_endpoint_id` - (Optional) Identifier of the core network endpoint that Cloud WAN segment traffic reaches the global resolver through. The core network endpoint and the DNS view must belong to the same global resolver. Required with `segment`. Changing this forces a new resource.
* `ip_address_type` - (Optional) IP address type of the access source. Valid values: `IPV4`, `IPV6`, `NONE`. Defaults to the address family of `cidr`, or `NONE` for a Cloud WAN segment. If set, must match the address family of `cidr`, or be `NONE` with `segment`. An `IPV6` access source requires a global resolver with `ip_address_type` set to `DUAL_STACK`. Changing the address family of `cidr` updates the access source in place.
* `name` - (Optional) Name of the access source. Must be between 1 and 32 characters. The name cannot be cleared once set, so removing it forces replacement.
* `segment` - (Optional) Name of the Cloud WAN segment allowed to query the DNS view, or `*` for all segments of the core network. Exactly one of `cidr` or `segment` must be set. Required with `core_network_endpoint_id`. Changing this forces a new resource.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the access source.
* `id` - Identifier of the access source.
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
  to = aws_route53globalresolver_access_source.example
  identity = {
    id = "as-1234567890abcdef"
  }
}

resource "aws_route53globalresolver_access_source" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Identifier of the access source.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Global Resolver Access Sources using the `id`. For example:

```terraform
import {
  to = aws_route53globalresolver_access_source.example
  id = "as-1234567890abcdef"
}

resource "aws_route53globalresolver_access_source" "example" {
  ### Configuration omitted for brevity ###
}
```

Using `terraform import`, import Route 53 Global Resolver Access Sources using the `id`. For example:

```console
% terraform import aws_route53globalresolver_access_source.example as-1234567890abcdef
```
