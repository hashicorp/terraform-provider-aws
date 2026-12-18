---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_context_store"
description: |-
  Manages a Network Manager context store.
---

# Resource: aws_networkmanager_context_store

Manages a Network Manager context store. A context store monitors the resources connected to the transit gateways associated with it, such as VPCs, subnets, security groups and transit gateway attachments, and shares that context with security services such as AWS Network Firewall. For more information, see [Context sharing with security services](https://docs.aws.amazon.com/network-manager/latest/tgwnm/context-stores.html) in the AWS Transit Gateway Network Manager Guide.

~> **NOTE:** A global network can have only one context store. A context store can be deleted only after all transit gateways are disassociated from it.

## Example Usage

```terraform
resource "aws_networkmanager_global_network" "example" {
  description = "example"
}

resource "aws_networkmanager_context_store" "example" {
  global_network_id = aws_networkmanager_global_network.example.id
  description       = "Context for Network Firewall"

  tags = {
    Name = "example"
  }
}
```

## Argument Reference

The following arguments are required:

* `global_network_id` - (Required, Forces new resource) ID of the global network to create the context store in.

The following arguments are optional:

* `description` - (Optional) Description of the context store. Up to 256 characters.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the context store.
* `created_at` - Date and time the context store was created, in [RFC3339 format](https://datatracker.ietf.org/doc/html/rfc3339#section-5.8).
* `id` - ID of the context store.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `5m`)
* `update` - (Default `5m`)
* `delete` - (Default `5m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_networkmanager_context_store.example
  identity = {
    id = "context-store-0123456789abcdef0"
  }
}

resource "aws_networkmanager_context_store" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) ID of the context store.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Network Manager context stores using the `id`. For example:

```terraform
import {
  to = aws_networkmanager_context_store.example
  id = "context-store-0123456789abcdef0"
}
```

Using `terraform import`, import Network Manager context stores using the `id`. For example:

```console
% terraform import aws_networkmanager_context_store.example context-store-0123456789abcdef0
```
