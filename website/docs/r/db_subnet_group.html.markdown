---
subcategory: "RDS (Relational Database)"
layout: "aws"
page_title: "AWS: aws_db_subnet_group"
description: |-
  Provides an RDS DB subnet group resource.
---

# Resource: aws_db_subnet_group

Provides an RDS DB subnet group resource.

> **Hands-on:** For an example of the `aws_db_subnet_group` in use, follow the [Manage AWS RDS Instances](https://learn.hashicorp.com/tutorials/terraform/aws-rds?in=terraform/aws&utm_source=WEBSITE&utm_medium=WEB_IO&utm_offer=ARTICLE_PAGE&utm_content=DOCS) tutorial on HashiCorp Learn.

## Example Usage

```terraform
resource "aws_db_subnet_group" "default" {
  name       = "main"
  subnet_ids = [aws_subnet.frontend.id, aws_subnet.backend.id]

  tags = {
    Name = "My DB subnet group"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `description` - (Optional) Description of the DB subnet group. Defaults to "Managed by Terraform".
* `name` - (Optional, Forces new resource) Name of the DB subnet group. If omitted, Terraform will assign a random, unique name.
* `name_prefix` - (Optional, Forces new resource) Creates a unique name beginning with the specified prefix. Conflicts with `name`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `subnet_ids` - (Required) List of VPC subnet IDs.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the DB subnet group.
* `id` - DB subnet group name.
* `supported_network_types` - Network type of the DB subnet group.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `vpc_id` - Provides the VPC ID of the DB subnet group.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_db_subnet_group.default
  identity = {
    name = "production-subnet-group"
  }
}

resource "aws_db_subnet_group" "default" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `name` (String) Name of the DB subnet group.

#### Optional

- `account_id` (String) AWS Account where this resource is managed.
- `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import DB Subnet groups using the `name`. For example:

```terraform
import {
  to = aws_db_subnet_group.default
  id = "production-subnet-group"
}
```

Using `terraform import`, import DB Subnet groups using the `name`. For example:

```console
% terraform import aws_db_subnet_group.default production-subnet-group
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
