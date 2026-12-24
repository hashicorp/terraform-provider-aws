---
subcategory: "Route 53 Resolver"
layout: "aws"
page_title: "AWS: aws_route53_resolver_firewall_auto_allowlist_domain"
description: |-
  Manages a domain on the managed domain list of a Route 53 Resolver DNS Firewall AutoAllowlist rule.
---

# Resource: aws_route53_resolver_firewall_auto_allowlist_domain

Manages a domain on the managed domain list of a Route 53 Resolver DNS Firewall AutoAllowlist rule. Adding a domain approves it: the rule allows queries for it, and an observed domain in the rule's review queue is marked as allowed. Destroying the resource removes the domain from the list, so the rule no longer allows it unless a wildcard entry on the list still matches it.

~> **NOTE:** The domains that an AutoAllowlist rule copies from `import_from_firewall_domain_list_id` are already on its managed domain list. Creating this resource for one of them fails; import it instead.

## Example Usage

### Basic Usage

```terraform
resource "aws_route53_resolver_firewall_auto_allowlist_domain" "example" {
  firewall_domain_list_id = aws_route53_resolver_firewall_rule.example.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
  domain                  = "api.github.com"
}
```

### Approve Observed Domains

Use the [`aws_route53_resolver_firewall_rule_domains`](/docs/providers/aws/d/route53_resolver_firewall_rule_domains.html) data source to read the rule's review queue and approve the domains it observed.

```terraform
data "aws_route53_resolver_firewall_rule_domains" "observed" {
  firewall_rule_group_id        = aws_route53_resolver_firewall_rule.example.firewall_rule_group_id
  firewall_threat_protection_id = aws_route53_resolver_firewall_rule.example.firewall_threat_protection_id
  domain_status                 = "OBSERVED"
  domain_name_filter            = "example.com"
}

resource "aws_route53_resolver_firewall_auto_allowlist_domain" "example" {
  for_each = toset([for d in data.aws_route53_resolver_firewall_rule_domains.observed.domains : d.domain_name])

  firewall_domain_list_id = aws_route53_resolver_firewall_rule.example.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
  domain                  = each.value
}
```

## Argument Reference

The following arguments are required:

* `domain` - (Required) Domain to allow. Can start with `*.` to allow all subdomains. DNS Firewall stores the domain in lowercase with a trailing dot; the value as configured is kept in state.
* `firewall_domain_list_id` - (Required) ID of the AutoAllowlist rule's managed domain list, from the rule's `auto_allowlist_firewall_domain_list_id` attribute.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_route53_resolver_firewall_auto_allowlist_domain.example
  identity = {
    firewall_domain_list_id = "rslvr-fdl-0123456789abcdef"
    domain                  = "api.github.com"
  }
}

resource "aws_route53_resolver_firewall_auto_allowlist_domain" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `domain` (String) Domain on the managed domain list.
* `firewall_domain_list_id` (String) ID of the managed domain list.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Resolver DNS Firewall AutoAllowlist domains using the managed domain list ID and the domain separated by a comma (`,`). For example:

```terraform
import {
  to = aws_route53_resolver_firewall_auto_allowlist_domain.example
  id = "rslvr-fdl-0123456789abcdef,api.github.com"
}
```

Using `terraform import`, import Route 53 Resolver DNS Firewall AutoAllowlist domains using the managed domain list ID and the domain separated by a comma (`,`). For example:

```console
% terraform import aws_route53_resolver_firewall_auto_allowlist_domain.example rslvr-fdl-0123456789abcdef,api.github.com
```
