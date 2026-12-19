---
subcategory: "AMP (Managed Prometheus)"
layout: "aws"
page_title: "AWS: aws_prometheus_alert_manager_definition"
description: |-
  Manages an Amazon Managed Service for Prometheus (AMP) Alert Manager Definition
---

# Resource: aws_prometheus_alert_manager_definition

Manages an Amazon Managed Service for Prometheus (AMP) Alert Manager Definition

## Example Usage

```terraform
resource "aws_prometheus_workspace" "demo" {
}

resource "aws_prometheus_alert_manager_definition" "demo" {
  workspace_id = aws_prometheus_workspace.demo.id
  definition   = <<EOF
alertmanager_config: |
  route:
    receiver: 'default'
  receivers:
    - name: 'default'
EOF
}
```

## Argument Reference

This resource supports the following arguments:

* `definition` - (Required) the alert manager definition that you want to be applied. See more [in AWS Docs](https://docs.aws.amazon.com/prometheus/latest/userguide/AMP-alert-manager.html).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `workspace_id` - (Required) ID of the prometheus workspace the alert manager definition should be linked to

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the prometheus alert manager definition using the workspace identifier. For example:

```terraform
import {
  to = aws_prometheus_alert_manager_definition.demo
  id = "ws-C6DCB907-F2D7-4D96-957B-66691F865D8B"
}
```

Using `terraform import`, import the prometheus alert manager definition using the workspace identifier. For example:

```console
% terraform import aws_prometheus_alert_manager_definition.demo ws-C6DCB907-F2D7-4D96-957B-66691F865D8B
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `aps:DescribeAlertManagerDefinition`

### Write (`apply`)

- `aps:CreateAlertManagerDefinition`
- `aps:DeleteAlertManagerDefinition`
- `aps:DescribeAlertManagerDefinition`
- `aps:PutAlertManagerDefinition`
