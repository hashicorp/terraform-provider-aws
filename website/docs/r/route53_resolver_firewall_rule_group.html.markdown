---
subcategory: "Route 53 Resolver"
layout: "aws"
page_title: "AWS: aws_route53_resolver_firewall_rule_group"
description: |-
  Provides a Route 53 Resolver DNS Firewall rule group resource.
---

# Resource: aws_route53_resolver_firewall_rule_group

Provides a Route 53 Resolver DNS Firewall rule group resource.

## Example Usage

```terraform
resource "aws_route53_resolver_firewall_rule_group" "example" {
  name = "example"
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Required) A name that lets you identify the rule group, to manage and use it.
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the rule group.
* `id` - The ID of the rule group.
* `owner_id` - The AWS account ID for the account that created the rule group. When a rule group is shared with your account, this is the account that has shared the rule group with you.
* `share_status` - Whether the rule group is shared with other AWS accounts, or was shared with the current account by another AWS account. Sharing is configured through AWS Resource Access Manager (AWS RAM). Valid values: `NOT_SHARED`, `SHARED_BY_ME`, `SHARED_WITH_ME`
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import  Route 53 Resolver DNS Firewall rule groups using the Route 53 Resolver DNS Firewall rule group ID. For example:

```terraform
import {
  to = aws_route53_resolver_firewall_rule_group.example
  id = "rslvr-frg-0123456789abcdef"
}
```

Using `terraform import`, import  Route 53 Resolver DNS Firewall rule groups using the Route 53 Resolver DNS Firewall rule group ID. For example:

```console
% terraform import aws_route53_resolver_firewall_rule_group.example rslvr-frg-0123456789abcdef
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `route53resolver:AssociateFirewallRuleGroupWithService`
- `route53resolver:GetFirewallRuleGroup`
- `route53resolver:ListTagsForResource`

### Write (`apply`)

- `route53resolver:AssociateFirewallRuleGroupWithService`
- `route53resolver:CreateFirewallRuleGroup`
- `route53resolver:DeleteFirewallRuleGroup`
- `route53resolver:GetFirewallRuleGroup`
- `route53resolver:ListTagsForResource`
- `route53resolver:TagResource`
- `route53resolver:UntagResource`
