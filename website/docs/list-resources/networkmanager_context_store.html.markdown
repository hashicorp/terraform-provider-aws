---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_context_store"
description: |-
  Lists Network Manager Context Store resources.
---

# List Resource: aws_networkmanager_context_store

Lists Network Manager Context Store resources.

## Example Usage

### Basic Usage

```terraform
list "aws_networkmanager_context_store" "example" {
  provider = aws
}
```

### Filter by Global Network

```terraform
list "aws_networkmanager_context_store" "example" {
  provider = aws

  config {
    global_network_id = aws_networkmanager_global_network.example.id
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `global_network_id` - (Optional) ID of the global network to list context stores from.
