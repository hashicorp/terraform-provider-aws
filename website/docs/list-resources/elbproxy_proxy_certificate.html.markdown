---
subcategory: "ELB for Envoy"
layout: "aws"
page_title: "AWS: aws_elbproxy_proxy_certificate"
description: |-
  Lists the ACM certificates associated with an ELB for Envoy proxy.
---

# List Resource: aws_elbproxy_proxy_certificate

Lists the ACM certificates associated with an ELB for Envoy proxy.

## Example Usage

```terraform
list "aws_elbproxy_proxy_certificate" "example" {
  provider = aws

  config {
    proxy_arn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:proxy/example:0123456789abcdef"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `proxy_arn` - (Required) ARN of the proxy whose certificate associations are listed.
* `region` - (Optional) Region to query. Defaults to provider region.
