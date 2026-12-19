---
subcategory: "WAF Classic"
layout: "aws"
page_title: "AWS: aws_waf_regex_pattern_set"
description: |-
  Provides a AWS WAF Regex Pattern Set resource.
---

# Resource: aws_waf_regex_pattern_set

Provides a WAF Regex Pattern Set Resource

## Example Usage

```terraform
resource "aws_waf_regex_pattern_set" "example" {
  name                  = "tf_waf_regex_pattern_set"
  regex_pattern_strings = ["one", "two"]
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name or description of the Regex Pattern Set.
* `regex_pattern_strings` - (Optional) List of regular expression (regex) patterns for AWS WAF to search for, such as `B[a@]dB[o0]t`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN.
* `id` - ID of the WAF Regex Pattern Set.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import AWS WAF Regex Pattern Set using their ID. For example:

```terraform
import {
  to = aws_waf_regex_pattern_set.example
  id = "a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc"
}
```

Using `terraform import`, import AWS WAF Regex Pattern Set using their ID. For example:

```console
% terraform import aws_waf_regex_pattern_set.example a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `waf:GetRegexPatternSet`

### Write (`apply`)

- `waf:CreateRegexPatternSet`
- `waf:DeleteRegexPatternSet`
- `waf:GetChangeToken`
- `waf:GetRegexPatternSet`
- `waf:UpdateRegexPatternSet`
