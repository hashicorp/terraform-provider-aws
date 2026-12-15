---
subcategory: "Continuum"
layout: "aws"
page_title: "AWS: aws_continuum_collector"
description: |-
  Lists Continuum Collector resources.
---

# List Resource: aws_continuum_collector

Lists Continuum Collector resources.

## Example Usage

```terraform
list "aws_continuum_collector" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
