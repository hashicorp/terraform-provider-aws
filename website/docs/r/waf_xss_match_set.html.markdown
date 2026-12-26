---
subcategory: "WAF Classic"
layout: "aws"
page_title: "AWS: aws_waf_xss_match_set"
description: |-
  Provides a AWS WAF XssMatchSet resource.
---

# Resource: aws_waf_xss_match_set

Provides a WAF XSS Match Set Resource

## Example Usage

```terraform
resource "aws_waf_xss_match_set" "xss_match_set" {
  name = "xss_match_set"

  xss_match_tuples {
    text_transformation = "NONE"

    field_to_match {
      type = "URI"
    }
  }

  xss_match_tuples {
    text_transformation = "NONE"

    field_to_match {
      type = "QUERY_STRING"
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name or description of the XssMatchSet.
* `xss_match_tuples` - (Optional) Parts of web requests to inspect for cross-site scripting attacks. See [`xss_match_tuples` Block](#xss_match_tuples-block) below for details.

### `xss_match_tuples` Block

* `field_to_match` - (Required) Where in a web request to look for cross-site scripting attacks. See [`field_to_match` Block](#field_to_match-block) below for details.
* `text_transformation` - (Required) Text transformations used to eliminate unusual formatting that attackers use in web requests in an effort to bypass AWS WAF. If you specify a transformation, AWS WAF performs the transformation on `field_to_match` before inspecting a request for a match. e.g., `CMD_LINE`, `HTML_ENTITY_DECODE` or `NONE`. See [docs](http://docs.aws.amazon.com/waf/latest/APIReference/API_XssMatchTuple.html#WAF-Type-XssMatchTuple-TextTransformation) for all supported values.

### `field_to_match` Block

* `data` - (Optional) When `type` is `HEADER`, the name of the header to search, e.g., `User-Agent` or `Referer`. If `type` is any other value, omit this field.
* `type` - (Required) Part of the web request that you want AWS WAF to search for a specified string. e.g., `HEADER`, `METHOD` or `BODY`. See [docs](http://docs.aws.amazon.com/waf/latest/APIReference/API_FieldToMatch.html) for all supported values.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN.
* `id` - ID of the WAF XssMatchSet.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import WAF XSS Match Set using their ID. For example:

```terraform
import {
  to = aws_waf_xss_match_set.example
  id = "a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc"
}
```

Using `terraform import`, import WAF XSS Match Set using their ID. For example:

```console
% terraform import aws_waf_xss_match_set.example a1b2c3d4-d5f6-7777-8888-9999aaaabbbbcccc
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `waf:GetXssMatchSet`

### Write (`apply`)

- `waf:CreateXssMatchSet`
- `waf:DeleteXssMatchSet`
- `waf:GetChangeToken`
- `waf:GetXssMatchSet`
- `waf:UpdateXssMatchSet`
