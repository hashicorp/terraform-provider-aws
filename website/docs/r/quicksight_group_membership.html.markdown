---
subcategory: "QuickSight"
layout: "aws"
page_title: "AWS: aws_quicksight_group_membership"
description: |-
  Manages a Resource QuickSight Group Membership.
---

# Resource: aws_quicksight_group_membership

Resource for managing QuickSight Group Membership

## Example Usage

```terraform
resource "aws_quicksight_group_membership" "example" {
  group_name  = "all-access-users"
  member_name = "john_smith"
}
```

## Argument Reference

This resource supports the following arguments:

* `aws_account_id` - (Optional, Forces new resource) AWS account ID. Defaults to automatically determined account ID of the Terraform AWS provider.
* `group_name` - (Required) Name of the group in which the member will be added.
* `member_name` - (Required) Name of the member to add to the group.
* `namespace` - (Optional) Namespace that you want the user to be a part of. Defaults to `default`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the group membership.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import QuickSight Group membership using the AWS account ID, namespace, group name and member name separated by `/`. For example:

```terraform
import {
  to = aws_quicksight_group_membership.example
  id = "123456789123/default/all-access-users/john_smith"
}
```

Using `terraform import`, import QuickSight Group membership using the AWS account ID, namespace, group name and member name separated by `/`. For example:

```console
% terraform import aws_quicksight_group_membership.example 123456789123/default/all-access-users/john_smith
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `quicksight:ListGroupMemberships`

### Write (`apply`)

- `quicksight:CreateGroupMembership`
- `quicksight:DeleteGroupMembership`
- `quicksight:ListGroupMemberships`
