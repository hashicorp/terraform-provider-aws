---
subcategory: "WAF Classic"
layout: "aws"
page_title: "AWS: aws_waf_regex_match_set"
description: |-
  Provides a AWS WAF Regex Match Set resource.
---

# Resource: aws_waf_regex_match_set

Provides a WAF Regex Match Set Resource

## Example Usage

```terraform
resource "aws_waf_regex_match_set" "example" {
  name = "example"

  regex_match_tuple {
    field_to_match {
      data = "User-Agent"
      type = "HEADER"
    }

    regex_pattern_set_id = aws_waf_regex_pattern_set.example.id
    text_transformation  = "NONE"
  }
}

resource "aws_waf_regex_pattern_set" "example" {
  name                  = "example"
  regex_pattern_strings = ["one", "two"]
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name or description of the Regex Match Set.
* `regex_match_tuple` - (Required) Regular expression pattern to search for in web requests, the location in requests to search, and other settings. See [`regex_match_tuple` Block](#regex_match_tuple-block) below for details.

### `regex_match_tuple` Block

* `field_to_match` - (Required) Part of a web request to search, such as a specified header or a query string. See [`field_to_match` Block](#field_to_match-block) below for details.
* `regex_pattern_set_id` - (Required) ID of a [Regex Pattern Set](/docs/providers/aws/r/waf_regex_pattern_set.html).
* `text_transformation` - (Required) Text transformations used to eliminate unusual formatting that attackers use in web requests in an effort to bypass AWS WAF. e.g., `CMD_LINE`, `HTML_ENTITY_DECODE` or `NONE`. See [docs](http://docs.aws.amazon.com/waf/latest/APIReference/API_ByteMatchTuple.html#WAF-Type-ByteMatchTuple-TextTransformation) for all supported values.

### `field_to_match` Block

* `data` - (Optional) When `type` is `HEADER`, the name of the header to search, e.g., `User-Agent` or `Referer`. If `type` is any other value, omit this field.
* `type` - (Required) Part of the web request that you want AWS WAF to search for a specified string. e.g., `HEADER`, `METHOD` or `BODY`. See [docs](http://docs.aws.amazon.com/waf/latest/APIReference/API_FieldToMatch.html) for all supported values.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN.
* `id` - ID of the WAF Regex Match Set.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import WAF Regex Match Set using their ID. For example:

```terraform
import {
  to = aws_waf_regex_match_set.example
  id = "a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc"
}
```

Using `terraform import`, import WAF Regex Match Set using their ID. For example:

```console
% terraform import aws_waf_regex_match_set.example a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `waf:GetRegexMatchSet`

### Write (`apply`)

- `waf:CreateRegexMatchSet`
- `waf:DeleteRegexMatchSet`
- `waf:GetChangeToken`
- `waf:GetRegexMatchSet`
- `waf:UpdateRegexMatchSet`
