---
subcategory: "ELB for Envoy"
layout: "aws"
page_title: "AWS: aws_elbproxy_proxy"
description: |-
  Provides details about an AWS ELB for Envoy proxy.
---

# Data Source: aws_elbproxy_proxy

Provides details about an AWS ELB for Envoy proxy. The Envoy configuration content is not returned, only its metadata.

## Example Usage

### Basic Usage

```terraform
data "aws_elbproxy_proxy" "example" {
  arn = "arn:aws:elasticloadbalancing:us-west-2:123456789012:proxy/example:0123456789abcdef"
}
```

## Argument Reference

This data source supports the following arguments:

* `arn` - (Required) ARN of the proxy.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `certificate_arns` - Set of ARNs of the ACM certificates associated with the proxy.
* `configuration_metadata` - Metadata of the proxy's Envoy configuration. See [`configuration_metadata` Block](#configuration_metadata-block) below.
* `created_at` - Time the proxy was created, in RFC3339 format.
* `customer_kms_key_arn` - ARN of the AWS KMS customer managed key that encrypts the proxy configuration. Not set when the proxy uses an AWS owned key.
* `ddos_protection_syn_cookie_mode` - SYN cookie mode for DDoS protection.
* `deletion_protection_enabled` - Whether deletion protection is enabled.
* `dns_name` - DNS name of the proxy.
* `envoy_component_log_level` - Log levels for individual Envoy components, in Envoy's `component:level` format. Not set when no component log levels are configured.
* `envoy_log_level` - Envoy log level.
* `name` - Name of the proxy.
* `network_configuration` - Network configuration of the proxy. See [`network_configuration` Block](#network_configuration-block) below.
* `proxy_version` - Envoy version that the proxy runs.
* `role_arn` - ARN of the IAM role that ELB for Envoy assumes for the proxy.
* `status` - Status of the proxy.
* `tags` - Map of tags assigned to the proxy.
* `type` - Type of proxy.
* `waf_fail_open_enabled` - Whether requests are allowed when the proxy can't reach AWS WAF.

### `configuration_metadata` Block

* `config_archive_hash` - SHA-256 hash of the configuration archive. Not set when the proxy has no configuration archive.
* `config_archive_last_updated_at` - Time the configuration archive was last updated, in RFC3339 format.
* `config_file_hash` - SHA-256 hash of the Envoy configuration file, in lowercase hexadecimal.
* `config_file_last_updated_at` - Time the Envoy configuration file was last updated, in RFC3339 format.

### `network_configuration` Block

* `ipv4_addressability` - IPv4 addressing of the proxy.
* `ipv6_addressability` - IPv6 addressing of the proxy.
* `security_group_ids` - Set of IDs of the security groups of the proxy.
* `subnet_ids` - Set of IDs of the subnets of the proxy, one per Availability Zone.
* `vpc_id` - ID of the VPC of the proxy.
