---
subcategory: "Global Accelerator"
layout: "aws"
page_title: "AWS: aws_globalaccelerator_custom_routing_listener"
description: |-
  Provides a Global Accelerator custom routing listener.
---

# Resource: aws_globalaccelerator_custom_routing_listener

Provides a Global Accelerator custom routing listener.

## Example Usage

```terraform
resource "aws_globalaccelerator_custom_routing_accelerator" "example" {
  name            = "Example"
  ip_address_type = "IPV4"
  enabled         = true

  attributes {
    flow_logs_enabled   = true
    flow_logs_s3_bucket = "example-bucket"
    flow_logs_s3_prefix = "flow-logs/"
  }
}

resource "aws_globalaccelerator_custom_routing_listener" "example" {
  accelerator_arn = aws_globalaccelerator_custom_routing_accelerator.example.arn

  port_range {
    from_port = 80
    to_port   = 80
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `accelerator_arn` - (Required) ARN of a custom routing accelerator.
* `port_range` - (Optional) Port ranges for the connections from clients to the accelerator. See [`port_range`](#port_range-block) below.

### `port_range` Block

* `from_port` - (Optional) First port in the range of ports, inclusive.
* `to_port` - (Optional) Last port in the range of ports, inclusive.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the custom routing listener.
* `id` - ARN of the custom routing listener.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_globalaccelerator_custom_routing_listener.example
  identity = {
    "arn" = "arn:aws:globalaccelerator::123456789012:accelerator/1234abcd-abcd-1234-abcd-1234abcdefgh/listener/0123vxyz"
  }
}

resource "aws_globalaccelerator_custom_routing_listener" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Global Accelerator custom routing listener.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Global Accelerator custom routing listeners using the `id`. For example:

```terraform
import {
  to = aws_globalaccelerator_custom_routing_listener.example
  id = "arn:aws:globalaccelerator::111111111111:accelerator/xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx/listener/xxxxxxxx"
}
```

Using `terraform import`, import Global Accelerator custom routing listeners using the `id`. For example:

```console
% terraform import aws_globalaccelerator_custom_routing_listener.example arn:aws:globalaccelerator::111111111111:accelerator/xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx/listener/xxxxxxxx
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `globalaccelerator:DescribeCustomRoutingListener`

### Write (`apply`)

- `globalaccelerator:CreateCustomRoutingListener`
- `globalaccelerator:DeleteCustomRoutingListener`
- `globalaccelerator:DescribeCustomRoutingAccelerator`
- `globalaccelerator:DescribeCustomRoutingListener`
- `globalaccelerator:UpdateCustomRoutingListener`
