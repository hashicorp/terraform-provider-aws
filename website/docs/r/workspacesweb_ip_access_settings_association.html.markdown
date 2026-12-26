---
subcategory: "WorkSpaces Web"
layout: "aws"
page_title: "AWS: aws_workspacesweb_ip_access_settings_association"
description: |-
  Terraform resource for managing an AWS WorkSpaces Web IP Access Settings Association.
---

# Resource: aws_workspacesweb_ip_access_settings_association

Terraform resource for managing an AWS WorkSpaces Web IP Access Settings Association.

## Example Usage

### Basic Usage

```terraform
resource "aws_workspacesweb_portal" "example" {
  display_name = "example"
}

resource "aws_workspacesweb_ip_access_settings" "example" {
  display_name = "example"

  ip_rule {
    ip_range = "10.0.0.0/16"
  }
}

resource "aws_workspacesweb_ip_access_settings_association" "example" {
  ip_access_settings_arn = aws_workspacesweb_ip_access_settings.example.ip_access_settings_arn
  portal_arn             = aws_workspacesweb_portal.example.portal_arn
}
```

## Argument Reference

The following arguments are required:

* `ip_access_settings_arn` - (Required) ARN of the IP access settings to associate with the portal. Forces replacement if changed.
* `portal_arn` - (Required) ARN of the portal to associate with the IP access settings. Forces replacement if changed.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import WorkSpaces Web IP Access Settings Association using the `ip_access_settings_arn,portal_arn`. For example:

```terraform
import {
  to = aws_workspacesweb_ip_access_settings_association.example
  id = "arn:aws:workspaces-web:us-west-2:123456789012:ipAccessSettings/ip_access_settings-id-12345678,arn:aws:workspaces-web:us-west-2:123456789012:portal/portal-id-12345678"
}
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `workspaces-web:GetIpAccessSettings`

### Write (`apply`)

- `workspaces-web:AssociateIpAccessSettings`
- `workspaces-web:DisassociateIpAccessSettings`
- `workspaces-web:GetIpAccessSettings`
