---
subcategory: "Route 53 Resolver"
layout: "aws"
page_title: "AWS: aws_route53_resolver_firewall_rule"
description: |-
  Provides a Route 53 Resolver DNS Firewall rule resource.
---

# Resource: aws_route53_resolver_firewall_rule

Provides a Route 53 Resolver DNS Firewall rule resource.

## Example Usage

### Domain List Rule

```terraform
resource "aws_route53_resolver_firewall_domain_list" "example" {
  name    = "example"
  domains = ["example.com"]
  tags    = {}
}

resource "aws_route53_resolver_firewall_rule_group" "example" {
  name = "example"
  tags = {}
}

resource "aws_route53_resolver_firewall_rule" "example" {
  name                    = "example"
  action                  = "BLOCK"
  block_override_dns_type = "CNAME"
  block_override_domain   = "example.com"
  block_override_ttl      = 1
  block_response          = "OVERRIDE"
  firewall_domain_list_id = aws_route53_resolver_firewall_domain_list.example.id
  firewall_rule_group_id  = aws_route53_resolver_firewall_rule_group.example.id
  priority                = 100
}
```

### DNS Firewall Advanced Rule

```terraform
resource "aws_route53_resolver_firewall_rule_group" "example" {
  name = "example"
  tags = {}
}

resource "aws_route53_resolver_firewall_rule" "example" {
  name                   = "block-dga"
  action                 = "BLOCK"
  block_response         = "NODATA"
  firewall_rule_group_id = aws_route53_resolver_firewall_rule_group.example.id
  dns_threat_protection  = "DGA"
  confidence_threshold   = "HIGH"
  priority               = 100
}
```

### AutoAllowlist Rule

An AutoAllowlist rule allows the domains on a list that DNS Firewall manages for it. DNS Firewall lists domains for review, without allowing them, from the look-back window and from queries that a later `BLOCK` rule blocks (`ALERT` rules don't count). Follow the rule with a block-all rule that depends on it, and seed AWS service endpoints with `import_from_firewall_domain_list_id`. Destroying the rule deletes the managed list and every approved domain, so use `prevent_destroy`.

```terraform
resource "aws_route53_resolver_firewall_rule_group" "example" {
  name = "example"
}

resource "aws_route53_resolver_firewall_domain_list" "seed" {
  name    = "example-seed"
  domains = ["*.amazonaws.com."]
}

resource "aws_route53_resolver_firewall_rule" "allowlist" {
  name                   = "example-allowlist"
  action                 = "ALLOW"
  firewall_rule_group_id = aws_route53_resolver_firewall_rule_group.example.id
  priority               = 100

  firewall_rule_type {
    auto_allowlist {
      initial_data_timeframe_hours        = 24
      import_from_firewall_domain_list_id = aws_route53_resolver_firewall_domain_list.seed.id
    }
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "aws_route53_resolver_firewall_domain_list" "all" {
  name    = "example-all"
  domains = ["*."]
}

resource "aws_route53_resolver_firewall_rule" "block_all" {
  name                    = "example-block-all"
  action                  = "BLOCK"
  block_response          = "NODATA"
  firewall_domain_list_id = aws_route53_resolver_firewall_domain_list.all.id
  firewall_rule_group_id  = aws_route53_resolver_firewall_rule_group.example.id
  priority                = 200

  depends_on = [aws_route53_resolver_firewall_rule.allowlist]
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Required) A name that lets you identify the rule, to manage and use it.
* `action` - (Required) The action that DNS Firewall should take on a DNS query when it matches one of the domains in the rule's domain list, or a threat in a DNS Firewall Advanced rule. Valid values: `ALLOW`, `BLOCK`, `ALERT`. Note: `ALLOW` is not valid for DNS Firewall Advanced rules.
* `block_override_dns_type` - (Required if `block_response` is `OVERRIDE`) The DNS record's type. This determines the format of the record value that you provided in BlockOverrideDomain. Value values: `CNAME`.
* `block_override_domain` - (Required if `block_response` is `OVERRIDE`) The custom DNS record to send back in response to the query.
* `block_override_ttl` - (Required if `block_response` is `OVERRIDE`) The recommended amount of time, in seconds, for the DNS resolver or web browser to cache the provided override record. Minimum value of 0. Maximum value of 604800.
* `block_response` - (Required if `action` is `BLOCK`) The way that you want DNS Firewall to block the request. Valid values: `NODATA`, `NXDOMAIN`, `OVERRIDE`.
* `confidence_threshold` - (Optional) The confidence threshold for DNS Firewall Advanced rules. You must provide this value when creating a DNS Firewall Advanced rule. Valid values: `LOW`, `MEDIUM`, `HIGH`. Conflicts with `firewall_domain_list_id`.
* `dns_threat_protection` - (Optional) The type of DNS Firewall Advanced rule. You must provide this value when creating a DNS Firewall Advanced rule. Valid values: `DGA`, `DICTIONARY_DGA`, `DNS_TUNNELING`. Conflicts with `firewall_domain_list_id`.
* `firewall_domain_list_id` - (Optional) The ID of the domain list that you want to use in the rule. Required for standard rules. Conflicts with `dns_threat_protection` and `confidence_threshold`.
* `firewall_domain_redirection_action` - (Optional) Evaluate DNS redirection in the DNS redirection chain, such as CNAME, DNAME, ot ALIAS. Valid values are `INSPECT_REDIRECTION_DOMAIN` and `TRUST_REDIRECTION_DOMAIN`. Default value is `INSPECT_REDIRECTION_DOMAIN`.
* `firewall_rule_group_id` - (Required) The unique identifier of the firewall rule group where you want to create the rule.
* `firewall_rule_type` - (Optional) Rule type configuration. Changing it replaces the rule. See [`firewall_rule_type`](#firewall_rule_type) below. With `firewall_rule_type`, `action` must be `ALLOW`, and you can't set `block_override_dns_type`, `block_override_domain`, `block_override_ttl`, `block_response`, `confidence_threshold`, `dns_threat_protection`, `firewall_domain_list_id`, `firewall_domain_redirection_action` or `q_type`.
* `priority` - (Required) The setting that determines the processing order of the rule in the rule group. DNS Firewall processes the rules in a rule group by order of priority, starting from the lowest setting.
* `q_type` - (Optional) The query type you want the rule to evaluate. Additional details can be found [here](https://en.wikipedia.org/wiki/List_of_DNS_record_types)

### `firewall_rule_type`

* `auto_allowlist` - (Required) Configures the rule as an AutoAllowlist rule. See [`auto_allowlist`](#auto_allowlist) below.

### `auto_allowlist`

* `import_from_firewall_domain_list_id` - (Optional) ID of a domain list whose domains DNS Firewall copies into the managed list when it creates the rule. The list must be a standard domain list in the same account and Region, with status `COMPLETE`. DNS Firewall reads it only at creation, so later changes to it are not copied.
* `initial_data_timeframe_hours` - (Required) Look-back window, in hours, of DNS traffic that DNS Firewall reads to list domains for review when it creates the rule. Valid values are from `1` to `168`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - The ID of the rule.
* `firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id` - ID of the domain list that DNS Firewall creates and manages for an AutoAllowlist rule. DNS Firewall names it `AutoAllowlist - ` followed by the rule name, renames it with the rule, and deletes it with the rule.
* `firewall_threat_protection_id` - The ID of the DNS Firewall Advanced rule. Set for DNS Firewall Advanced rules and AutoAllowlist rules.
* `status` - Status of the rule. DNS Firewall reports it for AutoAllowlist rules, which are `CREATING` until DNS Firewall has read the look-back window and `COMPLETE` after.
* `status_message` - Reason for the status of the rule, when it is `CREATION_FAILED`.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`) How long to wait for an AutoAllowlist rule to finish reading the look-back window. A rule group that many VPCs use can take hours. If the wait times out, Terraform marks the rule as tainted although DNS Firewall keeps building it; run `terraform untaint` to keep it instead of replacing it.
* `delete` - (Default `5m`) How long to wait for DNS Firewall to delete the managed domain list of an AutoAllowlist rule.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route 53 Resolver DNS Firewall rules using the Route 53 Resolver DNS Firewall rule group ID and domain list ID (for standard rules) or threat protection ID (for advanced and AutoAllowlist rules) separated by ':'. For example:

Standard rule:

```terraform
import {
  to = aws_route53_resolver_firewall_rule.example
  id = "rslvr-frg-0123456789abcdef:rslvr-fdl-0123456789abcdef"
}
```

DNS Firewall Advanced or AutoAllowlist rule:

```terraform
import {
  to = aws_route53_resolver_firewall_rule.example
  id = "rslvr-frg-0123456789abcdef:rslvr-ftp-0123456789abcdef"
}
```

Using `terraform import`, import Route 53 Resolver DNS Firewall rules using the Route 53 Resolver DNS Firewall rule group ID and domain list ID (for standard rules) or threat protection ID (for advanced and AutoAllowlist rules) separated by ':'. For example:

```console
% terraform import aws_route53_resolver_firewall_rule.example rslvr-frg-0123456789abcdef:rslvr-fdl-0123456789abcdef
```
