---
subcategory: "Route 53 Resolver"
layout: "aws"
page_title: "AWS: aws_route53_resolver_firewall_rule_domains"
description: |-
  Lists the domains of a Route 53 Resolver DNS Firewall AutoAllowlist rule.
---

# Data Source: aws_route53_resolver_firewall_rule_domains

Lists the domains of a Route 53 Resolver DNS Firewall AutoAllowlist rule. Query by `firewall_threat_protection_id` to read the rule's review queue: domains that DNS Firewall observed, allowed or denied, with request counts. Query by `firewall_domain_list_id` to read the domains in the rule's managed domain list, which is the allowlist the rule enforces.

## Example Usage

### Review Queue

```terraform
data "aws_route53_resolver_firewall_rule_domains" "observed" {
  firewall_rule_group_id        = aws_route53_resolver_firewall_rule.example.firewall_rule_group_id
  firewall_threat_protection_id = aws_route53_resolver_firewall_rule.example.firewall_threat_protection_id
  domain_status                 = "OBSERVED"
  sort_by                       = "TOTAL_REQUESTS"
}

output "observed" {
  value = [for d in data.aws_route53_resolver_firewall_rule_domains.observed.domains : "${d.domain_name} (${d.total_requests})"]
}
```

### Enforced Allowlist

```terraform
data "aws_route53_resolver_firewall_rule_domains" "allowed" {
  firewall_rule_group_id  = aws_route53_resolver_firewall_rule.example.firewall_rule_group_id
  firewall_domain_list_id = aws_route53_resolver_firewall_rule.example.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
}
```

## Argument Reference

The following arguments are required:

* `firewall_rule_group_id` - (Required) ID of the firewall rule group that contains the AutoAllowlist rule.

The following arguments are optional:

* `domain_name_filter` - (Optional) Returns only the domains whose name contains this substring. Requires `firewall_threat_protection_id`.
* `domain_status` - (Optional) Review status of the domains to return. Valid values are `OBSERVED`, `ALLOWED` and `DENIED`. Defaults to `OBSERVED`. Requires `firewall_threat_protection_id`.
* `firewall_domain_list_id` - (Optional) ID of the rule's managed domain list, from the rule's `auto_allowlist_firewall_domain_list_id` attribute. Exactly one of `firewall_domain_list_id` or `firewall_threat_protection_id` must be specified.
* `firewall_threat_protection_id` - (Optional) ID of the AutoAllowlist rule, from the rule's `firewall_threat_protection_id` attribute. Exactly one of `firewall_domain_list_id` or `firewall_threat_protection_id` must be specified.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `sort_by` - (Optional) Attribute to sort the domains by. Valid values are `TIME_ADDED`, `DAILY_TOTAL` and `TOTAL_REQUESTS`. Defaults to `TIME_ADDED`. Requires `firewall_threat_protection_id`.
* `sort_order` - (Optional) Sort direction. Valid values are `ASC` and `DESC`. Defaults to `DESC`. Requires `firewall_threat_protection_id`.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `domains` - List of domains. See [`domains`](#domains-block) below.

### `domains` Block

When querying by `firewall_domain_list_id`, only `domain_name` is set.

* `added_time` - Date and time, in RFC 3339 format, when the domain was first observed.
* `domain_name` - Domain name.
* `domain_status` - Review status of the domain: `OBSERVED`, `ALLOWED` or `DENIED`.
* `last_24_hour_requests` - Number of DNS requests for the domain in the last 24 hours.
* `total_requests` - Total number of DNS requests for the domain since it was first observed.
