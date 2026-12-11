---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_connection"
description: |-
  Provides details about an existing Network Manager connection.
---

# Data Source:  aws_networkmanager_connection

Provides details about an existing Network Manager connection.

## Example Usage

```terraform
data "aws_networkmanager_connection" "example" {
  global_network_id = var.global_network_id
  connection_id     = var.connection_id
}
```

## Argument Reference

This data source supports the following arguments:

* `connection_id` - (Required) ID of the specific connection to retrieve.
* `global_network_id` - (Required) ID of the Global Network of the connection to retrieve.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the connection.
* `connected_device_id` - ID of the second device in the connection.
* `connected_link_id` - ID of the link for the second device.
* `description` - Description of the connection.
* `device_id` - ID of the first device in the connection.
* `link_id` - ID of the link for the first device.
* `tags` - Key-value tags for the connection.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `networkmanager:GetConnections`
