---
subcategory: "QuickSight"
layout: "aws"
page_title: "AWS: aws_quicksight_iam_policy_assignment"
description: |-
  Terraform resource for managing an AWS QuickSight IAM Policy Assignment.
---

# Resource: aws_quicksight_iam_policy_assignment

Terraform resource for managing an AWS QuickSight IAM Policy Assignment.

## Example Usage

### Basic Usage

```terraform
resource "aws_quicksight_iam_policy_assignment" "example" {
  assignment_name   = "example"
  assignment_status = "ENABLED"
  policy_arn        = aws_iam_policy.example.arn
  identities {
    user = [aws_quicksight_user.example.user_name]
  }
}
```

## Argument Reference

The following arguments are required:

* `assignment_name` - (Required) Name of the assignment.
* `assignment_status` - (Required) Status of the assignment. Valid values are `ENABLED`, `DISABLED`, and `DRAFT`.

The following arguments are optional:

* `aws_account_id` - (Optional, Forces new resource) AWS account ID. Defaults to automatically determined account ID of the Terraform AWS provider.
* `identities` - (Optional) Amazon QuickSight users, groups, or both to assign the policy to. See [`identities` block](#identities-block).
* `namespace` - (Optional) Namespace that contains the assignment. Defaults to `default`.
* `policy_arn` - (Optional) ARN of the IAM policy to apply to the Amazon QuickSight users and groups specified in this assignment.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

### `identities` Block

* `group` - (Optional) Array of QuickSight group names to assign the policy to.
* `user` - (Optional) Array of QuickSight user names to assign the policy to.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `assignment_id` - Assignment ID.
* `id` - Comma-delimited string joining AWS account ID, namespace, and assignment name.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import QuickSight IAM Policy Assignment using the AWS account ID, namespace, and assignment name separated by commas (`,`). For example:

```terraform
import {
  to = aws_quicksight_iam_policy_assignment.example
  id = "123456789012,default,example"
}
```

Using `terraform import`, import QuickSight IAM Policy Assignment using the AWS account ID, namespace, and assignment name separated by commas (`,`). For example:

```console
% terraform import aws_quicksight_iam_policy_assignment.example 123456789012,default,example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `quicksight:DescribeIAMPolicyAssignment`

### Write (`apply`)

- `quicksight:CreateIAMPolicyAssignment`
- `quicksight:DeleteIAMPolicyAssignment`
- `quicksight:DescribeIAMPolicyAssignment`
- `quicksight:UpdateIAMPolicyAssignment`
