---
subcategory: "Route 53 Global Resolver"
layout: "aws"
page_title: "AWS: aws_route53globalresolver_managed_firewall_domain_list"
description: |-
  Provides details about an AWS Route 53 Global Resolver managed firewall domain list.
---

# Data Source: aws_route53globalresolver_managed_firewall_domain_list

Provides details about an AWS Route 53 Global Resolver managed firewall domain list.

## Example Usage

### Find by Type and Name

```terraform
data "aws_route53globalresolver_managed_firewall_domain_list" "example" {
  managed_list_type = "THREAT"
  name              = "Malware"
}
```

### Find by ID

```terraform
data "aws_route53globalresolver_managed_firewall_domain_list" "example" {
  managed_firewall_domain_list_id = "aws-managed-fdl-11"
}
```

## Argument Reference

This data source supports the following arguments:

* `managed_firewall_domain_list_id` - (Optional) ID of the managed firewall domain list. Required unless `managed_list_type` is configured. Conflicts with `managed_list_type` and `name`.
* `managed_list_type` - (Optional) Type of the managed firewall domain list. Valid values are `CONTENT` and `THREAT`. Required unless `managed_firewall_domain_list_id` is configured. Conflicts with `managed_firewall_domain_list_id`.
* `name` - (Optional) Name of the managed firewall domain list. Requires `managed_list_type` and conflicts with `managed_firewall_domain_list_id`.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `description` - Description of the managed firewall domain list. This can be empty.
* `id` - ID of the managed firewall domain list.
