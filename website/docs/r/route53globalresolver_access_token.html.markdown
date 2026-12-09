---
subcategory: "Route 53 Global Resolver"
layout: "aws"
page_title: "AWS: aws_route53globalresolver_access_token"
description: |-
  Manages an AWS Route 53 Global Resolver Access Token.
---

# Resource: aws_route53globalresolver_access_token

Manages an AWS Route 53 Global Resolver Access Token. An access token authenticates DNS-over-HTTPS (DoH) and DNS-over-TLS (DoT) clients that query a DNS view.

~> **NOTE:** The token value is stored in the Terraform state in plain text. [Protect your state](https://developer.hashicorp.com/terraform/language/state/sensitive-data) accordingly.

~> **NOTE:** A DNS view cannot be deleted while it has access tokens. Terraform deletes the token first when it references the DNS view, as in the examples below.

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

resource "aws_route53globalresolver_access_token" "example" {
  dns_view_id = aws_route53globalresolver_dns_view.example.id
  name        = "example"
}
```

### Store the Token Value in Secrets Manager

```terraform
resource "aws_route53globalresolver_access_token" "example" {
  dns_view_id = aws_route53globalresolver_dns_view.example.id
  name        = "example"
  expires_at  = "2027-06-30T00:00:00Z"
}

resource "aws_secretsmanager_secret" "example" {
  name = "route53globalresolver-access-token"
}

resource "aws_secretsmanager_secret_version" "example" {
  secret_id     = aws_secretsmanager_secret.example.id
  secret_string = aws_route53globalresolver_access_token.example.value
}
```

## Argument Reference

The following arguments are required:

* `dns_view_id` - (Required) ID of the DNS view the token grants access to. Changing this forces a new resource.

The following arguments are optional:

* `expires_at` - (Optional) Date and time when the token expires, in [RFC3339 format](https://datatracker.ietf.org/doc/html/rfc3339#section-5.8). Must be in the future and no more than 1 year after creation. Defaults to 1 year after creation. Changing this forces a new resource.
* `name` - (Optional) Name of the access token. Must be between 1 and 32 characters, contain only alphanumeric characters, hyphens, underscores, forward slashes, apostrophes and spaces, and not consist only of digits. Removing the name forces a new resource.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the access token.
* `created_at` - Date and time when the token was created, in RFC3339 format.
* `global_resolver_id` - ID of the global resolver the DNS view belongs to.
* `id` - Identifier of the access token.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `value` - Token value that DoH and DoT clients present to the global resolver. This value is sensitive.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_route53globalresolver_access_token.example
  identity = {
    id = "at-1234567890abcdef"
  }
}

resource "aws_route53globalresolver_access_token" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Identifier of the access token.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Global Resolver Access Tokens using the `id`. For example:

```terraform
import {
  to = aws_route53globalresolver_access_token.example
  id = "at-1234567890abcdef"
}

resource "aws_route53globalresolver_access_token" "example" {
  ### Configuration omitted for brevity ###
}
```

Using `terraform import`, import Route 53 Global Resolver Access Tokens using the `id`. For example:

```console
% terraform import aws_route53globalresolver_access_token.example at-1234567890abcdef
```
