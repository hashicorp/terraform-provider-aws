---
subcategory: "AppIntegrations"
layout: "aws"
page_title: "AWS: aws_appintegrations_event_integration"
description: |-
  Provides details about an Amazon AppIntegrations Event Integration
---

# Data Source: aws_appintegrations_event_integration

Use this data source to get information on an existing AppIntegrations Event Integration.

## Example Usage

```terraform
data "aws_appintegrations_event_integration" "example" {
  name = "example"
}
```

## Argument Reference

This data source supports the following arguments:

* `name` - (Required) AppIntegrations Event Integration name.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the AppIntegrations Event Integration.
* `description` - Description of the Event Integration.
* `event_filter` - Block that defines the configuration information for the event filter. The Event Filter block is documented below.
* `eventbridge_bus` - EventBridge bus.
* `id` - Identifier of the Event Integration which is the name of the Event Integration.
* `tags` - Metadata that you can assign to help organize the report plans you create.

### Event Filter Attributes

`event_filter` has the following attributes:

* `source` - Source of the events.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `app-integrations:GetEventIntegration`
