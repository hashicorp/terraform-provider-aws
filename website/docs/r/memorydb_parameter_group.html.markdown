---
subcategory: "MemoryDB"
layout: "aws"
page_title: "AWS: aws_memorydb_parameter_group"
description: |-
  Provides a MemoryDB Parameter Group.
---

# Resource: aws_memorydb_parameter_group

Provides a MemoryDB Parameter Group.

More information about parameter groups can be found in the [MemoryDB User Guide](https://docs.aws.amazon.com/memorydb/latest/devguide/parametergroups.html).

## Example Usage

```terraform
resource "aws_memorydb_parameter_group" "example" {
  name   = "my-parameter-group"
  family = "memorydb_redis6"

  parameter {
    name  = "activedefrag"
    value = "yes"
  }
}
```

## Argument Reference

The following arguments are required:

* `family` - (Required, Forces new resource) Engine version that the parameter group can be used with.

The following arguments are optional:

* `description` - (Optional, Forces new resource) Description for the parameter group. Defaults to `"Managed by Terraform"`.
* `name` - (Optional, Forces new resource) Name of the parameter group. If omitted, Terraform will assign a random, unique name. Conflicts with `name_prefix`.
* `name_prefix` - (Optional, Forces new resource) Creates a unique name beginning with the specified prefix. Conflicts with `name`.
* `parameter` - (Optional) Set of MemoryDB parameters to apply. Any parameters not specified will fall back to their family defaults. Detailed below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `parameter` Block

* `name` - (Required) Name of the parameter.
* `value` - (Required) Value of the parameter.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the parameter group.
* `id` - Same as `name`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import a parameter group using the `name`. For example:

```terraform
import {
  to = aws_memorydb_parameter_group.example
  id = "my-parameter-group"
}
```

Using `terraform import`, import a parameter group using the `name`. For example:

```console
% terraform import aws_memorydb_parameter_group.example my-parameter-group
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `memorydb:DescribeParameterGroups`
- `memorydb:DescribeParameters`
- `memorydb:ListTags`

### Write (`apply`)

- `memorydb:CreateParameterGroup`
- `memorydb:DeleteParameterGroup`
- `memorydb:DescribeParameterGroups`
- `memorydb:DescribeParameters`
- `memorydb:ListTags`
- `memorydb:ResetParameterGroup`
- `memorydb:TagResource`
- `memorydb:UntagResource`
- `memorydb:UpdateParameterGroup`
