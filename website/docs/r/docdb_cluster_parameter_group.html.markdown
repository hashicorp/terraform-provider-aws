---
subcategory: "DocumentDB"
layout: "aws"
page_title: "AWS: aws_docdb_cluster_parameter_group"
description: |-
  Manages a DocumentDB Cluster Parameter Group
---

# Resource: aws_docdb_cluster_parameter_group

Manages a DocumentDB Cluster Parameter Group

## Example Usage

```terraform
resource "aws_docdb_cluster_parameter_group" "example" {
  family      = "docdb3.6"
  name        = "example"
  description = "docdb cluster parameter group"

  parameter {
    name  = "tls"
    value = "enabled"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Optional, Forces new resource) The name of the DocumentDB cluster parameter group. If omitted, Terraform will assign a random, unique name.
* `name_prefix` - (Optional, Forces new resource) Creates a unique name beginning with the specified prefix. Conflicts with `name`.
* `family` - (Required, Forces new resource) The family of the DocumentDB cluster parameter group.
* `description` - (Optional, Forces new resource) The description of the DocumentDB cluster parameter group. Defaults to "Managed by Terraform".
* `parameter` - (Optional) A list of DocumentDB parameters to apply. Setting parameters to system default values may show a difference on imported resources.
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

Parameter blocks support the following:

~> **NOTE:** These arguments take a `string` representation of their values.

* `name` - (Required) The name of the DocumentDB parameter.
* `value` - (Required) The value of the DocumentDB parameter.
* `apply_method` - (Optional) Valid values are `immediate` and `pending-reboot`. Defaults to `pending-reboot`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - The DocumentDB cluster parameter group name.
* `arn` - The ARN of the DocumentDB cluster parameter group.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import DocumentDB Cluster Parameter Groups using the `name`. For example:

```terraform
import {
  to = aws_docdb_cluster_parameter_group.cluster_pg
  id = "production-pg-1"
}
```

Using `terraform import`, import DocumentDB Cluster Parameter Groups using the `name`. For example:

```console
% terraform import aws_docdb_cluster_parameter_group.cluster_pg production-pg-1
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rds:DescribeDBClusterParameterGroups`
- `rds:DescribeDBClusterParameters`
- `rds:ListTagsForResource`

### Write (`apply`)

- `rds:AddTagsToResource`
- `rds:CreateDBClusterParameterGroup`
- `rds:DeleteDBClusterParameterGroup`
- `rds:DescribeDBClusterParameterGroups`
- `rds:DescribeDBClusterParameters`
- `rds:ListTagsForResource`
- `rds:ModifyDBClusterParameterGroup`
- `rds:RemoveTagsFromResource`
