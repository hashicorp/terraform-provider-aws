---
subcategory: "RDS (Relational Database)"
layout: "aws"
page_title: "AWS: aws_rds_instance_state"
description: |-
  Terraform resource for managing an AWS RDS (Relational Database) RDS Instance State.
---

# Resource: aws_rds_instance_state

Terraform resource for managing an AWS RDS (Relational Database) RDS Instance State.

~> Destruction of this resource is a no-op and **will not** modify the instance state

## Example Usage

### Basic Usage

```terraform
resource "aws_rds_instance_state" "test" {
  identifier = aws_db_instance.test.identifier
  state      = "available"
}
```

## Argument Reference

This resource supports the following arguments:

* `identifier` - (Required) DB Instance Identifier
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `state` - (Required) Configured state of the DB Instance. Valid values are `available` and `stopped`.

## Attribute Reference

This resource exports no additional attributes.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import RDS (Relational Database) RDS Instance State using the `identifier`. For example:

```terraform
import {
  to = aws_rds_instance_state.example
  id = "db-L72FUFBZX2RRXT3HOJSIUQVOKE"
}
```

Using `terraform import`, import RDS (Relational Database) RDS Instance State using the `identifier`. For example:

```console
% terraform import aws_rds_instance_state.example rds_instance_state-id-12345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rds:DescribeDBInstances`

### Write (`apply`)

- `rds:AddTagsToResource`
- `rds:CreateDBSnapshot`
- `rds:DescribeDBInstances`
- `rds:StartDBInstance`
- `rds:StopDBInstance`
