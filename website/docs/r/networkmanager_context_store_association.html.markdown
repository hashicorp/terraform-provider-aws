---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_context_store_association"
description: |-
  Manages a Network Manager context store association.
---

# Resource: aws_networkmanager_context_store_association

Manages a Network Manager context store association. Associating a transit gateway with a context store makes the context store monitor the resources connected to that transit gateway. For more information, see [Context sharing with security services](https://docs.aws.amazon.com/network-manager/latest/tgwnm/context-stores.html) in the AWS Transit Gateway Network Manager Guide.

~> **NOTE:** The transit gateway must be registered with the context store's global network, and can be associated with only one context store. Reference the transit gateway ARN from the [`aws_networkmanager_transit_gateway_registration`](networkmanager_transit_gateway_registration.html) resource, as in the example below, so that Terraform disassociates the transit gateway before deregistering it on destroy. A transit gateway can't be deregistered while it is associated.

## Example Usage

```terraform
resource "aws_networkmanager_global_network" "example" {
  description = "example"
}

resource "aws_ec2_transit_gateway" "example" {}

resource "aws_networkmanager_transit_gateway_registration" "example" {
  global_network_id   = aws_networkmanager_global_network.example.id
  transit_gateway_arn = aws_ec2_transit_gateway.example.arn
}

resource "aws_networkmanager_context_store" "example" {
  global_network_id = aws_networkmanager_global_network.example.id
}

resource "aws_networkmanager_context_store_association" "example" {
  context_store_id    = aws_networkmanager_context_store.example.id
  transit_gateway_arn = aws_networkmanager_transit_gateway_registration.example.transit_gateway_arn
}
```

## Argument Reference

The following arguments are required:

* `context_store_id` - (Required, Forces new resource) ID of the context store.
* `transit_gateway_arn` - (Required, Forces new resource) ARN of the transit gateway to associate with the context store.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `created_at` - Date and time the association was created, in [RFC3339 format](https://datatracker.ietf.org/doc/html/rfc3339#section-5.8).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_networkmanager_context_store_association.example
  identity = {
    context_store_id    = "context-store-0123456789abcdef0"
    transit_gateway_arn = "arn:aws:ec2:us-west-2:123456789012:transit-gateway/tgw-0123456789abcdef0"
  }
}

resource "aws_networkmanager_context_store_association" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `context_store_id` (String) ID of the context store.
* `transit_gateway_arn` (String) ARN of the transit gateway.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Network Manager context store associations using the `context_store_id` and `transit_gateway_arn` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_networkmanager_context_store_association.example
  id = "context-store-0123456789abcdef0,arn:aws:ec2:us-west-2:123456789012:transit-gateway/tgw-0123456789abcdef0"
}
```

Using `terraform import`, import Network Manager context store associations using the `context_store_id` and `transit_gateway_arn` separated by a comma (`,`). For example:

```console
% terraform import aws_networkmanager_context_store_association.example context-store-0123456789abcdef0,arn:aws:ec2:us-west-2:123456789012:transit-gateway/tgw-0123456789abcdef0
```
