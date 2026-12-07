---
subcategory: "CloudWatch Network Monitor"
layout: "aws"
page_title: "AWS: aws_networkmonitor_monitor"
description: |-
  Terraform resource for managing an Amazon Network Monitor Monitor.
---

# Resource: aws_networkmonitor_monitor

Terraform resource for managing an AWS Network Monitor Monitor.

## Example Usage

### Basic Usage

```terraform
resource "aws_networkmonitor_monitor" "example" {
  aggregation_period = 30
  monitor_name       = "example"
}
```

## Argument Reference

The following arguments are required:

- `monitor_name` - (Required) Name of the monitor.

The following arguments are optional:

- `aggregation_period` - (Optional) Time, in seconds, that metrics are aggregated and sent to Amazon CloudWatch. Valid values are either 30 or 60.
- `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
- `tags` - (Optional) Key-value tags for the monitor. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

- `arn` - ARN of the monitor.
- `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_networkmonitor_monitor` using the monitor name. For example:

```terraform
import {
  to = aws_networkmonitor_monitor.example
  id = "monitor-7786087912324693644"
}
```

Using `terraform import`, import `aws_networkmonitor_monitor` using the monitor name. For example:

```console
% terraform import aws_networkmonitor_monitor.example monitor-7786087912324693644
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `networkmonitor:GetMonitor`
- `networkmonitor:ListTagsForResource`

### Write (`apply`)

- `networkmonitor:CreateMonitor`
- `networkmonitor:DeleteMonitor`
- `networkmonitor:GetMonitor`
- `networkmonitor:ListTagsForResource`
- `networkmonitor:TagResource`
- `networkmonitor:UntagResource`
- `networkmonitor:UpdateMonitor`
