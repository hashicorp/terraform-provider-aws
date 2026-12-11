---
subcategory: "CloudWatch RUM"
layout: "aws"
page_title: "AWS: aws_rum_metrics_destination"
description: |-
  Provides a CloudWatch RUM Metrics Destination resource.
---

# Resource: aws_rum_metrics_destination

Provides a CloudWatch RUM Metrics Destination resource.

## Example Usage

```terraform
resource "aws_rum_metrics_destination" "example" {
  app_monitor_name = aws_rum_app_monitor.example.name
  destination      = "CloudWatch"
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `app_monitor_name` - (Required) The name of the CloudWatch RUM app monitor that will send the metrics.
* `destination` - (Required)  Defines the destination to send the metrics to. Valid values are `CloudWatch` and `Evidently`. If you specify `Evidently`, you must also specify the ARN of the CloudWatchEvidently experiment that is to be the destination and an IAM role that has permission to write to the experiment.
* `destination_arn` - (Optional) Use this parameter only if Destination is Evidently. This parameter specifies the ARN of the Evidently experiment that will receive the extended metrics.
* `iam_role_arn` - (Optional) This parameter is required if Destination is Evidently. If Destination is CloudWatch, do not use this parameter.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - The name of the CloudWatch RUM app monitor that will send the metrics.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import CloudWatch RUM Metrics Destination using the `id`. For example:

```terraform
import {
  to = aws_rum_metrics_destination.example
  id = "example"
}
```

Using `terraform import`, import CloudWatch RUM Metrics Destination using the `id`. For example:

```console
% terraform import aws_rum_metrics_destination.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rum:ListRumMetricsDestinations`

### Write (`apply`)

- `iam:PassRole`
- `rum:DeleteRumMetricsDestination`
- `rum:ListRumMetricsDestinations`
- `rum:PutRumMetricsDestination`
