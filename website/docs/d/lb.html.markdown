---
subcategory: "ELB (Elastic Load Balancing)"
layout: "aws"
page_title: "AWS: aws_lb"
description: |-
  Provides a Load Balancer data source.
---

# Data Source: aws_lb

~> **Note:** `aws_alb` is known as `aws_lb`. The functionality is identical.

Provides information about a Load Balancer.

This data source can prove useful when a module accepts an LB as an input
variable and needs to, for example, determine the security groups associated
with it, etc.

## Example Usage

```terraform
variable "lb_arn" {
  type    = string
  default = ""
}

variable "lb_name" {
  type    = string
  default = ""
}

data "aws_lb" "test" {
  arn  = var.lb_arn
  name = var.lb_name
}
```

## Argument Reference

This data source supports the following arguments:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `arn` - (Optional) Full ARN of the load balancer.
* `name` - (Optional) Unique name of the load balancer.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Mapping of tags, each pair of which must exactly match a pair on the desired load balancer.

~> **NOTE:** When both `arn` and `name` are specified, `arn` takes precedence. `tags` has lowest precedence.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `access_logs` - Access Logs block. [See below](#access_logs-block).
* `arn_suffix` - ARN suffix for use with CloudWatch Metrics.
* `client_keep_alive` - Client keep alive value in seconds.
* `connection_logs` - Connection Logs block. [See below](#connection_logs-block).
* `customer_owned_ipv4_pool` - ID of the customer owned IPv4 pool used for this load balancer.
* `desync_mitigation_mode` - How the load balancer handles requests that might pose a security risk to an application due to HTTP desync.
* `dns_name` - DNS name of the load balancer.
* `dns_record_client_routing_policy` - How traffic is distributed among the load balancer Availability Zones.
* `drop_invalid_header_fields` - Whether HTTP headers with header fields that are not valid are removed by the load balancer (true) or routed to targets (false).
* `enable_cross_zone_load_balancing` - Whether cross-zone load balancing of the load balancer is enabled.
* `enable_deletion_protection` - Whether deletion of the load balancer is disabled via the AWS API.
* `enable_http2` - Whether HTTP/2 is enabled in `application` load balancers.
* `enable_prefix_for_ipv6_source_nat` - Whether an IPv6 prefix from each subnet is used for source NAT.
* `enable_tls_version_and_cipher_suite_headers` - Whether the `x-amzn-tls-version` and `x-amzn-tls-cipher-suite` headers are added to the client request before sending it to the target.
* `enable_waf_fail_open` - Whether a WAF-enabled load balancer is allowed to route requests to targets if it is unable to forward the request to AWS WAF.
* `enable_xff_client_port` - Whether the X-Forwarded-For header preserves the source port that the client used to connect to the load balancer in `application` load balancers.
* `enable_zonal_shift` - Whether zonal shift is enabled.
* `enforce_security_group_inbound_rules_on_private_link_traffic` - Whether inbound security group rules are enforced for traffic originating from a PrivateLink.
* `health_check_logs` - Health Check Logs block. [See below](#health_check_logs-block).
* `idle_timeout` - Time in seconds that the connection is allowed to be idle.
* `internal` - Whether the LB is internal.
* `ip_address_type` - Type of IP addresses used by the subnets for the load balancer.
* `ipam_pools` - IPAM pools used with the load balancer. [See below](#ipam_pools-block).
* `load_balancer_type` - Type of load balancer.
* `preserve_host_header` - Whether the Application Load Balancer preserves the Host header in the HTTP request and sends it to the target without any change.
* `secondary_ips_auto_assigned_per_subnet` - Number of secondary IP addresses configured for the load balancer nodes.
* `security_groups` - List of security group IDs assigned to the LB.
* `subnet_mapping` - Subnet mapping block. [See below](#subnet_mapping-block).
* `subnets` - List of subnet IDs attached to the LB.
* `vpc_id` - VPC ID of the load balancer.
* `xff_header_processing_mode` - How the load balancer modifies the `X-Forwarded-For` header in the HTTP request before sending the request to the target.
* `zone_id` - Canonical hosted zone ID of the load balancer (to be used in a Route 53 Alias record).

### `access_logs` Block

* `bucket` - S3 bucket name to store the logs in.
* `enabled` - Whether access logs are enabled.
* `prefix` - S3 bucket prefix.

### `connection_logs` Block

* `bucket` - S3 bucket name to store the logs in.
* `enabled` - Whether connection logs are enabled.
* `prefix` - S3 bucket prefix.

### `health_check_logs` Block

* `bucket` - S3 bucket name to store the logs in.
* `enabled` - Whether health check logs are enabled.
* `prefix` - S3 bucket prefix.

### `ipam_pools` Block

* `ipv4_ipam_pool_id` - ID of the IPv4 IPAM pool.

### `subnet_mapping` Block

* `allocation_id` - Allocation ID of the Elastic IP address for an internet-facing load balancer.
* `ipv6_address` - IPv6 address.
* `outpost_id` - ID of the Outpost containing the load balancer.
* `private_ipv4_address` - Private IPv4 address for an internal load balancer.
* `subnet_id` - ID of the subnet attached to the load balancer.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `read` - (Default `20m`)
