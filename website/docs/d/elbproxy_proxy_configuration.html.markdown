---
subcategory: "ELB for Envoy"
layout: "aws"
page_title: "AWS: aws_elbproxy_proxy_configuration"
description: |-
  Provides the Envoy configuration content of an AWS ELB for Envoy proxy.
---

# Data Source: aws_elbproxy_proxy_configuration

Provides the Envoy configuration content of an AWS ELB for Envoy proxy.

Reading configuration content requires permission for the `GetProxyConfigurationContents` API operation, which is granted separately from read access to the proxy's metadata.

~> **NOTE:** `file` and `archive_base64` are marked sensitive, so Terraform hides them in plan and apply output. They are still stored in plain text in the Terraform state. To print a value, wrap it in [`nonsensitive()`](https://developer.hashicorp.com/terraform/language/functions/nonsensitive).

## Example Usage

### Basic Usage

```terraform
data "aws_elbproxy_proxy_configuration" "example" {
  arn = "arn:aws:elasticloadbalancing:us-west-2:123456789012:proxy/example:0123456789abcdef"
}
```

### Include the Configuration Archive

```terraform
data "aws_elbproxy_proxy_configuration" "example" {
  arn             = "arn:aws:elasticloadbalancing:us-west-2:123456789012:proxy/example:0123456789abcdef"
  include_archive = true
}
```

## Argument Reference

This data source supports the following arguments:

* `arn` - (Required) ARN of the proxy.
* `include_archive` - (Optional) Whether to retrieve the configuration archive. The archive can be up to 50 MiB, and it is stored in the Terraform state when retrieved. Defaults to `false`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `archive_base64` - Base64-encoded configuration archive. Set only when `include_archive` is `true` and the proxy has an archive. Sensitive.
* `file` - Envoy configuration file (YAML). Sensitive.
