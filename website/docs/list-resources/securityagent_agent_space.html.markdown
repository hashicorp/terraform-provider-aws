---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_agent_space"
description: |-
  Lists AWS Security Agent Agent Spaces.
---

# List Resource: aws_securityagent_agent_space

Lists AWS Security Agent Agent Spaces.

## Example Usage

### Basic Usage

```terraform
list "aws_securityagent_agent_space" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
