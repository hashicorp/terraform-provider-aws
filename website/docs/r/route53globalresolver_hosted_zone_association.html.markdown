---
subcategory: "Route 53 Global Resolver"
layout: "aws"
page_title: "AWS: aws_route53globalresolver_hosted_zone_association"
description: |-
  Manages an AWS Route 53 Global Resolver Hosted Zone Association.
---

# Resource: aws_route53globalresolver_hosted_zone_association

Manages an AWS Route 53 Global Resolver Hosted Zone Association. A hosted zone association makes the records of a Route 53 private hosted zone resolvable by the DNS clients that query a DNS view.

~> **NOTE:** A DNS view cannot be deleted while it has hosted zone associations. Terraform deletes the association first when it references the DNS view, as in the example below.

## Example Usage

### Basic Usage

```terraform
resource "aws_route53_zone" "example" {
  name = "example.internal"

  vpc {
    vpc_id = aws_vpc.example.id
  }
}

resource "aws_route53globalresolver_global_resolver" "example" {
  name    = "example"
  regions = ["us-east-1", "eu-west-1"]
}

resource "aws_route53globalresolver_dns_view" "example" {
  global_resolver_id = aws_route53globalresolver_global_resolver.example.id
  name               = "example"
}

resource "aws_route53globalresolver_hosted_zone_association" "example" {
  hosted_zone_id = aws_route53_zone.example.zone_id
  resource_arn   = aws_route53globalresolver_dns_view.example.arn
  name           = "example"
}
```

## Argument Reference

The following arguments are required:

* `hosted_zone_id` - (Required) ID of the Route 53 hosted zone to associate. Must be a private hosted zone. A hosted zone can be associated with a DNS view only once. Changing this forces a new resource.
* `name` - (Required) Name of the hosted zone association. Must be between 1 and 64 characters, contain only alphanumeric characters, hyphens, underscores, forward slashes, apostrophes and spaces, and not consist only of digits.
* `resource_arn` - (Required) ARN of the DNS view to associate the hosted zone with. Currently only DNS view ARNs are accepted. Changing this forces a new resource.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `hosted_zone_name` - Domain name of the hosted zone.
* `id` - Identifier of the hosted zone association.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_route53globalresolver_hosted_zone_association.example
  identity = {
    id = "phza-1234567890abcdef"
  }
}

resource "aws_route53globalresolver_hosted_zone_association" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Identifier of the hosted zone association.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Global Resolver Hosted Zone Associations using the `id`. For example:

```terraform
import {
  to = aws_route53globalresolver_hosted_zone_association.example
  id = "phza-1234567890abcdef"
}

resource "aws_route53globalresolver_hosted_zone_association" "example" {
  ### Configuration omitted for brevity ###
}
```

Using `terraform import`, import Route 53 Global Resolver Hosted Zone Associations using the `id`. For example:

```console
% terraform import aws_route53globalresolver_hosted_zone_association.example phza-1234567890abcdef
```
