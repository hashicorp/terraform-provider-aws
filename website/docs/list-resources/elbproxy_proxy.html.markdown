---
subcategory: "ELB for Envoy"
layout: "aws"
page_title: "AWS: aws_elbproxy_proxy"
description: |-
  Lists ELB for Envoy proxies.
---

# List Resource: aws_elbproxy_proxy

Lists ELB for Envoy proxies.

## Example Usage

```terraform
list "aws_elbproxy_proxy" "example" {
  provider = aws
}
```

## Argument Reference

This list resource supports the following arguments:

* `region` - (Optional) Region to query. Defaults to provider region.
