---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_application"
description: |-
  Lists AWS Security Agent Applications.
---

# List Resource: aws_securityagent_application

Lists AWS Security Agent Applications.

## Example Usage

### Basic Usage

```terraform
list "aws_securityagent_application" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
