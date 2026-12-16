---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_target_domain"
description: |-
  Lists AWS Security Agent Target Domains.
---

# List Resource: aws_securityagent_target_domain

Lists AWS Security Agent Target Domains.

## Example Usage

### Basic Usage

```terraform
list "aws_securityagent_target_domain" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
