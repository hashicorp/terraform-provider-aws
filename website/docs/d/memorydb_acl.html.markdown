---
subcategory: "MemoryDB"
layout: "aws"
page_title: "AWS: aws_memorydb_acl"
description: |-
  Provides information about a MemoryDB ACL.
---

# Data Source: aws_memorydb_acl

Provides information about a MemoryDB ACL.

## Example Usage

```terraform
data "aws_memorydb_acl" "example" {
  name = "my-acl"
}
```

## Argument Reference

This data source supports the following arguments:

* `name` - (Required) Name of the ACL.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the ACL.
* `id` - Name of the ACL.
* `minimum_engine_version` - Minimum engine version supported by the ACL.
* `tags` - Map of tags assigned to the ACL.
* `user_names` - Set of MemoryDB user names included in this ACL.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `memorydb:DescribeAcls`
- `memorydb:ListTags`
