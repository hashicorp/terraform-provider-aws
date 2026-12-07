---
subcategory: "CloudWatch"
layout: "aws"
page_title: "AWS: aws_cloudwatch_dashboard"
description: |-
  Provides a CloudWatch Dashboard resource.
---

# Resource: aws_cloudwatch_dashboard

Provides a CloudWatch Dashboard resource.

## Example Usage

```terraform
resource "aws_cloudwatch_dashboard" "main" {
  dashboard_name = "my-dashboard"

  dashboard_body = jsonencode({
    widgets = [
      {
        type   = "metric"
        x      = 0
        y      = 0
        width  = 12
        height = 6

        properties = {
          metrics = [
            [
              "AWS/EC2",
              "CPUUtilization",
              "InstanceId",
              "i-012345"
            ]
          ]
          period = 300
          stat   = "Average"
          region = "us-east-1"
          title  = "EC2 Instance CPU"
        }
      },
      {
        type   = "text"
        x      = 0
        y      = 7
        width  = 3
        height = 3

        properties = {
          markdown = "Hello world"
        }
      }
    ]
  })
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `dashboard_name` - (Required) The name of the dashboard.
* `dashboard_body` - (Required) The detailed information about the dashboard, including what widgets are included and their location on the dashboard. You can read more about the body structure in the [documentation](https://docs.aws.amazon.com/AmazonCloudWatch/latest/APIReference/CloudWatch-Dashboard-Body-Structure.html).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dashboard_arn` - ARN of the dashboard.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_cloudwatch_dashboard.example
  identity = {
    dashboard_name = "example-dashboard"
  }
}

resource "aws_cloudwatch_dashboard" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `dashboard_name` (String) Name of the dashboard.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Dashboards using `dashboard_name`. For example:

```terraform
import {
  to = aws_cloudwatch_dashboard.example
  id = "example-dashboard"
}
```

Using `terraform import`, import Dashboards using `dashboard_name`. For example:

```console
% terraform import aws_cloudwatch_dashboard.example example-dashboard
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `cloudwatch:GetDashboard`

### Write (`apply`)

- `cloudwatch:DeleteDashboards`
- `cloudwatch:GetDashboard`
- `cloudwatch:PutDashboard`
- `cloudwatch:TagResource`
