---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_context_store_association"
description: |-
  Lists Network Manager Context Store Association resources for a context store.
---

# List Resource: aws_networkmanager_context_store_association

Lists Network Manager Context Store Association resources for a context store.

## Example Usage

### Basic Usage

```terraform
list "aws_networkmanager_context_store_association" "example" {
  provider = aws

  config {
    context_store_id = aws_networkmanager_context_store.example.id
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `context_store_id` - (Required) ID of the context store whose transit gateway associations to list.
