---
subcategory: "Organizations"
layout: "aws"
page_title: "AWS: aws_organizations_policy"
description: |-
  Terraform data source for managing an AWS Organizations Policy.
---

# Data Source: aws_organizations_policy

Terraform data source for managing an AWS Organizations Policy.

## Example Usage

### Basic Usage

```terraform
data "aws_organizations_organization" "current" {}

data "aws_organizations_policies_for_target" "current" {
  target_id = data.aws_organizations_organization.current.roots[0].id
  filter    = "SERVICE_CONTROL_POLICY"
}
data "aws_organizations_policy" "test" {
  policy_id = data.aws_organizations_policies_for_target.current.policies[0].id
}
```

## Argument Reference

The following arguments are required:

* `policy_id` - (Required) Unique identifier (ID) of the policy that you want more details on. Policy ID starts with a "p-" followed by 8-28 lowercase or uppercase letters, digits, and underscores.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the policy.
* `aws_managed` - Whether the policy is an AWS managed policy.
* `content` - Text content of the policy.
* `description` - Description of the policy.
* `name` - Friendly name of the policy.
* `type` - Type of policy. Values can be `AISERVICES_OPT_OUT_POLICY | BACKUP_POLICY | CHATBOT_POLICY | DECLARATIVE_POLICY_EC2 | RESOURCE_CONTROL_POLICY | SERVICE_CONTROL_POLICY | TAG_POLICY`

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `organizations:DescribePolicy`
