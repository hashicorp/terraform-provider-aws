---
subcategory: "Auto Scaling"
layout: "aws"
page_title: "AWS: aws_autoscaling_notification"
description: |-
  Provides an AutoScaling Group with Notification support
---

# Resource: aws_autoscaling_notification

Provides an Auto Scaling group with Notification support, via SNS Topics. Each of
the `notifications` map to a [Notification Configuration](https://docs.aws.amazon.com/AutoScaling/latest/APIReference/API_DescribeNotificationConfigurations.html) inside Amazon Web
Services, and are applied to each Auto Scaling group you supply.

## Example Usage

Basic usage:

```terraform
resource "aws_autoscaling_notification" "example_notifications" {
  group_names = [
    aws_autoscaling_group.bar.name,
    aws_autoscaling_group.foo.name,
  ]

  notifications = [
    "autoscaling:EC2_INSTANCE_LAUNCH",
    "autoscaling:EC2_INSTANCE_TERMINATE",
    "autoscaling:EC2_INSTANCE_LAUNCH_ERROR",
    "autoscaling:EC2_INSTANCE_TERMINATE_ERROR",
  ]

  topic_arn = aws_sns_topic.example.arn
}

resource "aws_sns_topic" "example" {
  name = "example-topic"

  # arn is an exported attribute
}

resource "aws_autoscaling_group" "bar" {
  name = "foobar1-terraform-test"

  # ...
}

resource "aws_autoscaling_group" "foo" {
  name = "barfoo-terraform-test"

  # ...
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `group_names` - (Required) List of Auto Scaling group Names
* `notifications` - (Required) List of Notification Types that trigger
notifications. Acceptable values are documented [in the AWS documentation here](https://docs.aws.amazon.com/AutoScaling/latest/APIReference/API_NotificationConfiguration.html)
* `topic_arn` - (Required) Topic ARN for notifications to be sent through

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `group_names`
* `notifications`
* `topic_arn`

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `autoscaling:DescribeNotificationConfigurations`

### Write (`apply`)

- `autoscaling:DeleteNotificationConfiguration`
- `autoscaling:DescribeNotificationConfigurations`
- `autoscaling:PutNotificationConfiguration`
