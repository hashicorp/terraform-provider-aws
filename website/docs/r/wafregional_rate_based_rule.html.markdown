---
subcategory: "WAF Classic Regional"
layout: "aws"
page_title: "AWS: aws_wafregional_rate_based_rule"
description: |-
  Provides a AWS WAF Regional rate based rule resource.
---

# Resource: aws_wafregional_rate_based_rule

Provides a WAF Rate Based Rule Resource

## Example Usage

```terraform
resource "aws_wafregional_ipset" "ipset" {
  name = "tfIPSet"

  ip_set_descriptor {
    type  = "IPV4"
    value = "192.0.7.0/24"
  }
}

resource "aws_wafregional_rate_based_rule" "wafrule" {
  depends_on  = [aws_wafregional_ipset.ipset]
  name        = "tfWAFRule"
  metric_name = "tfWAFRule"

  rate_key   = "IP"
  rate_limit = 100

  predicate {
    data_id = aws_wafregional_ipset.ipset.id
    negated = false
    type    = "IPMatch"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `metric_name` - (Required) Name or description for the Amazon CloudWatch metric of this rule.
* `name` - (Required) Name or description of the rule.
* `predicate` - (Optional) Objects to include in a rule. See [`predicate` Block](#predicate-block) below for details.
* `rate_key` - (Required) Valid value is IP.
* `rate_limit` - (Required) Maximum number of requests, which have an identical value in the field specified by the RateKey, allowed in a five-minute period. Minimum value is 100.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `predicate` Block

See the [WAF Documentation](https://docs.aws.amazon.com/waf/latest/APIReference/API_Predicate.html) for more information.

The `predicate` block supports the following arguments:

* `data_id` - (Required) Unique identifier for a predicate in the rule, such as Byte Match Set ID or IPSet ID.
* `negated` - (Required) Set this to `false` if you want to allow, block, or count requests based on the settings in the specified `ByteMatchSet`, `IPSet`, `SqlInjectionMatchSet`, `XssMatchSet`, or `SizeConstraintSet`. For example, if an IPSet includes the IP address `192.0.2.44`, AWS WAF will allow or block requests based on that IP address. If set to `true`, AWS WAF will allow, block, or count requests based on all IP addresses _except_ `192.0.2.44`.
* `type` - (Required) Type of predicate in a rule. Valid values: `ByteMatch`, `GeoMatch`, `IPMatch`, `RegexMatch`, `SizeConstraint`, `SqlInjectionMatch`, or `XssMatch`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the WAF Regional Rate Based Rule.
* `id` - ID of the WAF Regional Rate Based Rule.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import WAF Regional Rate Based Rule using the ID. For example:

```terraform
import {
  to = aws_wafregional_rate_based_rule.wafrule
  id = "a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc"
}
```

Using `terraform import`, import WAF Regional Rate Based Rule using the ID. For example:

```console
% terraform import aws_wafregional_rate_based_rule.wafrule a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `waf-regional:GetRateBasedRule`
- `waf-regional:ListTagsForResource`

### Write (`apply`)

- `waf-regional:CreateRateBasedRule`
- `waf-regional:DeleteRateBasedRule`
- `waf-regional:GetChangeToken`
- `waf-regional:GetRateBasedRule`
- `waf-regional:ListTagsForResource`
- `waf-regional:TagResource`
- `waf-regional:UntagResource`
- `waf-regional:UpdateRateBasedRule`
