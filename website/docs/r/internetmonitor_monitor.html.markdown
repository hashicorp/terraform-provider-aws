---
subcategory: "CloudWatch Internet Monitor"
layout: "aws"
page_title: "AWS: aws_internetmonitor_monitor"
description: |-
  Provides a CloudWatch Internet Monitor Monitor resource
---

# Resource: aws_internetmonitor_monitor

Provides a Internet Monitor Monitor resource.

## Example Usage

```terraform
resource "aws_internetmonitor_monitor" "example" {
  monitor_name = "example"
}
```

## Argument Reference

The following arguments are required:

* `monitor_name` - (Required) The name of the monitor.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `health_events_config` - (Optional) Health event thresholds. A health event threshold percentage, for performance and availability, determines when Internet Monitor creates a health event when there's an internet issue that affects your application end users. See [Health Events Config](#health-events-config) below.
* `internet_measurements_log_delivery` - (Optional) Publish internet measurements for Internet Monitor to an Amazon S3 bucket in addition to CloudWatch Logs.
* `max_city_networks_to_monitor` - (Optional) The maximum number of city-networks to monitor for your resources. A city-network is the location (city) where clients access your application resources from and the network or ASN, such as an internet service provider (ISP), that clients access the resources through. This limit helps control billing costs.
* `resources` - (Optional) Resources to include in a monitor, which you provide as a set of ARNs.
* `status` - (Optional) The status for a monitor. The accepted values for Status with the UpdateMonitor API call are the following: `ACTIVE` and `INACTIVE`.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `traffic_percentage_to_monitor` - (Optional) The percentage of the internet-facing traffic for your application that you want to monitor with this monitor.

### Health Events Config

Defines the health event threshold percentages, for performance score and availability score. Amazon CloudWatch Internet Monitor creates a health event when there's an internet issue that affects your application end users where a health score percentage is at or below a set threshold. If you don't set a health event threshold, the default value is 95%.

* `availability_score_threshold` - (Optional) The health event threshold percentage set for availability scores.
* `performance_score_threshold` - (Optional) The health event threshold percentage set for performance scores.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Monitor.
* `id` - Name of the monitor.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Internet Monitor Monitors using the `monitor_name`. For example:

```terraform
import {
  to = aws_internetmonitor_monitor.some
  id = "some-monitor"
}
```

Using `terraform import`, import Internet Monitor Monitors using the `monitor_name`. For example:

```console
% terraform import aws_internetmonitor_monitor.some some-monitor
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `internetmonitor:GetMonitor`
- `internetmonitor:ListTagsForResource`

### Write (`apply`)

- `internetmonitor:CreateMonitor`
- `internetmonitor:DeleteMonitor`
- `internetmonitor:GetMonitor`
- `internetmonitor:ListTagsForResource`
- `internetmonitor:TagResource`
- `internetmonitor:UntagResource`
- `internetmonitor:UpdateMonitor`
