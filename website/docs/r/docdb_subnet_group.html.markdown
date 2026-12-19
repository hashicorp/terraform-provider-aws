---
subcategory: "DocumentDB"
layout: "aws"
page_title: "AWS: aws_docdb_subnet_group"
description: |-
  Provides an DocumentDB subnet group resource.
---

# Resource: aws_docdb_subnet_group

Provides an DocumentDB subnet group resource.

## Example Usage

```terraform
resource "aws_docdb_subnet_group" "default" {
  name       = "main"
  subnet_ids = [aws_subnet.frontend.id, aws_subnet.backend.id]

  tags = {
    Name = "My docdb subnet group"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Optional, Forces new resource) The name of the DocDB subnet group. If omitted, Terraform will assign a random, unique name.
* `name_prefix` - (Optional, Forces new resource) Creates a unique name beginning with the specified prefix. Conflicts with `name`.
* `description` - (Optional) The description of the DocDB subnet group. Defaults to "Managed by Terraform".
* `subnet_ids` - (Required) A list of VPC subnet IDs.
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - The DocDB subnet group name.
* `arn` - The ARN of the DocDB subnet group.
* `supported_network_types` - The network type of the DocDB subnet group (`IPV4` or `DUAL`).
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import DocumentDB Subnet groups using the `name`. For example:

```terraform
import {
  to = aws_docdb_subnet_group.default
  id = "production-subnet-group"
}
```

Using `terraform import`, import DocumentDB Subnet groups using the `name`. For example:

```console
% terraform import aws_docdb_subnet_group.default production-subnet-group
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rds:DescribeDBSubnetGroups`
- `rds:ListTagsForResource`

### Write (`apply`)

- `rds:AddTagsToResource`
- `rds:CreateDBSubnetGroup`
- `rds:DeleteDBSubnetGroup`
- `rds:DescribeDBSubnetGroups`
- `rds:ListTagsForResource`
- `rds:ModifyDBSubnetGroup`
- `rds:RemoveTagsFromResource`
