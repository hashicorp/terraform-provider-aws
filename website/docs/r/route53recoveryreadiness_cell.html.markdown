---
subcategory: "Route 53 Recovery Readiness"
layout: "aws"
page_title: "AWS: aws_route53recoveryreadiness_cell"
description: |-
  Provides an AWS Route 53 Recovery Readiness Cell
---

# Resource: aws_route53recoveryreadiness_cell

Provides an AWS Route 53 Recovery Readiness Cell.

## Example Usage

```terraform
resource "aws_route53recoveryreadiness_cell" "example" {
  cell_name = "us-west-2-failover-cell"
}
```

## Argument Reference

The following arguments are required:

* `cell_name` - (Required) Unique name describing the cell.

The following arguments are optional:

* `cells` - (Optional) List of cell arns to add as nested fault domains within this cell.
* `tags` - (Optional) Key-value mapping of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the cell
* `parent_readiness_scopes` - List of readiness scopes (recovery groups or cells) that contain this cell.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `delete` - (Default `5m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route53 Recovery Readiness cells using the cell name. For example:

```terraform
import {
  to = aws_route53recoveryreadiness_cell.us-west-2-failover-cell
  id = "us-west-2-failover-cell"
}
```

Using `terraform import`, import Route53 Recovery Readiness cells using the cell name. For example:

```console
% terraform import aws_route53recoveryreadiness_cell.us-west-2-failover-cell us-west-2-failover-cell
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `route53-recovery-readiness:GetCell`
- `route53-recovery-readiness:ListTagsForResources`

### Write (`apply`)

- `route53-recovery-readiness:CreateCell`
- `route53-recovery-readiness:DeleteCell`
- `route53-recovery-readiness:GetCell`
- `route53-recovery-readiness:ListTagsForResources`
- `route53-recovery-readiness:TagResource`
- `route53-recovery-readiness:UntagResource`
- `route53-recovery-readiness:UpdateCell`
