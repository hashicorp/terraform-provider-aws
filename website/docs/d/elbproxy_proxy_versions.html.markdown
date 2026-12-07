---
subcategory: "ELB for Envoy"
layout: "aws"
page_title: "AWS: aws_elbproxy_proxy_versions"
description: |-
  Lists the proxy software versions available for AWS ELB for Envoy proxies.
---

# Data Source: aws_elbproxy_proxy_versions

Lists the proxy software versions available for AWS ELB for Envoy proxies of a given type. Use it to choose a valid `proxy_version` for [`aws_elbproxy_proxy`](/docs/providers/aws/r/elbproxy_proxy.html).

## Example Usage

### Basic Usage

```terraform
data "aws_elbproxy_proxy_versions" "example" {
  type = "envoy"
}

output "envoy_versions" {
  value = data.aws_elbproxy_proxy_versions.example.proxy_versions[*].version
}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `type` - (Required) Type of proxy. Valid values: `envoy`.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `proxy_versions` - List of available proxy versions. See [`proxy_versions` Block](#proxy_versions-block) below.

### `proxy_versions` Block

* `type` - Type of proxy.
* `version` - Proxy software version, in `major.minor` format.
