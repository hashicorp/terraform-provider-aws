---
subcategory: "ELB (Elastic Load Balancing)"
layout: "aws"
page_title: "AWS: aws_lb_target_group"
description: |-
  Provides a Load Balancer Target Group data source.
---

# Data Source: aws_lb_target_group

~> **Note:** `aws_alb_target_group` is known as `aws_lb_target_group`. The functionality is identical.

Provides information about a Load Balancer Target Group.

This data source can prove useful when a module accepts an LB Target Group as an
input variable and needs to know its attributes. It can also be used to get the ARN of
an LB Target Group for use in other resources, given LB Target Group name.

## Example Usage

```terraform
variable "lb_tg_arn" {
  type    = string
  default = ""
}

variable "lb_tg_name" {
  type    = string
  default = ""
}

data "aws_lb_target_group" "test" {
  arn  = var.lb_tg_arn
  name = var.lb_tg_name
}
```

## Argument Reference

This data source supports the following arguments:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `arn` - (Optional) Full ARN of the target group.
* `name` - (Optional) Unique name of the target group.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Mapping of tags, each pair of which must exactly match a pair on the desired target group.

~> **NOTE:** When both `arn` and `name` are specified, `arn` takes precedence. `tags` has the lowest precedence.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn_suffix` - ARN suffix for use with CloudWatch Metrics.
* `connection_termination` - Whether to terminate connections at the end of the deregistration timeout on Network Load Balancers.
* `deregistration_delay` - Amount of time for Elastic Load Balancing to wait before changing the state of a deregistering target from draining to unused.
* `health_check` - Health Check configuration block. [See below](#health_check-block).
* `lambda_multi_value_headers_enabled` - Whether the request and response headers exchanged between the load balancer and the Lambda function include arrays of values or strings.
* `load_balancer_arns` - ARNs of the Load Balancers associated with the Target Group.
* `load_balancing_algorithm_type` - How the load balancer selects targets when routing requests.
* `load_balancing_anomaly_mitigation` - Whether target anomaly mitigation is enabled.
* `load_balancing_cross_zone_enabled` - Whether cross zone load balancing is enabled.
* `port` - Port on which targets receive traffic.
* `preserve_client_ip` - Whether client IP preservation is enabled.
* `protocol` - Protocol to use for routing traffic to the targets.
* `protocol_version` - Protocol version.
* `proxy_protocol_v2` - Whether support for proxy protocol v2 on Network Load Balancers is enabled.
* `slow_start` - Amount of time for targets to warm up before the load balancer sends them a full share of requests.
* `stickiness` - Stickiness configuration block. [See below](#stickiness-block).
* `target_control_port` - Port on which the target control agent and application load balancer exchange management traffic for the target optimizer feature.
* `target_type` - Type of target that you specify when registering targets with this target group.
* `vpc_id` - Identifier of the VPC in which the target group is created.

### `health_check` Block

* `enabled` - Whether health checks are enabled.
* `healthy_threshold` - Number of consecutive health check successes required before considering a target healthy.
* `interval` - Approximate amount of time, in seconds, between health checks of an individual target.
* `matcher` - HTTP or gRPC codes to use when checking for a successful response from a target.
* `path` - Destination for the health check request.
* `port` - Port the load balancer uses when performing health checks on targets.
* `protocol` - Protocol the load balancer uses when performing health checks on targets.
* `timeout` - Amount of time, in seconds, during which no response from a target means a failed health check.
* `unhealthy_threshold` - Number of consecutive health check failures required before considering a target unhealthy.

### `stickiness` Block

* `cookie_duration` - Time period, in seconds, during which requests from a client are routed to the same target.
* `cookie_name` - Name of the application based cookie.
* `enabled` - Whether stickiness is enabled.
* `type` - Type of sticky sessions.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `read` - (Default `20m`)
