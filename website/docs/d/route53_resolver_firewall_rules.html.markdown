---
subcategory: "Route 53 Resolver"
layout: "aws"
page_title: "AWS: aws_route53_resolver_firewall_rules"
description: |-
    Provides details about rules in a specific Route53 Resolver Firewall rule group.
---

# Data Source: aws_route53_resolver_firewall_rules

`aws_route53_resolver_firewall_rules` Provides details about rules in a specific Route53 Resolver Firewall rule group.

## Example Usage

The following example shows how to get Route53 Resolver Firewall rules based on its associated firewall group ID.

```terraform
data "aws_route53_resolver_firewall_rules" "example" {
  firewall_rule_group_id = aws_route53_resolver_firewall_rule_group.example.id
}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `firewall_rule_group_id` - (Required) The unique identifier of the firewall rule group that you want to retrieve the rules for.
* `action` - (Optional) The action that DNS Firewall should take on a DNS query when it matches one of the domains in the rule's domain list.
* `priority` - (Optional) The setting that determines the processing order of the rules in a rule group.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `firewall_rules` - List with information about the firewall rules. See details below.

### firewall_rules

* `action` - The action that DNS Firewall should take on a DNS query when it matches one of the domains in the rule's domain list, or a threat in a DNS Firewall Advanced rule.
* `block_override_dns_type` - The DNS record's type.
* `block_override_domain` - The custom DNS record to send back in response to the query.
* `block_override_ttl` - The recommended amount of time, in seconds, for the DNS resolver or web browser to cache the provided override record.
* `block_response` - The way that you want DNS Firewall to block the request.
* `confidence_threshold` - The confidence threshold for DNS Firewall Advanced rules.
* `creation_time` - The date and time that the rule was created, in Unix time format and Coordinated Universal Time (UTC).
* `creator_request_id` - A unique string defined by you to identify the request.
* `dns_threat_protection` - The type of DNS Firewall Advanced rule.
* `firewall_domain_list_id` - The ID of the domain list that's used in the rule.
* `firewall_domain_redirection_action` - How DNS Firewall evaluates DNS redirection in the DNS redirection chain.
* `firewall_rule_group_id` - The unique identifier of the firewall rule group.
* `firewall_threat_protection_id` - The ID of the DNS Firewall Advanced rule.
* `modification_time` - The date and time that the rule was last modified, in Unix time format and Coordinated Universal Time (UTC).
* `name` - The name of the rule.
* `priority` - The priority of the rule in the rule group.
* `q_type` - The DNS query type that the rule evaluates.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `route53resolver:ListFirewallRules`
