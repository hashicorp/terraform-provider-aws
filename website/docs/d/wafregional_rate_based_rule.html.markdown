---
subcategory: "WAF Classic Regional"
layout: "aws"
page_title: "AWS: aws_wafregional_rate_based_rule"
description: |-
  Retrieves an AWS WAF Regional rate based rule id.
---

# Data Source: aws_wafregional_rate_based_rule

`aws_wafregional_rate_based_rule` Retrieves a WAF Regional Rate Based Rule Resource ID.

## Example Usage

```terraform
data "aws_wafregional_rate_based_rule" "example" {
  name = "tfWAFRegionalRateBasedRule"
}
```

## Argument Reference

This data source supports the following arguments:

* `name` - (Required) Name of the WAF Regional rate based rule.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `id` - ID of the WAF Regional rate based rule.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `waf-regional:ListRateBasedRules`
