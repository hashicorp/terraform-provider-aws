---
subcategory: "WorkSpaces"
layout: "aws"
page_title: "AWS: aws_workspaces_connection_alias"
description: |-
  Terraform resource for managing an AWS WorkSpaces Connection Alias.
---

# Resource: aws_workspaces_connection_alias

Terraform resource for managing an AWS WorkSpaces Connection Alias.

## Example Usage

### Basic Usage

```terraform
resource "aws_workspaces_connection_alias" "example" {
  connection_string = "testdomain.test"
}
```

## Argument Reference

This resource supports the following arguments:

* `connection_string` - (Required) Connection string specified for the connection alias. Must be in the form of a fully qualified domain name (FQDN), such as www.example.com.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the WorkSpaces Connection Alias. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Identifier of the connection alias.
* `owner_account_id` - Identifier of the Amazon Web Services account that owns the connection alias.
* `state` - Current state of the connection alias.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `60m`)
* `delete` - (Default `90m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import WorkSpaces Connection Alias using the connection alias ID. For example:

```terraform
import {
  to = aws_workspaces_connection_alias.example
  id = "rft-8012925589"
}
```

Using `terraform import`, import WorkSpaces Connection Alias using the connection alias ID. For example:

```console
% terraform import aws_workspaces_connection_alias.example rft-8012925589
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `workspaces:DescribeConnectionAliases`
- `workspaces:DescribeTags`

### Write (`apply`)

- `workspaces:CreateConnectionAlias`
- `workspaces:CreateTags`
- `workspaces:DeleteConnectionAlias`
- `workspaces:DeleteTags`
- `workspaces:DescribeConnectionAliases`
- `workspaces:DescribeTags`
