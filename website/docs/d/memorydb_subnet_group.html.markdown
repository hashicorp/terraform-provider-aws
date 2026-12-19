---
subcategory: "MemoryDB"
layout: "aws"
page_title: "AWS: aws_memorydb_subnet_group"
description: |-
  Provides information about a MemoryDB Subnet Group.
---

# Data Source: aws_memorydb_subnet_group

Provides information about a MemoryDB Subnet Group.

## Example Usage

```terraform
data "aws_memorydb_subnet_group" "example" {
  name = "my-subnet-group"
}
```

## Argument Reference

This data source supports the following arguments:

* `name` - (Required) Name of the subnet group.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the subnet group.
* `description` - Description of the subnet group.
* `id` - Name of the subnet group.
* `subnet_ids` - Set of VPC Subnet ID-s of the subnet group.
* `tags` - Map of tags assigned to the subnet group.
* `vpc_id` - VPC in which the subnet group exists.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `memorydb:DescribeSubnetGroups`
- `memorydb:ListTags`
