---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_devices"
description: |-
  Provides details about existing Network Manager devices.
---

# Data Source: aws_networkmanager_devices

Provides details about existing Network Manager devices.

## Example Usage

```terraform
data "aws_networkmanager_devices" "example" {
  global_network_id = var.global_network_id

  tags = {
    Env = "test"
  }
}
```

## Argument Reference

This data source supports the following arguments:

* `global_network_id` - (Required) ID of the Global Network of the devices to retrieve.
* `site_id` - (Optional) ID of the site of the devices to retrieve.
* `tags` - (Optional) Restricts the list to the devices with these tags.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `ids` - IDs of the devices.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `networkmanager:GetDevices`
