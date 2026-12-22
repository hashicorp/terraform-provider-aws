---
subcategory: "Agent Registry"
layout: "aws"
page_title: "AWS: aws_agentregistry_registry_record"
description: |-
  Lists Agent Registry registry record resources.
---

# List Resource: aws_agentregistry_registry_record

Lists Agent Registry registry record resources.

## Example Usage

```terraform
list "aws_agentregistry_registry_record" "example" {
  provider = aws

  config {
    registry_id = aws_agentregistry_registry.example.registry_id
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
* `registry_id` - (Required) ID or ARN of the registry whose records are listed.
