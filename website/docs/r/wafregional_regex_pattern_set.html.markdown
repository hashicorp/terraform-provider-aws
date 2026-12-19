---
subcategory: "WAF Classic Regional"
layout: "aws"
page_title: "AWS: aws_wafregional_regex_pattern_set"
description: |-
  Provides a AWS WAF Regional Regex Pattern Set resource.
---

# Resource: aws_wafregional_regex_pattern_set

Provides a WAF Regional Regex Pattern Set Resource

## Example Usage

```terraform
resource "aws_wafregional_regex_pattern_set" "example" {
  name                  = "example"
  regex_pattern_strings = ["one", "two"]
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name or description of the Regex Pattern Set.
* `regex_pattern_strings` - (Optional) List of regular expression (regex) patterns that you want AWS WAF to search for, such as `B[a@]dB[o0]t`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ID of the WAF Regional Regex Pattern Set.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import WAF Regional Regex Pattern Set using the ID. For example:

```terraform
import {
  to = aws_wafregional_regex_pattern_set.example
  id = "a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc"
}
```

Using `terraform import`, import WAF Regional Regex Pattern Set using the ID. For example:

```console
% terraform import aws_wafregional_regex_pattern_set.example a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `waf-regional:GetRegexPatternSet`

### Write (`apply`)

- `waf-regional:CreateRegexPatternSet`
- `waf-regional:DeleteRegexPatternSet`
- `waf-regional:GetChangeToken`
- `waf-regional:GetRegexPatternSet`
- `waf-regional:UpdateRegexPatternSet`
