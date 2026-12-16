---
subcategory: "Route 53 Global Resolver"
layout: "aws"
page_title: "AWS: aws_route53globalresolver_dns_view"
description: |-
  Manages an AWS Route 53 Global Resolver DNS View.
---

# Resource: aws_route53globalresolver_dns_view

Manages an AWS Route 53 Global Resolver DNS View. A DNS view represents a group of DNS clients (users, networks or devices) and holds the access, DNS firewall and forwarding configuration applied to their queries.

~> **NOTE:** Creating a DNS view requires the global resolver to have its public IP addresses enabled or a core network endpoint. If you disable the public IP addresses with `public_ip_status`, create the core network endpoint before the DNS view.

## Example Usage

### Basic Usage

```terraform
resource "aws_route53globalresolver_global_resolver" "example" {
  name    = "example"
  regions = ["us-east-1", "eu-west-1"]
}

resource "aws_route53globalresolver_dns_view" "example" {
  global_resolver_id = aws_route53globalresolver_global_resolver.example.id
  name               = "example"
}
```

### DNSSEC Validation and EDNS Client Subnet

```terraform
resource "aws_route53globalresolver_dns_view" "example" {
  global_resolver_id       = aws_route53globalresolver_global_resolver.example.id
  name                     = "example"
  description              = "Example DNS view"
  dnssec_validation        = "ENABLED"
  edns_client_subnet       = "ENABLED"
  firewall_rules_fail_open = "ENABLED"

  tags = {
    Environment = "example"
  }
}
```

## Argument Reference

The following arguments are required:

* `global_resolver_id` - (Required) Identifier of the global resolver the DNS view belongs to. Changing this forces a new resource.
* `name` - (Required) Name of the DNS view. Must be between 1 and 64 characters, contain only letters, digits, spaces, hyphens, underscores, forward slashes and apostrophes, and must not consist only of digits.

The following arguments are optional:

* `description` - (Optional) Description of the DNS view. Must be between 1 and 256 characters. The description cannot be cleared once set, so removing it forces replacement.
* `dnssec_validation` - (Optional) Whether DNSSEC validation is applied to queries in this DNS view. When `ENABLED`, the resolver verifies the authenticity and integrity of responses from public name servers for DNSSEC-signed domains. Valid values: `ENABLED`, `DISABLED`. Defaults to `DISABLED`.
* `edns_client_subnet` - (Optional) Whether EDNS Client Subnet injection is applied to queries in this DNS view. When `ENABLED`, client subnet information is forwarded to name servers to get more accurate location-based responses. Valid values: `ENABLED`, `DISABLED`. Defaults to `DISABLED`.
* `enabled` - (Optional) Whether the DNS view serves DNS queries. Defaults to `true`. Setting `false` disables the DNS view, so its clients stop getting answers; the other arguments can still be changed while it is disabled. Unlike `dnssec_validation`, `edns_client_subnet` and `firewall_rules_fail_open`, which change how queries are answered, `enabled` controls whether they are answered at all.
* `firewall_rules_fail_open` - (Optional) Behavior when DNS firewall rules cannot be applied because of a service impairment. When `ENABLED`, queries are allowed through; when `DISABLED`, they are blocked. Valid values: `ENABLED`, `DISABLED`. Defaults to `DISABLED`.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the DNS view.
* `id` - Identifier of the DNS view.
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
  to = aws_route53globalresolver_dns_view.example
  identity = {
    id = "dnsv-1234567890abcdef"
  }
}

resource "aws_route53globalresolver_dns_view" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Identifier of the DNS view.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Global Resolver DNS Views using the `id`. For example:

```terraform
import {
  to = aws_route53globalresolver_dns_view.example
  id = "dnsv-1234567890abcdef"
}

resource "aws_route53globalresolver_dns_view" "example" {
  ### Configuration omitted for brevity ###
}
```

Using `terraform import`, import Route 53 Global Resolver DNS Views using the `id`. For example:

```console
% terraform import aws_route53globalresolver_dns_view.example dnsv-1234567890abcdef
```
