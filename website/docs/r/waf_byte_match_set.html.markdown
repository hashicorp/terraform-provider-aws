---
subcategory: "WAF Classic"
layout: "aws"
page_title: "AWS: aws_waf_byte_match_set"
description: |-
  Provides a AWS WAF Byte Match Set resource.
---

# Resource: aws_waf_byte_match_set

Provides a WAF Byte Match Set Resource

## Example Usage

```terraform
resource "aws_waf_byte_match_set" "byte_set" {
  name = "tf_waf_byte_match_set"

  byte_match_tuples {
    text_transformation   = "NONE"
    target_string         = "badrefer1"
    positional_constraint = "CONTAINS"

    field_to_match {
      type = "HEADER"
      data = "referer"
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `byte_match_tuples` - (Optional) Settings for the bytes (typically a string that corresponds with ASCII characters) to search for in web requests, the location in requests to search, and other settings. See [`byte_match_tuples` Block](#byte_match_tuples-block) below for details.
* `name` - (Required) Name or description of the Byte Match Set.

### `byte_match_tuples` Block

* `field_to_match` - (Required) Part of a web request to search, such as a specified header or a query string. See [`field_to_match` Block](#field_to_match-block) below for details.
* `positional_constraint` - (Required) Within the portion of a web request to search (for example, in the query string, if any), where to search. e.g., `CONTAINS`, `CONTAINS_WORD` or `EXACTLY`. See [docs](http://docs.aws.amazon.com/waf/latest/APIReference/API_ByteMatchTuple.html#WAF-Type-ByteMatchTuple-PositionalConstraint) for all supported values.
* `target_string` - (Optional) Value to search for within the field specified by `field_to_match`, e.g., `badrefer1`. See [docs](https://docs.aws.amazon.com/waf/latest/APIReference/API_waf_ByteMatchTuple.html) for all supported values.
* `text_transformation` - (Required) Text transformations used to eliminate unusual formatting that attackers use in web requests in an effort to bypass AWS WAF. If you specify a transformation, AWS WAF performs the transformation on `target_string` before inspecting a request for a match. e.g., `CMD_LINE`, `HTML_ENTITY_DECODE` or `NONE`. See [docs](http://docs.aws.amazon.com/waf/latest/APIReference/API_ByteMatchTuple.html#WAF-Type-ByteMatchTuple-TextTransformation) for all supported values.

### `field_to_match` Block

* `data` - (Optional) When `type` is `HEADER`, the name of the header to search, e.g., `User-Agent` or `Referer`. If `type` is any other value, omit this field.
* `type` - (Required) Part of the web request that you want AWS WAF to search for a specified string. e.g., `HEADER`, `METHOD` or `BODY`. See [docs](http://docs.aws.amazon.com/waf/latest/APIReference/API_FieldToMatch.html) for all supported values.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Byte Match Set.
* `id` - ID of the WAF Byte Match Set.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import WAF Byte Match Set using the ID. For example:

```terraform
import {
  to = aws_waf_byte_match_set.byte_set
  id = "a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc"
}
```

Using `terraform import`, import WAF Byte Match Set using the ID. For example:

```console
% terraform import aws_waf_byte_match_set.byte_set a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `waf:GetByteMatchSet`

### Write (`apply`)

- `waf:CreateByteMatchSet`
- `waf:DeleteByteMatchSet`
- `waf:GetByteMatchSet`
- `waf:GetChangeToken`
- `waf:UpdateByteMatchSet`
