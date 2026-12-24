---
subcategory: "Route 53 Resolver"
layout: "aws"
page_title: "AWS: aws_route53_resolver_update_firewall_domains"
description: |-
  Adds, removes or denies domains on a Route 53 Resolver DNS Firewall domain list.
---

# Action: aws_route53_resolver_update_firewall_domains

Adds, removes or denies domains on a Route 53 Resolver DNS Firewall domain list. Use it on the managed domain list of an AutoAllowlist rule to approve observed domains in bulk, or to deny the observed domains you don't want to allow.

The action changes only the domains you list, and it can be triggered again safely: `ADD` skips domains already on the list and `REMOVE` skips domains that aren't on it. `DENY` is always sent.

~> **NOTE:** Manage each domain either with this action or with [`aws_route53_resolver_firewall_auto_allowlist_domain`](/docs/providers/aws/r/route53_resolver_firewall_auto_allowlist_domain.html), not both. A domain you remove or deny with this action is added back the next time Terraform applies a resource that manages it.

## Example Usage

### Deny Observed Domains

```terraform
action "aws_route53_resolver_update_firewall_domains" "deny" {
  config {
    firewall_domain_list_id = aws_route53_resolver_firewall_rule.example.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
    operation               = "DENY"
    domains                 = ["tracker.example.com", "ads.example.net"]
  }
}

resource "terraform_data" "review" {
  input = var.review_round

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_route53_resolver_update_firewall_domains.deny]
    }
  }
}
```

### Approve Observed Domains

```terraform
action "aws_route53_resolver_update_firewall_domains" "approve" {
  config {
    firewall_domain_list_id = aws_route53_resolver_firewall_rule.example.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
    operation               = "ADD"
    domains                 = var.approved_domains
  }
}
```

Run it on its own with `terraform apply -invoke=action.aws_route53_resolver_update_firewall_domains.approve`.

## Argument Reference

This action supports the following arguments:

* `domains` - (Required) Set of 1 to 1000 domains to update. Each domain can start with `*.`, except with `DENY`.
* `firewall_domain_list_id` - (Required) ID of the firewall domain list to update. For an AutoAllowlist rule, use the rule's `auto_allowlist_firewall_domain_list_id` attribute.
* `operation` - (Required) Update to make. Valid values are `ADD`, `REMOVE` and `DENY`. `DENY` applies to the managed domain list of an AutoAllowlist rule: it removes the domains from the list and records them as denied.
* `region` - (Optional) Region where this action will be [invoked](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Timeouts

Configuration options:

* `invoke` - (Default `10m`)
